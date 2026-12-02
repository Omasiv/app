package imageeditor

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// wailsHandle adapts a Wails webview window to WindowHandle.
type wailsHandle struct{ w *application.WebviewWindow }

func (h wailsHandle) Show()           { h.w.Show() }
func (h wailsHandle) Focus()          { h.w.Focus() }
func (h wailsHandle) Hide()           { h.w.Hide() }
func (h wailsHandle) Close()          { h.w.Close() }
func (h wailsHandle) IsVisible() bool { return h.w.IsVisible() }

// WailsOpener returns the Opener that creates editor windows in app. closed runs when a window is
// closing by any route, including the person's own close button, so the app stops counting its
// unsaved edits (the page cannot see that close).
func WailsOpener(app *application.App, closed func()) Opener {
	return func(opts application.WebviewWindowOptions) WindowHandle {
		w := app.Window.NewWithOptions(opts)
		w.RegisterHook(events.Common.WindowClosing, func(*application.WindowEvent) { closed() })
		return wailsHandle{w}
	}
}
