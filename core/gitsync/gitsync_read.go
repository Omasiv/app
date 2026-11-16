package gitsync

import (
	"context"
	"errors"
	"fmt"
	"io"

	git "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/config"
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

// FetchFile is ReadFile, but if the blob was left out of the partial clone it
// downloads it from origin, stores it in the object database and returns it.
// Files already local are read without touching the network.
func (r *Repo) FetchFile(ctx context.Context, rev, path string) ([]byte, error) {
	file, err := r.ReadFile(rev, path)
	if !errors.Is(err, ErrBlobNotLocal) {
		return file, err
	}

	hash, err := r.entry(plumbing.NewHash(rev), path)
	if err != nil {
		return nil, err
	}
	if err := r.fetchObject(ctx, hash); err != nil {
		return nil, err
	}

	return r.ReadFile(rev, path)
}

// fetchObject downloads object from origin without moving any refs
func (r *Repo) fetchObject(ctx context.Context, h plumbing.Hash) error {
	auth, err := r.opts.clientOptions(ctx)
	if err != nil {
		return err
	}
	err = r.r.FetchContext(ctx, &git.FetchOptions{
		ClientOptions: auth.opts,
		RemoteName:    remoteName,
		RefSpecs:      []config.RefSpec{config.RefSpec(h.String() + ":refs/gitsync/blob")},
		Tags:          plumbing.NoTags,
	})
	if err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) {
		return fmt.Errorf("gitsync: fetch object %s: %w", h, auth.err(err))
	}
	_ = r.r.Storer.RemoveReference("refs/gitsync/blob")
	return nil
}
