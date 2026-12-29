package preview

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"sync"

	"github.com/Omasiv/app/core/site"
	"github.com/go-git/go-git/v5/plumbing"
)

// manifestName is the file in the folder that lists what Sync wrote there.
const manifestName = ".omasiv-preview.json"

// writeMu serialises Sync: two at once would mix two states of the site.
var writeMu sync.Mutex

// Lacks is what the site has and the folder does not.
type Lacks struct {
	Submodules []string // not fetched
	Links      []string // symbolic links, which are never followed
}

// file is one file the folder should have.
type file struct {
	from fs.FS
	id   string // changes when the content or the mode does
	mode fs.FileMode
}

// Sync makes dir hold the files of main, with the files that draft touched over them; draft may be nil. Only files that
// changed since the last Sync are written, so the generator's watcher wakes only for those, and only files that Sync wrote
// are removed. Installed packages, the generator's output and what an install did to a lockfile stay.
func Sync(dir string, main fs.FS, draft *site.View) (Lacks, error) {
	writeMu.Lock()
	defer writeMu.Unlock()
	want, lacks, err := filesOf(main, draft)
	if err != nil {
		return Lacks{}, fmt.Errorf("preview: list the site's files: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Lacks{}, fmt.Errorf("preview: %w", err)
	}
	// A root keeps every write inside dir, whatever links something else put there.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Lacks{}, fmt.Errorf("preview: %w", err)
	}
	defer func() { _ = root.Close() }()
	if err := apply(root, want); err != nil {
		return Lacks{}, fmt.Errorf("preview: %w", err)
	}
	return lacks, nil
}

func apply(root *os.Root, want map[string]file) error {
	// The files of the last Sync by path, with their ids. One that can't be read counts as none: every file is compared.
	have := map[string]string{}
	if b, err := root.ReadFile(manifestName); err == nil {
		_ = json.Unmarshal(b, &have)
	}
	if have == nil {
		have = map[string]string{}
	}
	var gone, changed []string
	for p := range have {
		if _, ok := want[p]; !ok {
			gone = append(gone, p)
		}
	}
	for p, f := range want {
		if have[p] == f.id {
			if _, err := root.Lstat(p); err == nil {
				continue
			}
		}
		changed = append(changed, p)
	}
	if len(gone) == 0 && len(changed) == 0 {
		return nil
	}
	slices.Sort(changed)
	// Listed before they are written, so a Sync that is cut short still knows its own files.
	for _, p := range changed {
		have[p] = ""
	}
	if err := saveManifest(root, have); err != nil {
		return err
	}
	// First what is gone: a file can have become a folder.
	for _, p := range gone {
		if err := root.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		delete(have, p)
		for d := path.Dir(p); d != "." && root.Remove(d) == nil; d = path.Dir(d) { // stops at a folder with something in it
		}
	}
	for _, p := range changed {
		if err := write(root, p, want[p]); err != nil {
			return err
		}
		have[p] = want[p].id
	}
	return saveManifest(root, have)
}

func write(root *os.Root, p string, f file) error {
	data, err := fs.ReadFile(f.from, p)
	if err != nil {
		return err
	}
	if err := root.MkdirAll(path.Dir(p), 0o755); err != nil {
		return err
	}
	if now, err := root.ReadFile(p); err != nil || !bytes.Equal(now, data) {
		if err := root.WriteFile(p, data, f.mode); err != nil {
			return err
		}
	}
	return root.Chmod(p, f.mode)
}

func saveManifest(root *os.Root, have map[string]string) error {
	b, err := json.Marshal(have)
	if err != nil {
		return err
	}
	return root.WriteFile(manifestName, b, 0o644)
}

// filesOf lists the files of main with the draft's over them.
func filesOf(main fs.FS, draft *site.View) (map[string]file, Lacks, error) {
	files := map[string]file{}
	var lacks Lacks
	add := func(from fs.FS, p string, info fs.FileInfo) error {
		switch {
		case info.Mode()&fs.ModeSymlink != 0:
			lacks.Links = append(lacks.Links, p)
			return nil
		case info.Mode()&fs.ModeIrregular != 0:
			lacks.Submodules = append(lacks.Submodules, p)
			return nil
		case !info.Mode().IsRegular():
			return nil
		}
		f := file{from: from, mode: 0o644}
		if info.Mode()&0o100 != 0 {
			f.mode = 0o755
		}
		h, ok := info.Sys().(plumbing.Hash)
		if !ok {
			b, err := fs.ReadFile(from, p)
			if err != nil {
				return err
			}
			h = plumbing.ComputeHash(plumbing.BlobObject, b)
		}
		f.id = fmt.Sprintf("%s %o", h, f.mode)
		files[p] = f
		return nil
	}
	err := fs.WalkDir(main, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.EqualFold(d.Name(), ".git") || p == manifestName {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return add(main, p, info)
	})
	if err != nil || draft == nil {
		return files, lacks, err
	}
	for _, p := range draft.Touched {
		delete(files, p)
		info, err := fs.Stat(draft.FS, p)
		if errors.Is(err, fs.ErrNotExist) {
			continue // the draft deletes it
		}
		if err != nil {
			return nil, Lacks{}, err
		}
		if err := add(draft.FS, p, info); err != nil {
			return nil, Lacks{}, err
		}
	}
	return files, lacks, nil
}
