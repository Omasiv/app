package content

import (
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

// AddFile commits a file that belongs to an entry, such as a picture in its text, to the entry's draft, in one commit
// with the entry's own file, unchanged, so that the draft claims the entry (ADR 0189). The draft is the one the entry
// has, which must still be at base, or a new one named for the entry. The entry is read as Save reads it; a conflict is
// a *ConflictError and nothing is written. Saved.Path is the added file.
func AddFile(store Store, snap Snapshot, c schema.Collection, ref Ref, base, file string, data []byte, author repo.Signature) (Saved, error) {
	p, err := CheckPath(c, ref.Path)
	if err != nil {
		return Saved{}, err
	}
	if mdxRefused(p) {
		return Saved{}, ErrReadOnly
	}
	return addFile(store, snap, draftName(c.Name, Slug(p)), p, base, file, data, author)
}

// AddToSiteFile is AddFile for a single file of the site (ADR 0248).
func AddToSiteFile(store Store, snap Snapshot, f schema.File, base, file string, data []byte, author repo.Signature) (Saved, error) {
	if mdxRefused(f.Path) {
		return Saved{}, ErrReadOnly
	}
	name, src, err := openSiteFileForSave(store, snap, f, base)
	if err != nil {
		return Saved{}, err
	}
	return saveWithFile(store, name, f.Path, src, file, data, author)
}

func addFile(store Store, snap Snapshot, newName, p, base, file string, data []byte, author repo.Signature) (Saved, error) {
	name, src, err := openForSave(store, snap, newName, p, base)
	if err != nil {
		return Saved{}, err
	}
	return saveWithFile(store, name, p, src, file, data, author)
}

// saveWithFile puts a file in draft name beside p, whose text stays src.
func saveWithFile(store Store, name, p string, src []byte, file string, data []byte, author repo.Signature) (Saved, error) {
	rev, err := store.Save(name, []repo.Change{{Path: file, Content: data}, {Path: p, Content: src}}, author)
	if err != nil {
		return Saved{}, err
	}
	return Saved{Draft: name, Rev: rev.String(), Changed: true, Path: file}, nil
}
