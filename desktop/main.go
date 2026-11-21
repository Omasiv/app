// Command desktop is the Wails shell for pressroom (codename). All logic lives in core/;
// this package only wires the core API into Wails and implements OS-specific pieces.
package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/webxsid/pressroom/core/api"
	"github.com/webxsid/pressroom/core/hosts"
	"github.com/webxsid/pressroom/desktop/platform"
)

// How far the macOS window buttons move right and down from the corner (points).
const (
	trafficLightDX = 10
	trafficLightDY = 11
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
var githubAppSlug = "pressroom-dev"

// gitlabClientID is the client ID of the OAuth application users sign in to on gitlab.com (ADR 0051).
// It is not a secret (the device flow uses none). Register one at gitlab.com > Preferences >
// Applications: not confidential, scopes read_api, read_repository and write_repository, no
// redirect URI needed for the device flow. Empty keeps GitLab sign-in off (tokens still work);
// a build sets it with -ldflags "-X main.gitlabClientID=<client ID>".
var gitlabClientID = "341e89a85b70f103c7e348cdefbd3f593fb71688bcf1cabacef406091b3e7956"

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Clones, the site list and the account list live in the OS app-data folder
	// (~/Library/Application Support on macOS, ~/.config on Linux). Tokens live
	// only in the OS keychain.
	base, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	svc, err := api.New(filepath.Join(base, "pressroom"), platform.NewKeychain(), api.Options{
		CloneProgress: func(progress api.CloneProgress) {
			if app := application.Get(); app != nil {
				app.Event.Emit("clone-progress", progress)
			}
		},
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
		Name:        "pressroom",
		Description: "Git-backed Markdown CMS for static sites",
		Services: []application.Service{
			application.NewService(svc),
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
		Title:     "pressroom",
		Width:     1100,
		Height:    720,
		MinWidth:  760,
		MinHeight: 480,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHidden,
		},
		URL: "/",
	})

	// MacTitleBarHidden has no toolbar, so full screen shows no strip on hover; it seats the
	// window buttons in the corner, so they are moved to where the inset style had them.
	nudgeLights := func(*application.WindowEvent) {
		platform.NudgeTrafficLights(window.NativeWindow(), trafficLightDX, trafficLightDY)
	}
	for _, ev := range []events.WindowEventType{
		events.Mac.WindowDidBecomeMain,
		events.Mac.WindowDidResize,
		events.Mac.WindowDidExitFullScreen,
	} {
		window.OnWindowEvent(ev, nudgeLights)
	}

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
