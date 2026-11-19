package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/webxsid/pressroom/core/gitsync"
)

const workspaceManifest = ".pressroom-preview.json"

// workspaceResult is what syncWorkspace did.
type workspaceResult struct {
	Written, Removed int
	NotOnDevice      []string // files in the site that are too large to be in the clone
	Submodules       []string // submodule paths, which are not fetched
}

// previewDir is where a site's preview workspace lives.
func (s *Service) previewDir(siteID string) string {
	return filepath.Join(s.dataDir, "preview", siteID)
}

// syncWorkspace makes dir hold the site's files, as a generator needs them.
// It writes only files that differ (so a watcher is not woken for nothing),
// removes files it wrote earlier that the site no longer has, and leaves
// everything else alone: the generator's output and caches, installed
// packages, files the user added. A manifest in dir lists what it wrote.
// Files that are not on the device, symlinks and submodules are not written.
func syncWorkspace(site fs.FS, dir string) (workspaceResult, error) {
	var res workspaceResult
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return res, err
	}
	before := map[string]bool{}
	if b, err := os.ReadFile(filepath.Join(dir, workspaceManifest)); err == nil {
		var m struct{ Files []string }
		if json.Unmarshal(b, &m) == nil {
			for _, p := range m.Files {
				before[p] = true
			}
		}
	}
	now := map[string]bool{}
	err := fs.WalkDir(site, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == ".git" || strings.HasPrefix(p, ".git/") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		switch {
		case d.Type()&fs.ModeIrregular != 0:
			res.Submodules = append(res.Submodules, p)
			return nil
		case !d.Type().IsRegular():
			return nil // a symlink: never followed
		}
		data, err := fs.ReadFile(site, p)
		if errors.Is(err, gitsync.ErrBlobNotLocal) {
			res.NotOnDevice = append(res.NotOnDevice, p)
			return nil
		}
		if err != nil {
			return err
		}
		now[p] = true
		target := filepath.Join(dir, filepath.FromSlash(p))
		if cur, err := os.ReadFile(target); err == nil && bytes.Equal(cur, data) {
			return nil
		}
		if err := writeWorkspaceFile(dir, p, data); err != nil {
			return err
		}
		res.Written++
		return nil
	})
	if err != nil {
		return res, err
	}
	for p := range before {
		if now[p] || !fs.ValidPath(p) {
			continue
		}
		if err := os.Remove(filepath.Join(dir, filepath.FromSlash(p))); err == nil {
			res.Removed++
			for d := path.Dir(p); d != "."; d = path.Dir(d) { // empty folders go too
				if os.Remove(filepath.Join(dir, filepath.FromSlash(d))) != nil {
					break
				}
			}
		}
	}
	files := make([]string, 0, len(now))
	for p := range now {
		files = append(files, p)
	}
	sort.Strings(files)
	b, _ := json.Marshal(struct{ Files []string }{files})
	return res, os.WriteFile(filepath.Join(dir, workspaceManifest), b, 0o644)
}

// writeWorkspaceFile writes one file of the site into dir; p must be a path
// inside the site.
func writeWorkspaceFile(dir, p string, data []byte) error {
	if !fs.ValidPath(p) || p == "." || strings.Contains(p, `\`) {
		return errors.New("preview: " + p + " is not a path in the site")
	}
	target := filepath.Join(dir, filepath.FromSlash(p))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, data, 0o644)
}

// addToManifest records p as written by the sync, so a later sync removes it
// when the site does not have it.
func addToManifest(dir, p string) error {
	var m struct{ Files []string }
	name := filepath.Join(dir, workspaceManifest)
	if b, err := os.ReadFile(name); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	for _, f := range m.Files {
		if f == p {
			return nil
		}
	}
	m.Files = append(m.Files, p)
	sort.Strings(m.Files)
	b, _ := json.Marshal(m)
	return os.WriteFile(name, b, 0o644)
}
