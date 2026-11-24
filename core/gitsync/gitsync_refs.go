package gitsync

import (
	"context"

	"github.com/go-git/go-git/v6/plumbing"
)

// Checkout makes a Repo work in a user's own checkout (a local site): its refs live under
// refs/pressroom/<Namespace>/, the publish branch is the user's refs/heads/<Branch>, and
// moving that branch (with the working folder) is Advance's job.
type Checkout struct {
	Namespace string
	Advance   Advancer
}

// Advancer moves the user's publish branch from `from` to `to` and updates the working folder.
// It returns the commit the branch now points at (a signed copy of `to` when the shell signs).
type Advancer interface {
	Advance(ctx context.Context, branch, from, to string) (string, error)
}

const ownRoot = "refs/pressroom/"

// ownPrefix is where this repo's own refs live: refs/pressroom/, or refs/pressroom/<ns>/ in a checkout.
func (r *Repo) ownPrefix() string {
	if c := r.opts.Checkout; c != nil {
		return ownRoot + c.Namespace + "/"
	}
	return ownRoot
}

// ownRef names one of this repo's own refs; suffix is relative to ownPrefix.
func (r *Repo) ownRef(suffix string) plumbing.ReferenceName {
	return plumbing.ReferenceName(r.ownPrefix() + suffix)
}

// own turns a namespace suffix ("main/quiet/") into its full ref prefix.
func (r *Repo) own(suffix string) string { return r.ownPrefix() + suffix }

// trackingRef is where the host's copy of branch is kept: the remote-tracking ref in a clone.
// In a checkout the publish branch is the user's own branch and drafts live in the namespace.
func (r *Repo) trackingRef(branch string) plumbing.ReferenceName {
	if r.opts.Checkout != nil {
		if branch == r.opts.Branch {
			return plumbing.NewBranchReferenceName(branch)
		}
		return r.ownRef("drafts/" + branch)
	}
	return plumbing.NewRemoteReferenceName(remoteName, branch)
}
