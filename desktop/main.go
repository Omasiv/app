// Command desktop is the Wails shell for omasiv (codename). All logic lives in core/;
// this package only wires the core API into Wails and implements OS-specific pieces.
package main

import (
	"embed"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/updater"

	"github.com/omasiv/app/core/api"
	"github.com/omasiv/app/core/hosts"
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
	svc, err := api.New(filepath.Join(base, "omasiv"), platform.NewKeychain(), api.Options{
		CloneProgress: func(progress api.CloneProgress) {
			if app := application.Get(); app != nil {
				app.Event.Emit("clone-progress", progress)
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

	// The window asks the page before it closes while something is unsaved: the page tells us
	// (unsaved-changes), we hold the close and ask it (close-requested), and it answers once the
	// person has chosen (close-confirmed).
	var unsaved atomic.Bool
	askToClose := func() bool {
		if !unsaved.Load() {
			return false
		}
		if app := application.Get(); app != nil {
			app.Event.Emit("close-requested")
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
		ConfigDir:     filepath.Join(base, "omasiv"),
		Disabled:      isDevBuild(),
		PublicKeyText: updates.EmbeddedPublicKey,
	})

	app := application.New(application.Options{
		Name:        "omasiv",
		Description: "Git-backed Markdown CMS for static sites",
		Services: []application.Service{
			application.NewService(svc),
			// The shell owns the save dialog and the path; the page supplies only the bytes.
			application.NewService(platform.NewExportSaver(pickExportPath)),
			application.NewService(updates.NewPage(updateSvc)),
		},
		// Quitting (⌘Q) is held the same way.
		ShouldQuit: func() bool { return !askToClose() },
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
	var mainWindow *application.WebviewWindow
	openMain := func() {
		mainWindow = app.Window.NewWithOptions(application.WebviewWindowOptions{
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
		mainWindow.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
			if askToClose() {
				e.Cancel()
			}
		})
	}
	openMain()

	host.app = app
	updateSvc.Start()

	menu, menuItems := buildMenu(func(command string) { app.Event.Emit(eventMenuCommand, command) })
	addUpdateMenu(menu, updateSvc)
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
	app.Event.On("close-confirmed", func(*application.CustomEvent) {
		unsaved.Store(false)
		if mainWindow != nil {
			mainWindow.Close()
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
