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
	"github.com/go-git/go-git/v5/plumbing"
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

// Restore records an edit that puts back entry p as it was at revision rev, in its draft (as Save does): the file,
// and for a page bundle every file in its folder, with files the bundle has since gained removed. base is Entry.Base
// as it was opened. Publish the draft to make the restore live.
// The entry keeps its links to what was made from it as they are now, so a restore never posts it again (ADR 0222).
func Restore(ctx context.Context, s *site.Site, snap Snapshot, c schema.Collection, p, rev, base string, author repo.Signature) (Saved, error) {
	p, err := CheckPath(c, p)
	if err != nil {
		return Saved{}, err
	}
	if mdxRefused(p) {
		return Saved{}, ErrReadOnly
	}
	h, err := revHash(rev)
	if err != nil {
		return Saved{}, err
	}
	old, err := s.Revision(rev)
	if err != nil {
		return Saved{}, err
	}
	if _, err := fs.Stat(old, p); errors.Is(err, fs.ErrNotExist) {
		return Saved{}, fmt.Errorf("content: entry %s at %s: %w", p, rev, repo.ErrNotFound)
	} else if err != nil {
		return Saved{}, err
	}
	revFiles, err := entryFiles(c, old, p)
	if err != nil {
		return Saved{}, err
	}
	if err := s.Fetch(ctx, h, revFiles...); err != nil {
		return Saved{}, err
	}
	name, _, err := openForSave(s, snap, draftName(c.Name, Slug(p)), p, base)
	if err != nil {
		return Saved{}, err
	}
	cur, onMain := snap.Main, true
	if d, has := snap.owner(p); has {
		cur, onMain = d.FS, false
	}
	curFiles, err := entryFiles(c, cur, p)
	if err != nil {
		return Saved{}, err
	}
	if onMain {
		if err := ensureFiles(snap, curFiles...); err != nil {
			return Saved{}, err
		}
	}
	// A file another draft changes cannot be restored here.
	owned := func(f string) error {
		if d, has := snap.owner(f); has && d.Name != name {
			return &ConflictError{Kind: ConflictHasDraft, Path: f,
				Msg: f + " has a draft (" + d.Name + "); publish or discard it first"}
		}
		return nil
	}
	var changes []repo.Change
	inRev := map[string]bool{}
	for _, f := range revFiles {
		inRev[f] = true
		want, err := fs.ReadFile(old, f)
		if err != nil {
			return Saved{}, err
		}
		have, err := fs.ReadFile(cur, f)
		if err == nil && bytes.Equal(want, have) {
			continue
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return Saved{}, err
		}
		if err == nil && f == p {
			if want, err = withLinksOf(snap.Main, want, have); err != nil {
				return Saved{}, err
			}
			if bytes.Equal(want, have) {
				continue
			}
		}
		if err := owned(f); err != nil {
			return Saved{}, err
		}
		changes = append(changes, repo.Change{Path: f, Content: want})
	}
	for _, f := range curFiles {
		if inRev[f] {
			continue
		}
		if err := owned(f); err != nil {
			return Saved{}, err
		}
		changes = append(changes, repo.Change{Path: f, Delete: true})
	}
	if len(changes) == 0 {
		return Saved{Draft: name, Rev: base}, nil
	}
	r, err := s.Save(name, changes, author)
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
