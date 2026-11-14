package gitsync

import (
	"errors"
	"fmt"
	"io"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/object"
)

// ReadFile reads path at rev from the object database.
func (r *Repo) ReadFile(rev, path string) ([]byte, error) {
	h, err := r.entry(plumbing.NewHash(rev), path)
	if err != nil {
		return nil, err
	}
	if h.IsZero() {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, path)
	}
	b, err := r.r.BlobObject(h)
	if errors.Is(err, plumbing.ErrObjectNotFound) {
		return nil, fmt.Errorf("%w: %s", ErrBlobNotLocal, path)
	}
	if err != nil {
		return nil, err
	}
	rd, err := b.Reader()
	if err != nil {
		return nil, err
	}
	defer rd.Close()
	return io.ReadAll(rd)
}

// entry returns the blob hash at path in commit c, or ZeroHash if absent.
func (r *Repo) entry(c plumbing.Hash, path string) (plumbing.Hash, error) {
	commit, err := r.r.CommitObject(c)
	if err != nil {
		return plumbing.ZeroHash, fmt.Errorf("gitsync: commit %s: %w", c, err)
	}
	tree, err := commit.Tree()
	if err != nil {
		return plumbing.ZeroHash, err
	}
	e, err := tree.FindEntry(path)
	if errors.Is(err, object.ErrEntryNotFound) || errors.Is(err, object.ErrDirectoryNotFound) {
		return plumbing.ZeroHash, nil
	}
	if err != nil {
		return plumbing.ZeroHash, err
	}
	return e.Hash, nil
}
