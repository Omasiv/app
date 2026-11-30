package capture

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// fakeShortcuts records what is registered and refuses the accelerators in taken.
type fakeShortcuts struct {
	registered map[string]func()
	taken      map[string]bool
	calls      []string
}

func newFakeShortcuts() *fakeShortcuts {
	return &fakeShortcuts{registered: map[string]func(){}, taken: map[string]bool{}}
}

func (f *fakeShortcuts) Register(accel string, fn func()) error {
	f.calls = append(f.calls, "register "+accel)
	if f.taken[accel] {
		return errors.New("RegisterEventHotKey failed")
	}
	f.registered[accel] = fn
	return nil
}

func (f *fakeShortcuts) Unregister(accel string) error {
	f.calls = append(f.calls, "unregister "+accel)
	if _, ok := f.registered[accel]; !ok {
		return errors.New("not registered")
	}
	delete(f.registered, accel)
	return nil
}

func storedShortcut(t *testing.T, dir, accel string) {
	t.Helper()
	if err := saveShortcut(dir, accel); err != nil {
		t.Fatal(err)
	}
}

func TestStartRegistersStoredKey(t *testing.T) {
	dir := t.TempDir()
	storedShortcut(t, dir, "Cmd+Shift+N")
	f := newFakeShortcuts()
	h := NewHotkey(f, dir, func() {})
	if err := h.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if h.Current() != "Cmd+Shift+N" {
		t.Fatalf("Current = %q, want Cmd+Shift+N", h.Current())
	}
	if len(f.calls) != 1 || f.calls[0] != "register Cmd+Shift+N" {
		t.Fatalf("calls = %v, want one register of the stored key", f.calls)
	}
}

func TestStartWithNoStoredKeyRegistersNothing(t *testing.T) {
	f := newFakeShortcuts()
	h := NewHotkey(f, t.TempDir(), func() {})
	if err := h.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if h.Current() != "" || len(f.calls) != 0 {
		t.Fatalf("Current = %q, calls = %v; want no key and no calls (no default key)", h.Current(), f.calls)
	}
}

// Review Focus 2: an unreadable stored key is not used, and the problem is kept for Settings.
func TestStartWithBadStoredKeyIsUnsetAndReported(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, shortcutFileName), []byte("garbage\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f := newFakeShortcuts()
	h := NewHotkey(f, dir, func() {})
	if err := h.Start(); err != nil {
		t.Fatalf("Start returned %v; a bad stored key must not stop the app", err)
	}
	if h.Current() != "" || len(f.calls) != 0 {
		t.Fatalf("bad stored key was registered: Current=%q calls=%v", h.Current(), f.calls)
	}
	if h.Problem() == "" {
		t.Fatal("Problem() is empty; Settings needs to report the bad stored key")
	}
}

// Review Focus 1: a key another app holds is refused, and the previous key keeps working.
func TestSetTakenKeyKeepsPrevious(t *testing.T) {
	dir := t.TempDir()
	storedShortcut(t, dir, "Cmd+Shift+N")
	f := newFakeShortcuts()
	f.taken["Cmd+Shift+X"] = true
	h := NewHotkey(f, dir, func() {})
	if err := h.Start(); err != nil {
		t.Fatal(err)
	}
	if err := h.Set("Cmd+Shift+X"); err == nil {
		t.Fatal("Set(taken) = nil, want an error")
	}
	if h.Current() != "Cmd+Shift+N" {
		t.Fatalf("Current = %q after refused Set, want the previous key", h.Current())
	}
	if _, ok := f.registered["Cmd+Shift+N"]; !ok {
		t.Fatal("previous key is no longer registered after a refused Set")
	}
	if got, _ := loadShortcut(dir); got != "Cmd+Shift+N" {
		t.Fatalf("stored key = %q after refused Set, want the previous key", got)
	}
}

func TestSetReplacesOldKey(t *testing.T) {
	dir := t.TempDir()
	storedShortcut(t, dir, "Cmd+Shift+N")
	f := newFakeShortcuts()
	h := NewHotkey(f, dir, func() {})
	if err := h.Start(); err != nil {
		t.Fatal(err)
	}
	if err := h.Set("Cmd+Alt+J"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if _, ok := f.registered["Cmd+Shift+N"]; ok {
		t.Fatal("old key still registered")
	}
	if _, ok := f.registered["Cmd+Alt+J"]; !ok {
		t.Fatal("new key not registered")
	}
	if got, _ := loadShortcut(dir); got != "Cmd+Alt+J" {
		t.Fatalf("stored key = %q, want Cmd+Alt+J", got)
	}
}

func TestSetRejectsInvalidWithoutTouchingRegistration(t *testing.T) {
	f := newFakeShortcuts()
	h := NewHotkey(f, t.TempDir(), func() {})
	if err := h.Set("N"); err == nil {
		t.Fatal("Set(N) = nil, want an error: no modifier")
	}
	if len(f.calls) != 0 {
		t.Fatalf("invalid Set reached the shortcut manager: %v", f.calls)
	}
}

func TestPressingCallsShow(t *testing.T) {
	f := newFakeShortcuts()
	shown := 0
	h := NewHotkey(f, t.TempDir(), func() { shown++ })
	if err := h.Set("Cmd+Alt+J"); err != nil {
		t.Fatal(err)
	}
	f.registered["Cmd+Alt+J"]()
	if shown != 1 {
		t.Fatalf("show called %d times on press, want 1", shown)
	}
}

func TestClearUnregistersAndForgets(t *testing.T) {
	dir := t.TempDir()
	f := newFakeShortcuts()
	h := NewHotkey(f, dir, func() {})
	if err := h.Set("Cmd+Alt+J"); err != nil {
		t.Fatal(err)
	}
	if err := h.Clear(); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	if h.Current() != "" {
		t.Fatalf("Current = %q after Clear, want empty", h.Current())
	}
	if _, ok := f.registered["Cmd+Alt+J"]; ok {
		t.Fatal("key still registered after Clear")
	}
	if got, _ := loadShortcut(dir); got != "" {
		t.Fatalf("stored key = %q after Clear, want none", got)
	}
}
