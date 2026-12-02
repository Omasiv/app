// Package imageeditor opens the image editor in its own window and carries the image between that
// window and the main window. The core is not involved: the edit operations run in the core as
// they always did, called from the editor page.
package imageeditor

import (
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// WindowHandle is the part of a Wails webview window the editor window uses.
type WindowHandle interface {
	Show()
	Focus()
	Hide()
	Close()
	IsVisible() bool
}

// Opener creates a window. In the app it wraps app.Window.NewWithOptions.
type Opener func(opts application.WebviewWindowOptions) WindowHandle

// Window is the one editor window. It is created on first use and closed when the editor finishes
// or is closed, the same as the capture window: a hidden window would still be shown by the Dock
// icon's reopen handler (see desktop/main.go).
type Window struct {
	open Opener

	mu sync.Mutex
	h  WindowHandle
}

// NewWindow returns an editor window that uses open to create its window.
func NewWindow(open Opener) *Window {
	return &Window{open: open}
}

// Show brings the editor window forward. It creates a window on first use, and again after the
// person has closed the last one with its own close button (a closed window cannot be shown).
func (w *Window) Show() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.h == nil || !w.h.IsVisible() {
		w.h = w.open(WindowOptions())
		w.h.Show()
	}
	w.h.Focus()
}

// IsOpen reports whether an editor window is on screen.
func (w *Window) IsOpen() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.h != nil && w.h.IsVisible()
}

// Close closes and forgets the editor window. The next Show creates a new one.
func (w *Window) Close() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.h != nil {
		w.h.Close()
		w.h = nil
	}
}

// EditorURL is the root page with the query that selects the editor view (see the frontend's App).
const EditorURL = "/?window=image-editor"

// WindowOptions are the options of the editor window: a normal app window, sized for the picture
// to fill it.
func WindowOptions() application.WebviewWindowOptions {
	return application.WebviewWindowOptions{
		Title:     "Edit image",
		Width:     1200,
		Height:    800,
		MinWidth:  900,
		MinHeight: 600,
		URL:       EditorURL,
		Hidden:    true,
	}
}
