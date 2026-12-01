package capture

import (
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// WindowHandle is the part of a Wails webview window the capture window uses.
type WindowHandle interface {
	Show()
	Focus()
	Hide()
	Close()
	IsVisible() bool
}

// Opener creates a window. In the app it wraps app.Window.NewWithOptions.
type Opener func(opts application.WebviewWindowOptions) WindowHandle

// Window is the one capture window. It is created on first use and destroyed when hidden. A hidden
// window would still be shown by Wails' Dock-icon reopen handler (see desktop/main.go), so it must
// not exist while unused. The cost is that the next show loads the page again, and an unsaved draft
// is lost.
type Window struct {
	open Opener

	mu sync.Mutex
	h  WindowHandle
}

// NewWindow returns a capture window that uses open to create its window.
func NewWindow(open Opener) *Window {
	return &Window{open: open}
}

// Show brings the capture window forward, creating it on first use.
func (w *Window) Show() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.h == nil {
		w.h = w.open(WindowOptions())
		w.h.Show()
		w.h.Focus()
		return
	}
	if w.h.IsVisible() {
		w.h.Focus()
		return
	}
	w.h.Show()
	w.h.Focus()
}

// Hide closes and forgets the capture window. The next Show creates a new one.
func (w *Window) Hide() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.h != nil {
		w.h.Close()
		w.h = nil
	}
}

// CaptureURL is the root page with the query that selects the capture view (see the frontend's App).
const CaptureURL = "/?window=capture"

// WindowOptions are the options of the capture window. It floats above other windows and can show
// over a full-screen app on macOS (the design's decision; the manual check is in the plan).
func WindowOptions() application.WebviewWindowOptions {
	return application.WebviewWindowOptions{
		Title:     "Capture",
		Width:     420,
		Height:    340,
		MinWidth:  320,
		MinHeight: 280,
		// The release build serves files only and returns 404 for any other path, so the capture view is
		// selected by a query on the root page, not by a /capture path.
		URL:    CaptureURL,
		Hidden: true,
		// No traffic lights: the capture window is closed with Escape or Dismiss, not a button.
		MinimiseButtonState:   application.ButtonHidden,
		MaximiseButtonState:   application.ButtonHidden,
		FullscreenButtonState: application.ButtonHidden,
		CloseButtonState:      application.ButtonHidden,
		AlwaysOnTop:           true,
		Mac: application.MacWindow{
			// A non-activating panel: showing it does not activate omasiv, so macOS does not move
			// the user out of a full-screen app to omasiv's Space.
			WindowClass: application.MacWindowClassPanel,
			PanelPreferences: application.MacPanelPreferences{
				FloatingPanel: true,
				NonActivating: true,
			},
			WindowLevel: application.MacWindowLevelFloating,
			CollectionBehavior: application.MacWindowCollectionBehaviorCanJoinAllSpaces |
				application.MacWindowCollectionBehaviorFullScreenAuxiliary,
			TitleBar: application.MacTitleBarHiddenInset,
			Backdrop: application.MacBackdropTranslucent,
		},
	}
}
