package content

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

// Delete records a draft that deletes entry ref. A bundle (an index file in its own folder) takes its
// folder with it. base is Entry.Base as it was opened. An entry that a draft already changes is refused:
// publish or discard that draft first.
func Delete(store Store, snap Snapshot, c schema.Collection, ref Ref, base string, author repo.Signature) (Saved, error) {
	p, err := CheckPath(c, ref.Path)
	if err != nil {
		return Saved{}, err
	}
	if d, has := snap.owner(p); has {
		return Saved{}, &ConflictError{Kind: ConflictHasDraft, Path: p,
			Msg: p + " has a draft (" + d.Name + "); publish or discard it first"}
	}
	if base == "" {
		return Saved{}, fmt.Errorf("content: the entry's base revision is required; open the entry first: %w", repo.ErrInvalid)
	}
	if err := snap.Ensure(p); err != nil {
		return Saved{}, err
	}
	src, err := fs.ReadFile(snap.Main, p)
	if errors.Is(err, fs.ErrNotExist) {
		return Saved{}, fmt.Errorf("content: entry %s: %w", p, repo.ErrNotFound)
	}
	if err != nil {
		return Saved{}, err
	}
	if err := sameAt(store, snap, base, p, src); err != nil {
		return Saved{}, err
	}
	files, err := entryFiles(c, snap.Main, p)
	if err != nil {
		return Saved{}, err
	}
	changes := make([]repo.Change, 0, len(files))
	for _, f := range files {
		if d, has := snap.owner(f); has {
			return Saved{}, &ConflictError{Kind: ConflictHasDraft, Path: f,
				Msg: f + " has a draft (" + d.Name + "); publish or discard it first"}
		}
		changes = append(changes, repo.Change{Path: f, Delete: true})
	}
	name := uniqueDraftName(draftName(c.Name, Slug(p)), snap.Drafts)
	rev, err := store.Save(name, changes, author)
	if err != nil {
		return Saved{}, err
	}
	return Saved{Draft: name, Rev: rev.String(), Changed: true}, nil
}

// entryFiles lists the files an entry is made of: the entry itself, or a bundle's whole folder. The folder
// must sit directly in the collection's, never the collection itself.
func entryFiles(c schema.Collection, site fs.FS, p string) ([]string, error) {
	base := path.Base(p)
	d := path.Dir(p)
	col := strings.TrimSuffix(collectionDir(c), "/")
	if col == "" {
		col = "."
	}
	if !strings.HasPrefix(base, "index.") || d == col || path.Dir(d) != col {
		return []string{p}, nil
	}
	var files []string
	err := fs.WalkDir(site, d, func(f string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !e.IsDir() {
			files = append(files, f)
		}
		return nil
	})
	return files, err
}
