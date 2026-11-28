package platform

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// maxExportBytes bounds a file written by ExportSaver.
const maxExportBytes = 8 << 20

// SavedFile is the result of SaveExportAs. Cancelled is true when the person
// closed the dialog; nothing was written then and Name is empty.
type SavedFile struct {
	Name      string `json:"name"`
	Cancelled bool   `json:"cancelled"`
}

// ExportPicker shows the system save dialog with a suggested file name and a
// filter for one extension, and returns the chosen path, "" when cancelled.
type ExportPicker func(suggestedName, filterName, pattern string) (string, error)

// ExportSaver saves the SVG or Mermaid text of a map to a file the person
// picks. The shell owns the dialog and the path: the page supplies only the
// bytes, never a location.
type ExportSaver struct {
	pick ExportPicker
}

// NewExportSaver returns an ExportSaver that asks pick for the path.
func NewExportSaver(pick ExportPicker) *ExportSaver {
	return &ExportSaver{pick: pick}
}

type exportKind struct{ ext, filter string }

var exportKinds = map[string]exportKind{
	"svg":     {".svg", "SVG image"},
	"mermaid": {".mmd", "Mermaid diagram"},
}

// SaveExportAs asks where to save data (kind "svg" or "mermaid") and writes it
// there. The extension of the kind is forced onto the chosen name. The file is
// replaced atomically and keeps its mode when it existed; a new file is 0644.
// Content over 8 MiB is refused before any dialog is shown.
func (s *ExportSaver) SaveExportAs(suggestedName, kind, data string) (SavedFile, error) {
	k, ok := exportKinds[kind]
	if !ok {
		return SavedFile{}, fmt.Errorf("export: unknown kind %q", kind)
	}
	if len(data) > maxExportBytes {
		return SavedFile{}, fmt.Errorf("export: file is larger than %d bytes", maxExportBytes)
	}
	name := withExt(filepath.Base(strings.TrimSpace(suggestedName)), k.ext)
	chosen, err := s.pick(name, k.filter, "*"+k.ext)
	if err != nil {
		return SavedFile{}, fmt.Errorf("export: save dialog: %w", err)
	}
	if chosen == "" {
		return SavedFile{Cancelled: true}, nil
	}
	target := withExt(chosen, k.ext)
	if err := writeExport(target, []byte(data)); err != nil {
		return SavedFile{}, err
	}
	return SavedFile{Name: filepath.Base(target)}, nil
}

// withExt appends ext unless path already ends in it (any case).
func withExt(path, ext string) string {
	if strings.EqualFold(filepath.Ext(path), ext) {
		return path
	}
	return path + ext
}

// writeExport replaces path with data through a temp file in the same folder.
func writeExport(path string, data []byte) error {
	mode := os.FileMode(0o644)
	if st, err := os.Stat(path); err == nil {
		if st.IsDir() {
			return errors.New("export: the chosen path is a folder")
		}
		mode = st.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".pressroom-export-*")
	if err != nil {
		return fmt.Errorf("export: %w", err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // harmless once renamed
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("export: %w", err)
	}
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("export: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("export: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("export: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("export: %w", err)
	}
	return nil
}
