package capture

// Page is the part of the capture feature the pages may call. Wails binds exactly the exported
// methods of a type, so showing the window stays with the hotkey: the page can read and change the
// key, hide the window, and report a save or unsaved text.
type Page struct {
	h     *Hotkey
	w     *Window
	saved func()
	dirty func(bool)
}

// NewPage returns the page's view of the capture feature. saved runs after each capture save, so
// the main window can refresh the Scratchpad. dirty is told when the capture window holds text that
// is not saved yet.
func NewPage(h *Hotkey, w *Window, saved func(), dirty func(bool)) *Page {
	return &Page{h: h, w: w, saved: saved, dirty: dirty}
}

// Shortcut returns the capture key, or "" when none is set.
func (p *Page) Shortcut() string { return p.h.Current() }

// Problem returns why the stored key could not be used, or "" when there is no problem.
func (p *Page) Problem() string { return p.h.Problem() }

// SetShortcut makes accel the capture key. It fails if the key is invalid or another app holds it.
func (p *Page) SetShortcut(accel string) error { return p.h.Set(accel) }

// ClearShortcut removes the capture key.
func (p *Page) ClearShortcut() error { return p.h.Clear() }

// Hide hides the capture window. It keeps the window and its draft.
func (p *Page) Hide() { p.w.Hide() }

// Saved tells the app a capture was saved to the Scratchpad.
func (p *Page) Saved() { p.saved() }

// SetDirty tells the app whether the capture window holds unsaved text.
func (p *Page) SetDirty(dirty bool) { p.dirty(dirty) }
