package site

import "github.com/go-git/go-git/v5/plumbing"

// ChangedPaths returns the paths whose content or existence differs between publish revisions from and to, sorted. It
// reads tree entries only, so it needs no network and loads no blob.
func (s *Site) ChangedPaths(from, to plumbing.Hash) ([]string, error) {
	return s.r.ChangedPaths(from.String(), to.String())
}
