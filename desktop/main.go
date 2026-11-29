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

	"github.com/omasiv/app/core/api"
	"github.com/omasiv/app/core/hosts"
	"github.com/omasiv/app/desktop/platform"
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
var gitlabClientID = "341e89a85b70f103c7e348cdefbd3f593fb71688bcf1cabacef406091b3e7956"

//go:embed all:frontend/dist
var assets embed.FS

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

	app := application.New(application.Options{
		Name:        "omasiv",
		Description: "Git-backed Markdown CMS for static sites",
		Services: []application.Service{
			application.NewService(svc),
			// The shell owns the save dialog and the path; the page supplies only the bytes.
			application.NewService(platform.NewExportSaver(pickExportPath)),
		},
		// Quitting (⌘Q) is held the same way.
		ShouldQuit: func() bool { return !askToClose() },
		// Generators started for the live preview end with the app.
		OnShutdown: svc.StopPreviews,
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:           "omasiv",
		Width:           1100,
		Height:          720,
		MinWidth:        760,
		MinHeight:       480,
		DevToolsEnabled: true,
		Mac: application.MacWindow{
			// No invisible native title bar: it would drag the window from under the header's
			// buttons and take the double-click. The CSS drag regions (--wails-draggable) decide,
			// and Wails does the double-click as System Settings says (AppleActionOnDoubleClick).
			Backdrop: application.MacBackdropTranslucent,
			TitleBar: application.MacTitleBarHiddenInset,
		},
		URL: "/",
	})

	// The updater is off in a development build (updates is nil then). A failure only costs the
	// update items, so it is logged and the app runs on.
	updates, err := setupUpdater(app, filepath.Join(base, "omasiv"))
	if err != nil {
		app.Logger.Error("updater", "error", err)
	}

	menu, menuItems := buildMenu(func(command string) { app.Event.Emit(eventMenuCommand, command) })
	addUpdateMenu(menu, updates)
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
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if askToClose() {
			e.Cancel()
		}
	})
	app.Event.On("close-confirmed", func(*application.CustomEvent) {
		unsaved.Store(false)
		window.Close()
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
