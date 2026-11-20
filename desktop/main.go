// Command desktop is the Wails shell for pressroom (codename). All logic lives in core/;
// this package only wires the core API into Wails and implements OS-specific pieces.
package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/webxsid/pressroom/core/api"
	"github.com/webxsid/pressroom/core/hosts"
	"github.com/webxsid/pressroom/desktop/platform"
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
		PreviewRunner: platform.NewPreviewRunner(platform.PreviewOptions{}),
	})
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name:        "pressroom",
		Description: "Git-backed Markdown CMS for static sites",
		Services: []application.Service{
			application.NewService(svc),
		},
		// Generators started for the live preview end with the app.
		OnShutdown: svc.StopPreviews,
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "pressroom",
		Width:     1100,
		Height:    720,
		MinWidth:  760,
		MinHeight: 480,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		URL: "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
