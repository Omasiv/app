package capture

import (
	"fmt"
	"sync"
)

// Shortcuts is the part of Wails' global shortcut manager the hotkey needs.
// *application.GlobalShortcutManager satisfies it.
type Shortcuts interface {
	Register(accel string, fn func()) error
	Unregister(accel string) error
}

// Hotkey holds the one capture shortcut: it registers the stored key, changes it, and clears it.
type Hotkey struct {
	s    Shortcuts
	dir  string
	show func()

	mu      sync.Mutex
	current string
	problem string
}

// NewHotkey returns a hotkey that calls show when the registered key is pressed. dir is the config
// directory where the key is stored.
func NewHotkey(s Shortcuts, dir string, show func()) *Hotkey {
	return &Hotkey{s: s, dir: dir, show: show}
}

// Start registers the stored key, if there is one. A stored key that does not parse is not used:
// it is kept as a problem for Settings to show, and Start still returns nil so the app starts.
func (h *Hotkey) Start() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	accel, err := loadShortcut(h.dir)
	if err != nil {
		h.problem = err.Error()
		return nil
	}
	if accel == "" {
		return nil
	}
	if err := h.s.Register(accel, h.show); err != nil {
		h.problem = fmt.Sprintf("%s is not available: %v", accel, err)
		return nil
	}
	h.current = accel
	return nil
}

// Current returns the registered key, or "" when none is set.
func (h *Hotkey) Current() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.current
}

// Problem returns why the stored key could not be used, or "" when there is no problem.
func (h *Hotkey) Problem() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.problem
}

// Set makes accel the capture key. If accel is invalid or another app holds it, the previous key
// stays registered and stored, and the error says why.
func (h *Hotkey) Set(accel string) error {
	if err := validShortcut(accel); err != nil {
		return err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	old := h.current
	if old == accel {
		return nil
	}
	if old != "" {
		_ = h.s.Unregister(old)
	}
	if err := h.s.Register(accel, h.show); err != nil {
		h.restore(old)
		return fmt.Errorf("%s is already used by another app: %w", accel, err)
	}
	if err := saveShortcut(h.dir, accel); err != nil {
		_ = h.s.Unregister(accel)
		h.restore(old)
		return err
	}
	h.current = accel
	h.problem = ""
	return nil
}

// Clear removes the capture key from the system and from storage.
func (h *Hotkey) Clear() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.current != "" {
		_ = h.s.Unregister(h.current)
	}
	if err := clearShortcut(h.dir); err != nil {
		return err
	}
	h.current = ""
	h.problem = ""
	return nil
}

// restore registers old again after a failed change. Called with the lock held.
func (h *Hotkey) restore(old string) {
	if old != "" {
		_ = h.s.Register(old, h.show)
	}
}
