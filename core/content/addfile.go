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
	name, src, err := openForSave(store, snap, c, p, base)
	if err != nil {
		return Saved{}, err
	}
	rev, err := store.Save(name, []repo.Change{{Path: file, Content: data}, {Path: p, Content: src}}, author)
	if err != nil {
		return Saved{}, err
	}
	return Saved{Draft: name, Rev: rev.String(), Changed: true, Path: file}, nil
}
