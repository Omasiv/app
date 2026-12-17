package repo

import (
	"sort"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/object"
)

// MergeBase returns a common ancestor of a and b, the nearest one when there are several. ok is
// false when they share no history. It reads commits and trees only, so it works on a partial
// clone.
func (r *Repo) MergeBase(a, b string) (h plumbing.Hash, ok bool, err error) {
	ca, err := r.resolve(a)
	if err != nil {
		return plumbing.ZeroHash, false, err
	}
	cb, err := r.resolve(b)
	if err != nil {
		return plumbing.ZeroHash, false, err
	}
	bases, err := ca.MergeBase(cb)
	if err != nil {
		return plumbing.ZeroHash, false, &Error{Code: CodeNotFound, Err: err}
	}
	if len(bases) == 0 {
		return plumbing.ZeroHash, false, nil
	}
	return bases[0].Hash, true, nil
}

// ChangedPaths returns the files whose content or existence differs between the trees of from
// and to, sorted. A file present on one side only is included. It compares tree entries, so it
// never loads a blob.
func (r *Repo) ChangedPaths(from, to string) ([]string, error) {
	cf, err := r.resolve(from)
	if err != nil {
		return nil, err
	}
	ct, err := r.resolve(to)
	if err != nil {
		return nil, err
	}
	tf, err := cf.Tree()
	if err != nil {
		return nil, &Error{Code: CodeNotFound, Err: err}
	}
	tt, err := ct.Tree()
	if err != nil {
		return nil, &Error{Code: CodeNotFound, Err: err}
	}
	changes, err := object.DiffTree(tf, tt)
	if err != nil {
		return nil, &Error{Code: CodeNotFound, Err: err}
	}
	seen := map[string]bool{}
	var out []string
	for _, c := range changes {
		name := c.From.Name
		if name == "" {
			name = c.To.Name
		}
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out, nil
}
