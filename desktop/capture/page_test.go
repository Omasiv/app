package capture

import (
	"os"
	"path/filepath"
	"testing"
)

func newTestPage(t *testing.T, dir string) (*Page, *fakeShortcuts, *fakeOpener, *[]bool, *int) {
	t.Helper()
	f := newFakeShortcuts()
	o := &fakeOpener{}
	h := NewHotkey(f, dir, func() {})
	w := NewWindow(o.open)
	dirty := []bool{}
	saved := 0
	p := NewPage(h, w, func() { saved++ }, func(d bool) { dirty = append(dirty, d) })
	return p, f, o, &dirty, &saved
}

func TestPageSetShortcutReportsTaken(t *testing.T) {
	dir := t.TempDir()
	p, f, _, _, _ := newTestPage(t, dir)
	f.taken["Cmd+Shift+X"] = true
	if err := p.SetShortcut("Cmd+Alt+J"); err != nil {
		t.Fatalf("SetShortcut(free) = %v", err)
	}
	if err := p.SetShortcut("Cmd+Shift+X"); err == nil {
		t.Fatal("SetShortcut(taken) = nil, want the error surfaced to the page")
	}
	if p.Shortcut() != "Cmd+Alt+J" {
		t.Fatalf("Shortcut = %q after refused change, want Cmd+Alt+J", p.Shortcut())
	}
}

func TestPageClearShortcut(t *testing.T) {
	p, _, _, _, _ := newTestPage(t, t.TempDir())
	if err := p.SetShortcut("Cmd+Alt+J"); err != nil {
		t.Fatal(err)
	}
	if err := p.ClearShortcut(); err != nil {
		t.Fatalf("ClearShortcut: %v", err)
	}
	if p.Shortcut() != "" {
		t.Fatalf("Shortcut = %q after clear, want empty", p.Shortcut())
	}
}

func TestPageProblemReportsBadStoredKey(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, shortcutFileName), []byte("garbage\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f := newFakeShortcuts()
	h := NewHotkey(f, dir, func() {})
	if err := h.Start(); err != nil {
		t.Fatal(err)
	}
	p := NewPage(h, NewWindow((&fakeOpener{}).open), func() {}, func(bool) {})
	if p.Problem() == "" {
		t.Fatal("Problem() empty for a bad stored key")
	}
}

func TestPageSavedCallsCallback(t *testing.T) {
	p, _, _, _, saved := newTestPage(t, t.TempDir())
	p.Saved()
	p.Saved()
	if *saved != 2 {
		t.Fatalf("saved callback ran %d times, want 2", *saved)
	}
}

func TestPageSetDirtyCallsCallback(t *testing.T) {
	p, _, _, dirty, _ := newTestPage(t, t.TempDir())
	p.SetDirty(true)
	p.SetDirty(false)
	if len(*dirty) != 2 || !(*dirty)[0] || (*dirty)[1] {
		t.Fatalf("dirty callback got %v, want [true false]", *dirty)
	}
}

func TestPageHideHidesWindow(t *testing.T) {
	o := &fakeOpener{}
	w := NewWindow(o.open)
	p := NewPage(NewHotkey(newFakeShortcuts(), t.TempDir(), func() {}), w, func() {}, func(bool) {})
	w.Show()
	p.Hide()
	if o.last == nil || o.last.IsVisible() {
		t.Fatal("Hide did not hide the capture window")
	}
}
