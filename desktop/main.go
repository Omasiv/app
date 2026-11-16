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
	"github.com/webxsid/pressroom/desktop/platform"
)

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
	svc, err := api.New(filepath.Join(base, "pressroom"), platform.NewKeychain(), api.Options{})
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name:        "pressroom",
		Description: "Git-backed Markdown CMS for static sites",
		Services: []application.Service{
			application.NewService(svc),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "pressroom",
		Width:  1100,
		Height: 720,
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
