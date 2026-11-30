package capture

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadShortcutUnsetIsEmpty(t *testing.T) {
	got, err := loadShortcut(t.TempDir())
	if err != nil {
		t.Fatalf("loadShortcut: %v", err)
	}
	if got != "" {
		t.Fatalf("loadShortcut = %q, want empty (no default key)", got)
	}
}

func TestShortcutRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if err := saveShortcut(dir, "Cmd+Shift+N"); err != nil {
		t.Fatalf("saveShortcut: %v", err)
	}
	got, err := loadShortcut(dir)
	if err != nil {
		t.Fatalf("loadShortcut: %v", err)
	}
	if got != "Cmd+Shift+N" {
		t.Fatalf("loadShortcut = %q, want Cmd+Shift+N", got)
	}
}

// Review Focus 2: a stored value that does not parse is reported, not used.
func TestLoadShortcutInvalidIsReported(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, shortcutFileName), []byte("garbage\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := loadShortcut(dir)
	if err == nil {
		t.Fatalf("loadShortcut(garbage) = %q, nil error; want an error", got)
	}
	if got != "" {
		t.Fatalf("loadShortcut(garbage) returned %q alongside the error; want empty", got)
	}
}

func TestClearShortcutRemovesIt(t *testing.T) {
	dir := t.TempDir()
	if err := saveShortcut(dir, "Cmd+Shift+N"); err != nil {
		t.Fatal(err)
	}
	if err := clearShortcut(dir); err != nil {
		t.Fatalf("clearShortcut: %v", err)
	}
	if got, _ := loadShortcut(dir); got != "" {
		t.Fatalf("after clear loadShortcut = %q, want empty", got)
	}
	if err := clearShortcut(dir); err != nil {
		t.Fatalf("clearShortcut on missing file: %v", err)
	}
}

func TestValidShortcut(t *testing.T) {
	tests := []struct {
		accel string
		ok    bool
	}{
		{"", false},
		{"N", false},
		{"Cmd+", false},
		{"Cmd+N", true},
		{"Cmd+Shift+F5", true},
		{"Ctrl+Alt+Space", true},
		{"Cmd+Shift+?", false},
		{"Hyper+N", false},
		{"Cmd+F21", false},
	}
	for _, tt := range tests {
		t.Run(tt.accel, func(t *testing.T) {
			err := validShortcut(tt.accel)
			if tt.ok && err != nil {
				t.Fatalf("validShortcut(%q) = %v, want nil", tt.accel, err)
			}
			if !tt.ok && err == nil {
				t.Fatalf("validShortcut(%q) = nil, want error", tt.accel)
			}
		})
	}
}
