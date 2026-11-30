package capture

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// wailsHandle adapts a Wails webview window to WindowHandle.
type wailsHandle struct{ w *application.WebviewWindow }

func (h wailsHandle) Show()           { h.w.Show() }
func (h wailsHandle) Focus()          { h.w.Focus() }
func (h wailsHandle) Hide()           { h.w.Hide() }
func (h wailsHandle) IsVisible() bool { return h.w.IsVisible() }

// WailsOpener returns the Opener that creates capture windows in app.
func WailsOpener(app *application.App) Opener {
	return func(opts application.WebviewWindowOptions) WindowHandle {
		w := app.Window.NewWithOptions(opts)
		// Closing the window hides it instead: the hotkey reopens it, and the draft stays. Quitting
		// tears windows down without this event, so it does not block quit.
		w.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
			e.Cancel()
			w.Hide()
		})
		return wailsHandle{w}
	}
}
