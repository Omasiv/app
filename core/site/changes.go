package site

import (
	"fmt"
	"io/fs"

	"github.com/go-git/go-git/v5/plumbing"
)

// The kinds of a FileChange.
const (
	Added   = "added"
	Changed = "changed"
	Deleted = "deleted"
)

// FileChange is one file a draft changes, against the publish branch as this device last fetched it (ADR 0225).
type FileChange struct {
	Path string
	Kind string
	// Size is 0 when the file is deleted, and when its contents are not on this device.
	Size int64
	// Clashes: the publish branch changed the file since the draft began, so a publish asks which version to keep.
	Clashes bool
}

// Changes lists what publishing v would change on the publish branch, in path order. It needs no network.
func (s *Site) Changes(v View) ([]FileChange, error) {
	host, _, err := s.Published()
	if err != nil {
		return nil, err
	}
	out := []FileChange{}
	for _, p := range v.Touched {
		clashes, err := s.changedUpstream(v.Base, host, p)
		if err != nil {
			return nil, err
		}
		mine, has, err := s.r.PathHash(v.Tip.String(), p)
		if err != nil {
			return nil, err
		}
		theirs, had, err := s.r.PathHash(host.String(), p)
		if err != nil {
			return nil, err
		}
		kind := kindOf(has, had, mine, theirs)
		if kind == "" && !clashes {
			continue // the draft put the file back as it is published
		}
		if kind == "" {
			kind = Changed // the same change on both sides, which a publish still asks about
		}
		c := FileChange{Path: p, Kind: kind, Clashes: clashes}
		if has {
			info, err := fs.Stat(v.FS, p)
			if err != nil {
				return nil, fmt.Errorf("site: draft %s: %w", v.Name, err)
			}
			c.Size = info.Size()
		}
		out = append(out, c)
	}
	return out, nil
}

// kindOf is how a file differs between the draft and the publish branch; "" when it does not.
func kindOf(has, had bool, mine, theirs plumbing.Hash) string {
	switch {
	case has && !had:
		return Added
	case !has && had:
		return Deleted
	case has && had && mine != theirs:
		return Changed
	}
	return ""
}
