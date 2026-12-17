package content

import (
	"errors"
	"io/fs"
	"sort"
	"strings"

	"github.com/Omasiv/app/core/schema"
)

// MaxEntries bounds how many entries a listing returns; the newest (the last names, for dated file names)
// are kept.
const MaxEntries = 5000

// List is a collection's entries, newest first.
type List struct {
	Entries   []Summary `json:"entries"` // never null
	Truncated bool      `json:"truncated"`
}

// Entries lists collection c of site. At most limit entry files are read (MaxEntries when limit is 0).
// A folder that does not exist yet is an empty list.
func Entries(site fs.FS, c schema.Collection, limit int) (List, error) {
	if limit <= 0 || limit > MaxEntries {
		limit = MaxEntries
	}
	dir := strings.TrimSuffix(collectionDir(c), "/")
	if dir == "" {
		dir = "."
	}
	des, err := fs.ReadDir(site, dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return List{}, err
	}
	// Names first (one tree read), then the last limit of them.
	var cands []fs.DirEntry
	for _, de := range des {
		if (!de.IsDir() && isEntryName(de.Name())) || (de.IsDir() && isFolderName(de.Name())) {
			cands = append(cands, de)
		}
	}
	truncated := false
	if len(cands) > limit {
		cands, truncated = cands[len(cands)-limit:], true
	}
	var paths []string
	for _, de := range cands {
		name := de.Name()
		if !de.IsDir() {
			paths = append(paths, collectionDir(c)+name)
			continue
		}
		for _, idx := range []string{"index.md", "_index.md"} {
			p := collectionDir(c) + name + "/" + idx
			if _, err := fs.Stat(site, p); err == nil {
				paths = append(paths, p)
				break
			}
		}
	}
	out := List{Entries: []Summary{}, Truncated: truncated}
	for _, p := range paths {
		s := summarise(site, p, c.Fields)
		s.Ref.Collection = c.Name
		out.Entries = append(out.Entries, s)
	}
	sort.SliceStable(out.Entries, func(i, j int) bool {
		a, b := out.Entries[i], out.Entries[j]
		if a.Date != b.Date {
			return a.Date > b.Date
		}
		return strings.ToLower(a.Title) < strings.ToLower(b.Title)
	})
	return out, nil
}
