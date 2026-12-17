package content

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
	"github.com/go-git/go-git/v6/plumbing"
)

// History lists, newest first, the publish-branch commits that changed entry p (see site.History). limit (> 0)
// caps the list; more says whether there are further changes past it.
func History(s *site.Site, c schema.Collection, p string, limit int) ([]repo.FileRevision, bool, error) {
	p, err := CheckPath(c, p)
	if err != nil {
		return nil, false, err
	}
	return s.History(p, limit)
}

// OpenAt opens entry p as it was at publish-branch revision rev: read-only. The file is fetched if this device never
// had it.
func OpenAt(ctx context.Context, s *site.Site, c schema.Collection, p, rev string) (Entry, error) {
	p, err := CheckPath(c, p)
	if err != nil {
		return Entry{}, err
	}
	fsys, err := fetchAt(ctx, s, rev, p)
	if err != nil {
		return Entry{}, err
	}
	e, err := Open(Snapshot{Main: fsys, Rev: rev}, c, p)
	if err != nil {
		return Entry{}, err
	}
	e.ReadOnly, e.ReadOnlyReason = true, "an earlier version"
	return e, nil
}

// Restore records an edit to entry p that puts back the bytes it had at revision rev, in its draft (as Save does).
// base is Entry.Base as it was opened. Publish the draft to make the restore live.
func Restore(ctx context.Context, s *site.Site, snap Snapshot, c schema.Collection, p, rev, base string, author repo.Signature) (Saved, error) {
	p, err := CheckPath(c, p)
	if err != nil {
		return Saved{}, err
	}
	if mdxRefused(p) {
		return Saved{}, ErrReadOnly
	}
	fsys, err := fetchAt(ctx, s, rev, p)
	if err != nil {
		return Saved{}, err
	}
	old, err := fs.ReadFile(fsys, p)
	if errors.Is(err, fs.ErrNotExist) {
		return Saved{}, fmt.Errorf("content: entry %s at %s: %w", p, rev, repo.ErrNotFound)
	}
	if err != nil {
		return Saved{}, err
	}
	name, src, err := openForSave(s, snap, c, p, base)
	if err != nil {
		return Saved{}, err
	}
	if bytes.Equal(old, src) {
		return Saved{Draft: name, Rev: base}, nil
	}
	r, err := s.Save(name, []repo.Change{{Path: p, Content: old}}, author)
	if err != nil {
		return Saved{}, err
	}
	return Saved{Draft: name, Rev: r.String(), Changed: true}, nil
}

// fetchAt makes sure the file p at rev is on this device and returns the revision's files.
func fetchAt(ctx context.Context, s *site.Site, rev, p string) (fs.FS, error) {
	h, err := revHash(rev)
	if err != nil {
		return nil, err
	}
	if err := s.Fetch(ctx, h, p); err != nil {
		return nil, err
	}
	return s.Revision(rev)
}

// revHash reads a full commit id. Shorter ids are refused: the history names full ids.
func revHash(rev string) (plumbing.Hash, error) {
	if len(rev) != 40 {
		return plumbing.ZeroHash, fmt.Errorf("content: the revision must be a full commit id: %w", repo.ErrInvalid)
	}
	return plumbing.NewHash(rev), nil
}
