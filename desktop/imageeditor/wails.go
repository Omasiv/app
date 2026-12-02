package imageeditor

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

// wailsHandle adapts a Wails webview window to WindowHandle.
type wailsHandle struct{ w *application.WebviewWindow }

func (h wailsHandle) Show()           { h.w.Show() }
func (h wailsHandle) Focus()          { h.w.Focus() }
func (h wailsHandle) Hide()           { h.w.Hide() }
func (h wailsHandle) Close()          { h.w.Close() }
func (h wailsHandle) IsVisible() bool { return h.w.IsVisible() }

// WailsOpener returns the Opener that creates editor windows in app.
func WailsOpener(app *application.App) Opener {
	return func(opts application.WebviewWindowOptions) WindowHandle {
		return wailsHandle{app.Window.NewWithOptions(opts)}
	}
}
