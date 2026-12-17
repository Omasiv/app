package content

import (
	"errors"
	"io/fs"
	"sort"
	"strings"
	"time"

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

// Entries lists collection c as the snapshot shows it: the publish branch, with each entry's draft
// applied, and entries that exist only in a draft. At most limit entry files are read (MaxEntries when
// limit is 0). A folder that does not exist yet is an empty list.
func Entries(snap Snapshot, c schema.Collection, limit int) (List, error) {
	if limit <= 0 || limit > MaxEntries {
		limit = MaxEntries
	}
	dir := strings.TrimSuffix(collectionDir(c), "/")
	if dir == "" {
		dir = "."
	}
	des, err := fs.ReadDir(snap.Main, dir)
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
			if _, err := fs.Stat(snap.Main, p); err == nil {
				paths = append(paths, p)
				break
			}
		}
	}
	out := List{Entries: []Summary{}, Truncated: truncated}
	onMain := map[string]bool{}
	for _, p := range paths {
		onMain[p] = true
		out.Entries = append(out.Entries, row(snap, c, p, true))
	}
	// Draft-only entries: a draft creates a file this list does not have yet.
	seen := map[string]bool{}
	for _, d := range snap.Drafts {
		for _, p := range d.Touched {
			if seen[p] || onMain[p] {
				continue
			}
			if _, err := CheckPath(c, p); err != nil {
				continue
			}
			if _, err := fs.Stat(d.FS, p); err != nil {
				continue // the draft deletes nothing here: the file is not there either
			}
			seen[p] = true
			out.Entries = append(out.Entries, row(snap, c, p, false))
		}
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

// row is one list row for p. onMain says whether the publish branch has the file.
func row(snap Snapshot, c schema.Collection, p string, onMain bool) Summary {
	d, has := snap.owner(p)
	var s Summary
	switch {
	case has && deletedIn(d, p) && onMain:
		// The draft deletes the entry: it is shown as on the publish branch, marked pending.
		s = summarise(snap.Main, p, c.Fields)
		s.Pending = "delete"
	case has && !deletedIn(d, p):
		s = summarise(d.FS, p, c.Fields) // the row shows the draft's version
	default:
		s = summarise(snap.Main, p, c.Fields)
	}
	s.Ref.Collection = c.Name
	s.HasDraft = has
	s.DraftOnly = has && !onMain
	if has {
		s.EditedAt = d.When.Format(time.RFC3339)
	}
	return s
}
