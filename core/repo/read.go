package repo

import (
	"context"
	"errors"
	"fmt"
	"io"

	git "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/config"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/filemode"
	"github.com/go-git/go-git/v6/plumbing/object"
)

// ReadFile returns the content of path at rev, from local objects only. It never touches the
// network. If the file's blob was left out of the partial clone, it returns ErrBlobNotLocal;
// call FetchFile to download it.
func (r *Repo) ReadFile(rev, path string) ([]byte, error) {
	e, err := r.entry(rev, path)
	if err != nil {
		return nil, err
	}
	blob, err := r.git.BlobObject(e.Hash)
	if errors.Is(err, plumbing.ErrObjectNotFound) {
		return nil, &Error{Code: CodeBlobNotLocal, Path: path, Err: err}
	}
	if err != nil {
		return nil, &Error{Code: CodeNotFound, Path: path, Err: err}
	}
	rd, err := blob.Reader()
	if err != nil {
		return nil, &Error{Code: CodeNotFound, Path: path, Err: err}
	}
	defer func() { _ = rd.Close() }()
	b, err := io.ReadAll(rd)
	if err != nil {
		return nil, &Error{Code: CodeNetwork, Path: path, Err: err}
	}
	return b, nil
}

// entry finds path in the tree of rev. Trees are always local in a blob:none clone, so this
// works for a file whose blob is missing. It does not load the blob.
func (r *Repo) entry(rev, path string) (object.TreeEntry, error) {
	c, err := r.resolve(rev)
	if err != nil {
		return object.TreeEntry{}, err
	}
	t, err := c.Tree()
	if err != nil {
		return object.TreeEntry{}, &Error{Code: CodeNotFound, Path: path, Err: err}
	}
	e, err := t.FindEntry(path)
	if err != nil {
		return object.TreeEntry{}, &Error{Code: CodeNotFound, Path: path, Err: err}
	}
	if e.Mode == filemode.Dir {
		return object.TreeEntry{}, &Error{Code: CodeNotFound, Path: path,
			Err: errors.New("path is a directory")}
	}
	return *e, nil
}

// FetchFile is ReadFile, but if the blob is not local it downloads that one object from origin
// by its hash, stores it, and reads again. It moves no branch or tag. Files already local are
// read without touching the network. rev may be any commit the clone holds, including one from
// the file's history.
func (r *Repo) FetchFile(ctx context.Context, rev, path string) ([]byte, error) {
	b, err := r.ReadFile(rev, path)
	if !errors.Is(err, ErrBlobNotLocal) {
		return b, err
	}
	e, err := r.entry(rev, path)
	if err != nil {
		return nil, err
	}
	if err := r.fetchObject(ctx, e.Hash); err != nil {
		return nil, err
	}
	return r.ReadFile(rev, path)
}

// fetchObject downloads one object by hash into the object database and leaves no ref behind.
// It needs the server to accept a request for a reachable object by its hash.
func (r *Repo) fetchObject(ctx context.Context, h plumbing.Hash) error {
	a, err := r.opts.access(ctx)
	if err != nil {
		return err
	}
	const tmpRef = "refs/omasiv/fetch-object"
	err = r.opts.run("fetchObject", func(progress io.Writer) error {
		return r.git.FetchContext(ctx, &git.FetchOptions{
			RemoteName:    remoteName,
			RefSpecs:      []config.RefSpec{config.RefSpec(h.String() + ":" + tmpRef)},
			Tags:          git.NoTags,
			ClientOptions: a.opts,
			Progress:      progress,
		})
	})
	// Always drop the temporary ref, even if the fetch failed.
	_ = r.git.Storer.RemoveReference(plumbing.ReferenceName(tmpRef))
	if err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) {
		return a.classify(fmt.Errorf("fetch object %s: %w", h, err), r.url)
	}
	return nil
}
