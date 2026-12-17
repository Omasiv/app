package repo

import (
	"errors"
	"strings"
	"time"

	git "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/filemode"
	"github.com/go-git/go-git/v6/plumbing/object"
	"github.com/go-git/go-git/v6/plumbing/storer"
)

// FileRevision is a commit that changed a file: it added, changed or removed it.
type FileRevision struct {
	Rev     string
	Message string
	Author  string
	When    time.Time
}

// FileHistory lists, newest first, the commits up to rev that changed path. A commit changes path when the file's
// content at that commit differs from its first parent's, so a commit that only touches other files is skipped.
// limit (> 0) caps the list; more says whether there were further changes past it. Trees are local in a blob-free
// clone, so no file content is fetched.
func (r *Repo) FileHistory(rev, path string, limit int) (out []FileRevision, more bool, err error) {
	path, err = cleanPath(path)
	if err != nil {
		return nil, false, err
	}
	start, err := r.resolve(rev)
	if err != nil {
		return nil, false, err
	}
	iter, err := r.git.Log(&git.LogOptions{From: start.Hash})
	if err != nil {
		return nil, false, &Error{Code: CodeNetwork, Err: err}
	}
	defer iter.Close()
	out = []FileRevision{}
	err = iter.ForEach(func(c *object.Commit) error {
		now, err := blobAt(c, path)
		if err != nil {
			return err
		}
		var before plumbing.Hash
		if c.NumParents() > 0 {
			parent, err := c.Parent(0)
			if err != nil {
				return err
			}
			if before, err = blobAt(parent, path); err != nil {
				return err
			}
		}
		if now == before {
			return nil
		}
		if limit > 0 && len(out) == limit {
			more = true
			return storer.ErrStop
		}
		out = append(out, FileRevision{
			Rev: c.Hash.String(), Message: strings.TrimSpace(c.Message), Author: c.Author.Name, When: c.Author.When,
		})
		return nil
	})
	if err != nil && !errors.Is(err, storer.ErrStop) {
		return nil, false, &Error{Code: CodeNetwork, Path: path, Err: err}
	}
	return out, more, nil
}

// blobAt is the hash of path in commit c; the zero hash when the commit has no such file.
func blobAt(c *object.Commit, path string) (plumbing.Hash, error) {
	t, err := c.Tree()
	if err != nil {
		return plumbing.ZeroHash, &Error{Code: CodeNotFound, Path: path, Err: err}
	}
	e, err := t.FindEntry(path)
	if errors.Is(err, object.ErrEntryNotFound) || errors.Is(err, object.ErrDirectoryNotFound) {
		return plumbing.ZeroHash, nil
	}
	if err != nil {
		return plumbing.ZeroHash, &Error{Code: CodeNotFound, Path: path, Err: err}
	}
	if e.Mode == filemode.Dir {
		return plumbing.ZeroHash, nil
	}
	return e.Hash, nil
}
