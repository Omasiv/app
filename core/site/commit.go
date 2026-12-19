package site

import (
	"context"
	"errors"

	"github.com/Omasiv/app/core/repo"
	"github.com/go-git/go-git/v5/plumbing"
)

// ErrPublishMoved: the publish branch changed after the caller read it; read it again and plan again.
var ErrPublishMoved = errors.New("site: the publish branch changed since it was read")

// CommitPublished commits changes straight to the publish branch on top of base, the revision the caller
// read, and pushes it. It is for the site's own files, such as the atproto settings. Entries go through
// Publish, which takes a draft. base must still be the publish branch's tip on origin, or ErrPublishMoved.
func (s *Site) CommitPublished(ctx context.Context, base plumbing.Hash, changes []repo.Change, msg string, author repo.Signature) (plumbing.Hash, error) {
	if len(changes) == 0 {
		return plumbing.ZeroHash, errors.New("site: commit with no changes")
	}
	var out plumbing.Hash
	build := func(tips map[string]plumbing.Hash) ([]repo.Update, error) {
		host, ok := tips[s.publishRef()]
		if !ok {
			return nil, ErrNoPublishBranch
		}
		if host != base {
			return nil, ErrPublishMoved
		}
		c, err := s.r.Commit(host, changes, msg, author)
		if err != nil {
			return nil, err
		}
		out = c
		return []repo.Update{{Ref: s.publishRef(), Old: host, New: c}}, nil
	}
	if err := s.r.PushWithRetry(ctx, build); err != nil {
		return plumbing.ZeroHash, err
	}
	return out, nil
}
