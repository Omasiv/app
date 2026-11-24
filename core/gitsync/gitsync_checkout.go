package gitsync

import (
	"context"
	"errors"
	"fmt"

	git "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
)

// ErrBranchMoved: the user's branch moved since the repo read it (they committed meanwhile).
// A write that gets it rebuilds on the new tip and tries again.
var ErrBranchMoved = errors.New("gitsync: the branch moved since it was read")

// OpenCheckout opens the repository a user works in (a local site) without touching its working
// folder: objects are read and written through the object DB, the repo's own refs live under
// Options.Checkout.Namespace, and the publish branch moves only through Checkout.Advance.
// dir may be the repository's root or any folder inside it.
func OpenCheckout(dir string, opts Options) (*Repo, error) {
	c := opts.Checkout
	switch {
	case c == nil || c.Advance == nil || c.Namespace == "":
		return nil, errors.New(
			"gitsync: OpenCheckout needs Options.Checkout with a Namespace and an Advancer",
		)
	case opts.URL != "":
		return nil, errors.New(
			"gitsync: a checkout has no remote of its own; Options.URL must be empty",
		)
	case opts.HoldMain:
		return nil, errors.New(
			"gitsync: a checkout writes its branch at once; Options.HoldMain must be off",
		)
	}
	if err := opts.validate(); err != nil {
		return nil, err
	}
	// go-git v6.0.0-beta.1 has no commondir support, so a linked worktree (.git is a file) is
	// refused before this, when the folder is probed.
	g, err := git.PlainOpenWithOptions(dir, &git.PlainOpenOptions{DetectDotGit: true})
	if errors.Is(err, git.ErrRepositoryNotExists) {
		return nil, fmt.Errorf("gitsync: open %s: %w", dir, ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("gitsync: open %s: %w", dir, err)
	}
	return newRepo(g, opts), nil
}

// pushCheckout is a checkout's push: the publish branch moves through the Advancer (which
// updates the working folder), every other ref is a compare-and-swap in the namespace.
func (r *Repo) pushCheckout(ctx context.Context, refs []pushRef) error {
	// The app's own refs that are written go first: if they fail, nothing has moved. Draft
	// deletions go after the branch moves, so a failure never loses a draft that isn't
	// published; once it is, a leftover draft ref is only tidied (tried twice).
	var main, writes, deletes []pushRef
	for _, p := range refs {
		switch {
		case p.branch == r.opts.Branch:
			main = append(main, p)
		case p.new.IsZero():
			deletes = append(deletes, p)
		default:
			writes = append(writes, p)
		}
	}
	if err := r.pushLocal(writes); err != nil {
		return err
	}
	for _, p := range main {
		rev, err := r.opts.Checkout.Advance.Advance(
			ctx, p.branch, p.old.String(), p.new.String(),
		)
		if err != nil {
			return err
		}
		// The shell may have re-made the commit (signed): that one is on the branch.
		r.advanced[p.new] = plumbing.NewHash(rev)
	}
	if err := r.pushLocal(deletes); err != nil && len(main) == 0 {
		return err
	} else if err != nil {
		_ = r.pushLocal(deletes)
	}
	return nil
}

// DropNamespace deletes every ref this checkout keeps in the user's repository. The user's
// branches and objects stay as they are.
func (r *Repo) DropNamespace() error {
	if r.opts.Checkout == nil {
		return errors.New("gitsync: DropNamespace is for checkouts")
	}
	return r.clearNS("")
}
