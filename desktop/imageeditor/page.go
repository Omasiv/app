package imageeditor

import (
	"encoding/json"
	"errors"
	"sync"
)

// ResultEvent is the app event that carries a Result to every window (the main window listens).
const ResultEvent = "image-editor-result"

var (
	// ErrNoPayload: the editor window asked for its image, but none was handed over.
	ErrNoPayload = errors.New("no image is waiting for the editor")
	// ErrNoSession: a result came in, but no editor is open for it (it was closed first).
	ErrNoSession = errors.New("the image editor is not open")
	// ErrBusy: another image is open in the editor. It is brought forward, and the new one waits.
	ErrBusy = errors.New("another image is open in the image editor; finish or close it first")
)

// Payload is the image the main window hands to the editor. Kind is "stored" (an image already in
// the site, found by ItemID) or "file" (a file about to be added, its bytes in Data as base64).
type Payload struct {
	Kind   string
	SiteID string
	ItemID string
	Target string
	Key    string
	Name   string
	Mime   string
	Data   string
}

// FileOut is an edited file, as base64.
type FileOut struct {
	Name string
	Mime string
	Data string
}

// Result is what the editor did: "saved" (Save copy), "converted" (Save and update) or "used" (Use
// edited image). Ref is the media reference the core returned; Edited is set for "used".
type Result struct {
	Kind   string
	Ref    json.RawMessage
	Edited *FileOut
}

// Page is the desktop service the editor and the main window call. It holds the one payload while
// the editor is open, and passes the editor's result back as an app event.
type Page struct {
	w     *Window
	emit  func(name string, data any)
	dirty func(bool)

	mu      sync.Mutex
	payload *Payload
}

// NewPage returns the editor's page. emit sends an app event to every window; dirty is told whether
// the editor holds unsaved edits, so quitting the app can ask first.
func NewPage(w *Window, emit func(name string, data any), dirty func(bool)) *Page {
	return &Page{w: w, emit: emit, dirty: dirty}
}

// Open stores the payload and opens the editor window. While an image is open in the editor, it
// brings that window forward and returns ErrBusy: the open edit is kept, not replaced.
func (p *Page) Open(pl Payload) error {
	p.mu.Lock()
	if p.payload != nil && p.w.IsOpen() {
		p.mu.Unlock()
		p.w.Show()
		return ErrBusy
	}
	p.payload = &pl
	p.mu.Unlock()
	p.w.Show()
	return nil
}

// Take returns the payload the editor was opened with. It stays until the editor finishes or closes,
// so a reload of the editor window gets it again.
func (p *Page) Take() (Payload, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.payload == nil {
		return Payload{}, ErrNoPayload
	}
	return *p.payload, nil
}

// Finish sends the editor's result to the app and closes the editor window. It errors, and sends
// nothing, when no editor is open.
func (p *Page) Finish(r Result) error {
	p.mu.Lock()
	if p.payload == nil {
		p.mu.Unlock()
		return ErrNoSession
	}
	p.payload = nil
	p.mu.Unlock()
	p.dirty(false)
	p.emit(ResultEvent, r)
	p.w.Close()
	return nil
}

// Close closes the editor window without a result, and forgets the payload.
func (p *Page) Close() error {
	p.mu.Lock()
	p.payload = nil
	p.mu.Unlock()
	p.dirty(false)
	p.w.Close()
	return nil
}

// SetDirty tells the app whether the editor holds unsaved edits.
func (p *Page) SetDirty(dirty bool) {
	p.dirty(dirty)
}
