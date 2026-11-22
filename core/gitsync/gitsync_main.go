package gitsync

import (
	"errors"
	"sort"
	"time"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/object"
)

// Held commits on the publish branch (ADR 0062). With Options.HoldMain a
// CommitToMain commits locally, like a draft save (ADR 0032): the local tip
// lives at mainLocalRef, and mainSyncedRef is the host tip it was built on.
// Nothing reaches the host until PushMain or a Publish, so a site with CI
// builds once per push the user asks for. The refs live outside
// refs/pressroom/local/, so PushDrafts never sees them.
const (
	mainRefs      = "refs/pressroom/main/"
	mainLocalRef  = plumbing.ReferenceName(mainRefs + "local")
	mainSyncedRef = plumbing.ReferenceName(mainRefs + "synced")
	mainQuietRefs = mainRefs + "quiet/" // + hash: the held commit is quiet
)

// HeldCommit is one commit on the publish branch that is not on the host yet.
type HeldCommit struct {
	Rev     string
	Message string
	Paths   []string // Root-relative, sorted
	Author  Author
	At      time.Time
	// Quiet commits (links written back after a cross-post) go out with the
	// next push but are not something the user has to act on.
	Quiet bool
	// Blocked lists the paths that also changed on the host since this
	// commit was made; set after a push or publish found them.
	Blocked []string
}

// holding reports whether publish-branch commits are held on this repo.
func (r *Repo) holding() bool { return r.opts.HoldMain && r.opts.URL != "" }

// mainTips returns the held local tip (ok false when nothing is held) and the
// host tip it was built on.
func (r *Repo) mainTips() (local, synced plumbing.Hash, ok bool, err error) {
	ref, err := r.r.Reference(mainLocalRef, true)
	if errors.Is(err, plumbing.ErrReferenceNotFound) {
		return plumbing.ZeroHash, plumbing.ZeroHash, false, nil
	}
	if err != nil {
		return plumbing.ZeroHash, plumbing.ZeroHash, false, err
	}
	s, err := r.r.Reference(mainSyncedRef, true)
	if err != nil {
		return plumbing.ZeroHash, plumbing.ZeroHash, false, err
	}
	return ref.Hash(), s.Hash(), true, nil
}

// effectiveMain is the tip readers and new commits build on: the held tip
// when there is one, else the fetched host tip.
func (r *Repo) effectiveMain() (plumbing.Hash, error) {
	local, _, ok, err := r.mainTips()
	if err != nil {
		return plumbing.ZeroHash, err
	}
	if ok {
		return local, nil
	}
	return r.tracking(r.opts.Branch)
}

// RemoteMainRev is the last fetched revision of the publish branch on the
// host, ignoring held commits.
func (r *Repo) RemoteMainRev() (string, error) {
	h, err := r.tracking(r.opts.Branch)
	return h.String(), err
}

// holdOnMain commits ch on the effective tip without touching the network.
func (r *Repo) holdOnMain(ch Change, blobs map[string]plumbing.Hash) (string, error) {
	local, _, held, err := r.mainTips()
	if err != nil {
		return "", err
	}
	tip := local
	if !held {
		if tip, err = r.tracking(r.opts.Branch); err != nil {
			return "", err
		}
	}
	if err := r.checkUnchanged(plumbing.NewHash(ch.Base), tip, keys(blobs)); err != nil {
		return "", r.unscope(err)
	}
	c, err := r.commitOn(tip, blobs, ch.Message, ch.Author)
	if err != nil {
		return "", err
	}
	if !held {
		if err := r.setRef(mainSyncedRef, tip); err != nil {
			return "", err
		}
	}
	if ch.Quiet {
		if err := r.setRef(plumbing.ReferenceName(mainQuietRefs+c.String()), c); err != nil {
			return "", err
		}
	}
	return c.String(), r.setRef(mainLocalRef, c)
}

// heldChain lists the held commits from oldest to newest.
func (r *Repo) heldChain() ([]*object.Commit, error) {
	local, synced, ok, err := r.mainTips()
	if err != nil || !ok {
		return nil, err
	}
	var chain []*object.Commit
	for h := local; h != synced; {
		c, err := r.r.CommitObject(h)
		if err != nil {
			return nil, err
		}
		chain = append(chain, c)
		if len(c.ParentHashes) != 1 {
			return nil, errors.New("gitsync: held commit without a single parent")
		}
		h = c.ParentHashes[0]
	}
	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
		chain[i], chain[j] = chain[j], chain[i]
	}
	return chain, nil
}

// changedPaths lists the repository paths commit c changes against its parent.
func (r *Repo) changedPaths(c *object.Commit) ([]string, error) {
	parent, err := r.r.CommitObject(c.ParentHashes[0])
	if err != nil {
		return nil, err
	}
	a, err := parent.Tree()
	if err != nil {
		return nil, err
	}
	b, err := c.Tree()
	if err != nil {
		return nil, err
	}
	changes, err := object.DiffTree(a, b)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, ch := range changes {
		for _, p := range []string{ch.From.Name, ch.To.Name} {
			if p != "" {
				seen[p] = true
			}
		}
	}
	out := make([]string, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	sort.Strings(out)
	return out, nil
}

func (r *Repo) isQuiet(h plumbing.Hash) bool {
	_, err := r.r.Reference(plumbing.ReferenceName(mainQuietRefs+h.String()), true)
	return err == nil
}

// HeldMain lists the held commits on the publish branch, oldest first.
func (r *Repo) HeldMain() ([]HeldCommit, error) {
	chain, err := r.heldChain()
	if err != nil {
		return nil, err
	}
	out := make([]HeldCommit, 0, len(chain))
	for _, c := range chain {
		paths, err := r.changedPaths(c)
		if err != nil {
			return nil, err
		}
		local := make([]string, 0, len(paths))
		for _, p := range paths {
			if lp, ok := r.local(p); ok {
				local = append(local, lp)
			}
		}
		out = append(out, HeldCommit{
			Rev:     c.Hash.String(),
			Message: c.Message,
			Paths:   local,
			Author:  Author{Name: c.Author.Name, Email: c.Author.Email, When: c.Author.When},
			At:      c.Author.When,
			Quiet:   r.isQuiet(c.Hash),
			Blocked: r.blockedPaths(c.Hash),
		})
	}
	return out, nil
}

// blockedPaths is filled in by PushMain; nothing is blocked yet.
func (r *Repo) blockedPaths(plumbing.Hash) []string { return nil }
