// Command desktop is the Wails shell for omasiv (codename). All logic lives in core/;
// this package only wires the core API into Wails and implements OS-specific pieces.
package main

import (
	"embed"
	"errors"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
	"github.com/wailsapp/wails/v3/pkg/updater"

	"github.com/omasiv/app/core/api"
	"github.com/omasiv/app/core/hosts"
	"github.com/omasiv/app/desktop/capture"
	"github.com/omasiv/app/desktop/fonts"
	"github.com/omasiv/app/desktop/imageeditor"
	"github.com/omasiv/app/desktop/notify"
	"github.com/omasiv/app/desktop/platform"
	"github.com/omasiv/app/desktop/updates"
)

// githubClientID is the client ID of the GitHub App users sign in to. It is
// not a secret (the device flow uses none). The default is the development
// app; a release build replaces it:
//
//	go build -ldflags "-X main.githubClientID=<stable app's client ID>"
var githubClientID = "Iv23li3chUIOeoWqDV2u"

// githubAppSlug is that app's URL name, for the "install the app" link
// (https://github.com/apps/<slug>/installations/new). Replace it with the
// client ID, together with it: -ldflags "-X main.githubAppSlug=<stable app's slug>".
var githubAppSlug = "omasiv"

// gitlabClientID is the client ID of the OAuth application users sign in to on gitlab.com (ADR 0051).
// It is not a secret (the device flow uses none). Register one at gitlab.com > Preferences >
// Applications: not confidential, scopes read_api, read_repository and write_repository, no
// redirect URI needed for the device flow. Empty keeps GitLab sign-in off (tokens still work);
// a build sets it with -ldflags "-X main.gitlabClientID=<client ID>".
var gitlabClientID = "8bc919c527ab53b2ddae8000c169e5677d687d13c38ee984e5f3cc9d61a454b2"

//go:embed all:frontend/dist
var assets embed.FS

// updaterHost is the Wails updater's view of the app. The updater needs the app, and the app's
// service list is fixed when it is made, so app is set right after application.New.
type updaterHost struct {
	app *application.App
}

// Emit sends an event to the page.
func (h *updaterHost) Emit(name string, data ...any) bool {
	return h.app.Event.Emit(name, data...)
}

// OnEvent calls back when the page or the shell emits name.
func (h *updaterHost) OnEvent(name string, callback func(payload any)) func() {
	return h.app.Event.On(name, func(e *application.CustomEvent) { callback(e.Data) })
}

// OpenWindow is never called: the updater runs with updater.WindowNone (ADR 0073), so no
// update window opens. It returns nil for that reason.
func (h *updaterHost) OpenWindow(updater.WindowOptions) updater.WindowHandle { return nil }

// Quit begins the app's normal shutdown, as a restart needs.
func (h *updaterHost) Quit() { h.app.Quit() }

// pickExportPath shows the native save dialog and returns the chosen path, "" when cancelled.
func pickExportPath(suggestedName, filterName, pattern string) (string, error) {
	app := application.Get()
	if app == nil {
		return "", errors.New("the app is not running")
	}
	return app.Dialog.SaveFile().
		SetFilename(suggestedName).
		SetButtonText("Save").
		CanCreateDirectories(true).
		AddFilter(filterName, pattern).
		PromptForSingleSelection()
}

func main() {
	// Clones, the site list and the account list live in the OS app-data folder
	// (~/Library/Application Support on macOS, ~/.config on Linux). Tokens live
	// only in the OS keychain.
	base, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	// A dev build keeps its own folder (see dataFolderName).
	dataDir := filepath.Join(base, dataFolderName())
	// A reset from the last run deletes the folder before anything here writes to it.
	if err := api.ApplyPendingReset(dataDir); err != nil {
		log.Fatal(err)
	}
	// The main window, for the notifier to ask whether it is in front. Set once the app runs.
	var mainWindow atomic.Pointer[application.WebviewWindow]
	inFront := func() bool {
		w := mainWindow.Load()
		return w != nil && w.IsVisible() && w.IsFocused()
	}
	ns := notifications.New()
	notifier := notify.New(notify.WailsSender{NS: ns}, dataDir, inFront)
	// The core reports a finished cross-post run and a failing sync; the notifier decides whether
	// the person hears about it. The core is not in hand until api.New returns, so names are read
	// through it once it is.
	var core atomic.Pointer[api.Service]
	notice := func(k notify.Kind, m notify.Message) {
		if _, err := notifier.Notify(k, m); err != nil {
			log.Printf("notification: %v", err)
		}
	}
	// siteAddress is the app address of a site's screen, where a notification about it leads.
	siteAddress := func(id string) string { return "/sites/" + url.PathEscape(id) + "/overview" }
	siteName := func(id string) string {
		if s := core.Load(); s != nil {
			if sites, err := s.ListSites(); err == nil {
				for _, site := range sites {
					if site.ID == id {
						return site.Name
					}
				}
			}
		}
		return id
	}
	svc, err := api.New(dataDir, platform.NewKeychain(dataFolderName()), api.Options{
		OnOutboxFinished: func(sum api.OutboxRunSummary) {
			notice(notify.KindCrosspost, notify.CrosspostDone(
				siteName(sum.SiteID), siteAddress(sum.SiteID), sum.Posted, sum.Failed))
		},
		OnSyncFailed: func(f api.SyncFailure) {
			notice(notify.KindSync, notify.SyncFailed(
				siteName(f.SiteID), siteAddress(f.SiteID), f.Message, f.SignIn))
		},
		CloneProgress: func(progress api.CloneProgress) {
			if app := application.Get(); app != nil {
				app.Event.Emit("clone-progress", progress)
			}
		},
		// the page refetches the held list or the Outbox for this site when told (M7 events)
		OnHeldChanged: func(siteID string) {
			if app := application.Get(); app != nil {
				app.Event.Emit("held-changed", siteID)
			}
		},
		OnOutboxChanged: func(siteID string) {
			if app := application.Get(); app != nil {
				app.Event.Emit("outbox-changed", siteID)
			}
		},
		OnExternalCheckChanged: func(siteID string) {
			if app := application.Get(); app != nil {
				app.Event.Emit("external-check-changed", siteID)
			}
		},
		OnDeploysChanged: func(siteID string) {
			if app := application.Get(); app != nil {
				app.Event.Emit("deploys-changed", siteID)
			}
		},
		OnFeedsChanged: func() {
			if app := application.Get(); app != nil {
				app.Event.Emit("feeds-changed")
			}
		},
		LocalGit:      platform.NewLocalGit(),
		GitHub:        hosts.GitHubConfig{ClientID: githubClientID, AppSlug: githubAppSlug},
		GitLab:        hosts.GitLabConfig{ClientID: gitlabClientID},
		PreviewRunner: platform.NewPreviewRunner(platform.PreviewOptions{}),
		RenderPDF:     platform.NewPDFThumbnailRenderer(),
	})
	if err != nil {
		log.Fatal(err)
	}
	core.Store(svc)

	// The window asks the page before it closes while something is unsaved: the page tells us
	// (unsaved-changes), we hold the close and ask it (close-requested), and it answers once the
	// person has chosen (close-confirmed). The ask carries whether the app is quitting, and the
	// answer carries it back, so a confirmed quit quits and a confirmed close only closes. A
	// cancelled ask leaves nothing behind.
	var unsaved atomic.Bool
	// The capture window has its own unsaved text (ADR 0076), so it asks the same way.
	var captureDirty atomic.Bool
	// The image editor window holds unsaved edits the same way (see desktop/imageeditor).
	var editorDirty atomic.Bool
	askToClose := func(quit bool) bool {
		if !unsaved.Load() && !captureDirty.Load() && !editorDirty.Load() {
			return false
		}
		if app := application.Get(); app != nil {
			app.Event.Emit("close-requested", quit)
		}
		return true
	}

	// Updates are checked on start and daily, and reported to the page (ADR 0073). A development
	// build has them off; the page then says so.
	host := &updaterHost{}
	updateSvc := updates.New(updater.New(host), func(name string, data any) {
		host.Emit(name, data)
	}, updates.Options{
		Version:       version,
		Repository:    updateRepository,
		ConfigDir:     dataDir,
		Disabled:      isDevBuild(),
		PublicKeyText: updates.EmbeddedPublicKey,
		OnReady: func(version string) {
			notice(notify.KindUpdate, notify.UpdateReady(version))
		},
	})

	// The installed fonts for the editor's picker: read in the background, as the listing is slow.
	fontList := fonts.NewLister()
	fontList.Warm()
	app := application.New(application.Options{
		Name:        "omasiv",
		Description: "Git-backed Markdown CMS for static sites",
		Services: []application.Service{
			application.NewService(svc),
			// The shell owns the save dialog and the path; the page supplies only the bytes.
			application.NewService(platform.NewExportSaver(pickExportPath)),
			application.NewService(fontList),
			application.NewService(updates.NewPage(updateSvc)),
			application.NewService(ns),
			application.NewService(
				notify.NewPage(notifier, dataDir, notify.WailsSender{NS: ns}, isDevBuild()),
			),
		},
		// Quitting (⌘Q) is held the same way.
		ShouldQuit: func() bool { return !askToClose(true) },
		// Generators started for the live preview end with the app.
		OnShutdown: func() {
			updateSvc.Stop()
			svc.StopPreviews()
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			// macOS keeps the app running with no windows open, as Mac apps do. The reopen
			// handler below makes a window again when the Dock icon is clicked.
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
	})

	// The main window. Closing it does not quit the app: on macOS the app stays open without a
	// window, and clicking its Dock icon opens one again (see the reopen handler below). Quitting
	// is ⌘Q, or the menu.
	openMain := func() {
		w := app.Window.NewWithOptions(application.WebviewWindowOptions{
			Title:           "omasiv",
			Width:           1100,
			Height:          720,
			MinWidth:        760,
			MinHeight:       480,
			DevToolsEnabled: true,
			Mac: application.MacWindow{
				// No invisible native title bar: it would drag the window from under the header's
				// buttons and take the double-click. The CSS drag regions (--wails-draggable)
				// decide, and Wails does the double-click as System Settings says
				// (AppleActionOnDoubleClick).
				Backdrop: application.MacBackdropTranslucent,
				TitleBar: application.MacTitleBarHiddenInset,
			},
			URL: "/",
		})
		w.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
			if askToClose(false) {
				e.Cancel()
			}
		})
		mainWindow.Store(w)
		// Once the window has closed, drop our reference so the closed window and its web view can
		// be freed. The Dock icon makes a new one.
		w.OnWindowEvent(events.Mac.WindowWillClose, func(*application.WindowEvent) {
			mainWindow.CompareAndSwap(w, nil)
		})
	}
	openMain()
	// showMain brings the main window forward, opening one when none is showing.
	showMain := func() {
		if w := mainWindow.Load(); w == nil || !w.IsVisible() {
			openMain()
		} else {
			w.Focus()
		}
	}
	// A click on a notification brings the window forward and says where it leads: the page takes
	// the target once, and the event tells it to come and take it.
	ns.OnNotificationResponse(func(r notifications.NotificationResult) {
		if r.Error != nil {
			log.Printf("notification response: %v", r.Error)
			return
		}
		target, _ := r.Response.UserInfo["target"].(string)
		notifier.Clicked(target)
		showMain()
		app.Event.Emit("notification-opened", target)
	})

	host.app = app
	updateSvc.Start()

	// The capture hotkey and its window (ADR 0076). The key is registered once the app exists;
	// the window opens on the root page with the capture query. A saved capture refreshes the Scratchpad.
	captureWindow := capture.NewWindow(capture.WailsOpener(app))
	hotkey := capture.NewHotkey(app.GlobalShortcut, dataDir, captureWindow.Show)
	if err := hotkey.Start(); err != nil {
		log.Printf("capture shortcut: %v", err)
	}
	app.RegisterService(application.NewService(capture.NewPage(hotkey, captureWindow,
		func() { app.Event.Emit("scratchpad-changed") },
		func(dirty bool) { captureDirty.Store(dirty) },
	)))

	// The image editor window (see desktop/imageeditor): its own window, opened by the library and the
	// upload flow, with its result sent back as an app event.
	editorWindow := imageeditor.NewWindow(imageeditor.WailsOpener(app, func() { editorDirty.Store(false) }))
	app.RegisterService(application.NewService(imageeditor.NewPage(editorWindow,
		func(name string, data any) { app.Event.Emit(name, data) },
		func(dirty bool) { editorDirty.Store(dirty) },
	)))

	emitMenuCommand := func(command string) { app.Event.Emit(eventMenuCommand, command) }
	menu, menuItems := buildMenu(emitMenuCommand)
	addUpdateMenu(menu, updateSvc, emitMenuCommand)
	app.Menu.Set(menu)
	app.Event.On(eventMenuEnabled, func(e *application.CustomEvent) {
		ids, _ := e.Data.([]any)
		enabled := map[string]bool{}
		for _, id := range ids {
			if s, ok := id.(string); ok {
				enabled[s] = true
			}
		}
		for command, item := range menuItems {
			item.SetEnabled(enabled[command])
		}
		menu.Update()
	})
	app.Event.On("unsaved-changes", func(e *application.CustomEvent) {
		dirty, _ := e.Data.(bool)
		unsaved.Store(dirty)
	})
	app.Event.On("close-confirmed", func(e *application.CustomEvent) {
		unsaved.Store(false)
		if quit, _ := e.Data.(bool); quit {
			app.Quit()
			return
		}
		if w := mainWindow.Load(); w != nil {
			w.Close()
		}
	})
	// Clicking the Dock icon with no window showing opens the main window again (macOS).
	app.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(e *application.ApplicationEvent) {
		if !e.Context().HasVisibleWindows() {
			openMain()
		}
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
