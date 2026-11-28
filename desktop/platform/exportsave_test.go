package platform

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func picking(path string, seen *[3]string) ExportPicker {
	return func(name, filter, pattern string) (string, error) {
		if seen != nil {
			*seen = [3]string{name, filter, pattern}
		}
		return path, nil
	}
}

func TestSaveExportAsWritesAndForcesTheExtension(t *testing.T) {
	dir := t.TempDir()
	var seen [3]string
	s := NewExportSaver(picking(filepath.Join(dir, "garden"), &seen))
	got, err := s.SaveExportAs("../evil/garden.png", "svg", "<svg/>")
	if err != nil {
		t.Fatal(err)
	}
	if got.Cancelled || got.Name != "garden.svg" {
		t.Fatalf("SavedFile = %+v", got)
	}
	if seen != [3]string{"garden.png.svg", "SVG image", "*.svg"} {
		t.Fatalf("dialog got %v", seen)
	}
	b, err := os.ReadFile(filepath.Join(dir, "garden.svg"))
	if err != nil || string(b) != "<svg/>" {
		t.Fatalf("file = %q, %v", b, err)
	}
	if runtime.GOOS != "windows" {
		if st, _ := os.Stat(filepath.Join(dir, "garden.svg")); st.Mode().Perm() != 0o644 {
			t.Fatalf("mode = %v", st.Mode())
		}
	}

	m := NewExportSaver(picking(filepath.Join(dir, "g.MMD"), nil))
	if got, err := m.SaveExportAs("g.mmd", "mermaid", "flowchart LR"); err != nil ||
		got.Name != "g.MMD" {
		t.Fatalf("mermaid = %+v, %v", got, err)
	}
}

func TestSaveExportAsKeepsTheModeOfAFileItReplaces(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no unix modes")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "map.svg")
	if err := os.WriteFile(target, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewExportSaver(picking(target, nil)).SaveExportAs("map.svg", "svg", "new"); err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(target)
	if b, _ := os.ReadFile(target); string(b) != "new" || st.Mode().Perm() != 0o600 {
		t.Fatalf("content %q mode %v", b, st.Mode())
	}
}

func TestSaveExportAsCancelledWritesNothing(t *testing.T) {
	got, err := NewExportSaver(picking("", nil)).SaveExportAs("a.svg", "svg", "x")
	if err != nil || !got.Cancelled || got.Name != "" {
		t.Fatalf("SaveExportAs = %+v, %v", got, err)
	}
}

func TestSaveExportAsRefusals(t *testing.T) {
	called := false
	s := NewExportSaver(func(string, string, string) (string, error) {
		called = true
		return filepath.Join(t.TempDir(), "x.svg"), nil
	})
	if _, err := s.SaveExportAs("a", "png", "x"); err == nil {
		t.Error("unknown kind accepted")
	}
	if _, err := s.SaveExportAs("a", "svg", strings.Repeat("x", maxExportBytes+1)); err == nil {
		t.Error("oversize accepted")
	}
	if called {
		t.Error("the dialog was shown for a refused request")
	}
	dir := t.TempDir()
	if _, err := NewExportSaver(picking(filepath.Join(dir, "missing", "a.svg"), nil)).SaveExportAs("a", "svg", "x"); err == nil {
		t.Error("a missing folder was ignored")
	}
}
