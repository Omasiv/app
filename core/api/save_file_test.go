package api

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveExportFile(t *testing.T) {
	s, _ := noteService(t)
	dir := t.TempDir()
	target := filepath.Join(dir, "map.svg")
	if err := os.WriteFile(target, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveExportFile(target, "<svg/>"); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(target); string(got) != "<svg/>" {
		t.Fatalf("file = %q", got)
	}
	if err := s.SaveExportFile(filepath.Join(dir, "map.MMD"), "flowchart LR"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"map.svg", filepath.Join(dir, "notes.md"), filepath.Join(dir, "x")} {
		if err := s.SaveExportFile(bad, "x"); !errors.Is(err, ErrSaveFile) {
			t.Errorf("SaveExportFile(%q) = %v", bad, err)
		}
	}
	if err := s.SaveExportFile(filepath.Join(dir, "a.svg"), string(make([]byte, maxSaveFileBytes+1))); !errors.Is(err, ErrSaveFile) {
		t.Errorf("oversize = %v", err)
	}
	if err := s.SaveExportFile(filepath.Join(dir, "missing", "a.svg"), "x"); err == nil {
		t.Error("a missing folder was created or ignored")
	}
}
