package repo

import (
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/filemode"
)

// Refs lists the refs whose full name starts with prefix, with the hash each points to. Local
// branches are under refs/heads/, remote-tracking refs under refs/remotes/origin/ (see Fetch).
func (r *Repo) Refs(prefix string) (map[string]plumbing.Hash, error) {
	out := map[string]plumbing.Hash{}
	iter, err := r.git.References()
	if err != nil {
		return nil, &Error{Code: CodeNotFound, Err: err}
	}
	defer iter.Close()
	err = iter.ForEach(func(ref *plumbing.Reference) error {
		name := ref.Name().String()
		if ref.Type() == plumbing.HashReference && strings.HasPrefix(name, prefix) {
			out[name] = ref.Hash()
		}
		return nil
	})
	if err != nil {
		return nil, &Error{Code: CodeNotFound, Err: err}
	}
	return out, nil
}

// Ref returns the hash one ref points to, by its full name. ok is false when there is no such ref. It reads only that ref,
// so its cost does not grow with the number of refs, as that of Refs does.
func (r *Repo) Ref(name string) (h plumbing.Hash, ok bool, err error) {
	ref, err := r.git.Storer.Reference(plumbing.ReferenceName(name))
	switch {
	case err == nil && ref.Type() == plumbing.HashReference:
		return ref.Hash(), true, nil
	case err == nil || errors.Is(err, plumbing.ErrReferenceNotFound):
		return plumbing.ZeroHash, false, nil
	}
	// A folder of refs has this name, or the file cannot be read: the listing tells which.
	refs, err := r.Refs(name)
	if err != nil {
		return plumbing.ZeroHash, false, err
	}
	h, ok = refs[name]
	return h, ok, nil
}

// refMu serialises the writes of local refs, so that DeleteRefAt does not remove a ref that was just moved. It is for the
// whole package: each call from a shell opens its own Repo on the same clone.
var refMu sync.Mutex

// SetRef points a local ref at h. It is for local state only; it never talks to origin.
func (r *Repo) SetRef(name string, h plumbing.Hash) error {
	if !strings.HasPrefix(name, "refs/") {
		return &Error{Code: CodeInvalid, Ref: name, Err: errors.New("ref must start with refs/")}
	}
	refMu.Lock()
	defer refMu.Unlock()
	if err := r.git.Storer.SetReference(plumbing.NewHashReference(plumbing.ReferenceName(name), h)); err != nil {
		return &Error{Code: CodeNotFound, Ref: name, Err: err}
	}
	return nil
}

// DeleteRef removes a local ref. A ref that is not there is not an error.
func (r *Repo) DeleteRef(name string) error {
	if !strings.HasPrefix(name, "refs/") {
		return &Error{Code: CodeInvalid, Ref: name, Err: errors.New("ref must start with refs/")}
	}
	if err := r.git.Storer.RemoveReference(plumbing.ReferenceName(name)); err != nil {
		return &Error{Code: CodeNotFound, Ref: name, Err: err}
	}
	return nil
}

// DeleteRefAt removes a local ref only while it points at h. A ref that has moved, or is not there, is left as it is.
func (r *Repo) DeleteRefAt(name string, h plumbing.Hash) error {
	refMu.Lock()
	defer refMu.Unlock()
	refs, err := r.Refs(name)
	if err != nil {
		return err
	}
	if at, ok := refs[name]; !ok || at != h {
		return nil
	}
	return r.DeleteRef(name)
}

// Message returns the full message of the commit at rev, from local objects only.
func (r *Repo) Message(rev string) (string, error) {
	c, err := r.resolve(rev)
	if err != nil {
		return "", err
	}
	return c.Message, nil
}

// PathHash returns the blob hash of path at rev, without loading the blob, so it works for a
// file the partial clone left out. found is false when the path is absent at rev.
func (r *Repo) PathHash(rev, path string) (h plumbing.Hash, found bool, err error) {
	c, err := r.resolve(rev)
	if err != nil {
		return plumbing.ZeroHash, false, err
	}
	t, err := c.Tree()
	if err != nil {
		return plumbing.ZeroHash, false, &Error{Code: CodeNotFound, Path: path, Err: err}
	}
	e, err := t.FindEntry(path)
	if err != nil {
		return plumbing.ZeroHash, false, nil
	}
	if e.Mode == filemode.Dir {
		return plumbing.ZeroHash, false, &Error{Code: CodeNotFound, Path: path, Err: errors.New("path is a directory")}
	}
	return e.Hash, true, nil
}

// CommitTime is when revision rev was committed.
func (r *Repo) CommitTime(rev string) (time.Time, error) {
	c, err := r.resolve(rev)
	if err != nil {
		return time.Time{}, err
	}
	return c.Committer.When, nil
}
