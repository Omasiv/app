package repo

import (
	"errors"
	"strings"
	"time"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/filemode"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/storer"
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

// FilesAdded gives, for each file directly in dir at rev, when the commit that added it was made: one walk of the history,
// newest first, comparing the folder's listing in each commit with its first parent's. A file added, removed and added
// again has the earliest time. Trees are local in a blob-free clone, so no file content is fetched.
func (r *Repo) FilesAdded(rev, dir string) (map[string]time.Time, error) {
	dir, err := cleanPath(dir)
	if err != nil {
		return nil, err
	}
	start, err := r.resolve(rev)
	if err != nil {
		return nil, err
	}
	now, err := folderAt(start, dir)
	if err != nil {
		return nil, err
	}
	out := make(map[string]time.Time, len(now))
	if len(now) == 0 {
		return out, nil
	}
	iter, err := r.git.Log(&git.LogOptions{From: start.Hash})
	if err != nil {
		return nil, &Error{Code: CodeNetwork, Err: err}
	}
	defer iter.Close()
	err = iter.ForEach(func(c *object.Commit) error {
		files, err := folderAt(c, dir)
		if err != nil {
			return err
		}
		var before map[string]plumbing.Hash
		if c.NumParents() > 0 {
			parent, err := c.Parent(0)
			if err != nil {
				return err
			}
			if before, err = folderAt(parent, dir); err != nil {
				return err
			}
		}
		for name := range files {
			if _, kept := now[name]; !kept {
				continue
			}
			if _, had := before[name]; !had {
				out[name] = c.Author.When
			}
		}
		return nil
	})
	if err != nil {
		return nil, &Error{Code: CodeNetwork, Path: dir, Err: err}
	}
	return out, nil
}

// folderAt lists the files directly in dir in commit c, by name; nil when there is no such folder.
func folderAt(c *object.Commit, dir string) (map[string]plumbing.Hash, error) {
	t, err := c.Tree()
	if err != nil {
		return nil, &Error{Code: CodeNotFound, Path: dir, Err: err}
	}
	sub, err := t.Tree(dir)
	if errors.Is(err, object.ErrDirectoryNotFound) || errors.Is(err, object.ErrEntryNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, &Error{Code: CodeNotFound, Path: dir, Err: err}
	}
	out := make(map[string]plumbing.Hash, len(sub.Entries))
	for _, e := range sub.Entries {
		if e.Mode != filemode.Dir {
			out[e.Name] = e.Hash
		}
	}
	return out, nil
}
