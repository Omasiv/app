package api

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// maxSaveFileBytes bounds a file written by SaveExportFile.
const maxSaveFileBytes = 8 << 20

// ErrSaveFile is returned when SaveExportFile refuses a path or content.
var ErrSaveFile = errors.New("file cannot be saved")

// SaveExportFile writes content to path, a file the person chose in the native
// save dialog (the shell shows it; core never picks a path). Only absolute
// paths ending in .svg or .mmd are accepted, so the call cannot be used to
// overwrite arbitrary files, and content is capped at 8 MiB. The file is
// replaced atomically.
func (s *Service) SaveExportFile(path, content string) error {
	if !filepath.IsAbs(path) {
		return fmt.Errorf("%w: %q is not an absolute path", ErrSaveFile, path)
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".svg", ".mmd":
	default:
		return fmt.Errorf("%w: only .svg and .mmd files are written", ErrSaveFile)
	}
	if len(content) > maxSaveFileBytes {
		return fmt.Errorf("%w: file is larger than %d bytes", ErrSaveFile, maxSaveFileBytes)
	}
	return writeFileAtomic(filepath.Dir(path), filepath.Base(path), []byte(content), "export")
}
