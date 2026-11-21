package gitsync

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/go-git/go-git/v6/plumbing"
)

// A draft has two tips (ADR 0032). The remote tip is the fetched tracking
// ref. The local tip is where saves go: a ref fetch never touches, always a
// descendant of the remote tip it started from. A save moves only the local
// tip; PushDrafts fast-forwards the host's draft branch to it later.

const (
	localRefs  = "refs/pressroom/local/"  // + draft branch: the local tip
	syncedRefs = "refs/pressroom/synced/" // + draft branch: the remote tip the local chain started from
)

func (r *Repo) localRef(name string) plumbing.ReferenceName {
	return plumbing.ReferenceName(localRefs + r.draftBranch(name))
}

func (r *Repo) syncedRef(name string) plumbing.ReferenceName {
	return plumbing.ReferenceName(syncedRefs + r.draftBranch(name))
}

// draftTips are the tips of one draft.
type draftTips struct {
	local, remote       plumbing.Hash
	hasLocal, hasRemote bool
}

// effective is the tip readers see: the local one when there is one.
func (t draftTips) effective() plumbing.Hash {
	if t.hasLocal {
		return t.local
	}
	return t.remote
}

// tips reads both tips of draft name; ErrNotFound if it has neither.
func (r *Repo) tips(name string) (draftTips, error) {
	var t draftTips
	if ref, err := r.r.Reference(r.localRef(name), true); err == nil {
		t.local, t.hasLocal = ref.Hash(), true
	} else if !errors.Is(err, plumbing.ErrReferenceNotFound) {
		return t, err
	}
	if h, err := r.tracking(r.draftBranch(name)); err == nil {
		t.remote, t.hasRemote = h, true
	} else if !errors.Is(err, ErrNotFound) {
		return t, err
	}
	if !t.hasLocal && !t.hasRemote {
		return t, ErrNotFound
	}
	return t, nil
}

func (r *Repo) setRef(name plumbing.ReferenceName, h plumbing.Hash) error {
	return r.r.Storer.SetReference(plumbing.NewHashReference(name, h))
}

func (r *Repo) removeRef(name plumbing.ReferenceName) error {
	err := r.r.Storer.RemoveReference(name)
	if err != nil && !errors.Is(err, plumbing.ErrReferenceNotFound) {
		return err
	}
	return nil
}

// dropLocal forgets the local tip of draft name: its work is on the host (or
// was thrown away on purpose).
func (r *Repo) dropLocal(name string) error {
	if err := r.removeRef(r.localRef(name)); err != nil {
		return err
	}
	return r.removeRef(r.syncedRef(name))
}

// startLocal records, when a draft gets its first local commit, which remote
// tip that chain is built on (none if the host does not have the draft yet).
func (r *Repo) startLocal(name string, t draftTips) error {
	if t.hasLocal {
		return nil
	}
	if t.hasRemote {
		return r.setRef(r.syncedRef(name), t.remote)
	}
	return r.removeRef(r.syncedRef(name))
}

// localDrafts lists the drafts that have a local tip, by name.
func (r *Repo) localDrafts() (map[string]plumbing.Hash, error) {
	refs, err := r.r.References()
	if err != nil {
		return nil, err
	}
	defer refs.Close()
	prefix := localRefs + r.draftBranch("")
	out := map[string]plumbing.Hash{}
	err = refs.ForEach(func(ref *plumbing.Reference) error {
		if name, ok := strings.CutPrefix(ref.Name().String(), prefix); ok && name != "" &&
			ref.Type() == plumbing.HashReference {
			out[name] = ref.Hash()
		}
		return nil
	})
	return out, err
}

// startedFrom returns the remote tip the draft's local chain was built on, and
// whether the host had the draft then.
func (r *Repo) startedFrom(name string) (plumbing.Hash, bool) {
	if ref, err := r.r.Reference(r.syncedRef(name), true); err == nil {
		return ref.Hash(), true
	}
	return plumbing.ZeroHash, false
}

// blockReason says why a draft with local saves cannot be pushed as it is, or
// "" if it can: the host's draft moved, was started elsewhere too, or is gone.
func (r *Repo) blockReason(name string, t draftTips) string {
	if !t.hasLocal {
		return ""
	}
	synced, started := r.startedFrom(name)
	switch {
	case t.hasRemote && !started:
		return "was started on another device too; its work here is kept"
	case t.hasRemote && t.remote != synced:
		return "changed on another device since it was opened here; its work here is kept"
	case !t.hasRemote && started:
		return "was published or discarded elsewhere; its work here is kept"
	}
	return ""
}

// ResetDraft throws away a draft's local saves, so it is as the host has it (or
// gone, if the host does not have it). ErrNotFound if it has neither.
func (r *Repo) ResetDraft(name string) error {
	if _, err := r.tips(name); err != nil {
		return fmt.Errorf("draft %s: %w", name, err)
	}
	return r.dropLocal(name)
}

// KeepMine settles a blocked draft in favour of the local work: it commits the
// files the local saves touched on top of the host's draft (or, if the host
// no longer has it, of the publish branch), so the next PushDrafts is a
// fast-forward. Nothing on the host is overwritten: its history stays. rev is
// the local tip the caller saw.
func (r *Repo) KeepMine(
	ctx context.Context,
	name, rev, message string,
	author Author,
) (string, error) {
	t, err := r.seenDraft(name, rev)
	if err != nil {
		return "", err
	}
	if !t.hasLocal {
		return "", fmt.Errorf("draft %s has no local saves to keep", name)
	}
	_, mine, err := r.draftMeta(t.local)
	if err != nil {
		return "", err
	}
	parent, base := plumbing.ZeroHash, plumbing.ZeroHash
	touched := map[string]bool{}
	for p := range mine {
		touched[p] = true
	}
	if t.hasRemote {
		parent = t.remote
		var theirs map[string]bool
		if base, theirs, err = r.draftMeta(t.remote); err != nil {
			return "", err
		}
		for p := range theirs {
			touched[p] = true
		}
	} else {
		if parent, err = r.tracking(r.opts.Branch); err != nil {
			return "", err
		}
		base = parent
	}
	blobs, err := r.draftBlobs(t.local, mine)
	if err != nil {
		return "", err
	}
	c, err := r.commitOn(parent, blobs, draftMessage(message, base, touched), author)
	if err != nil {
		return "", err
	}
	if t.hasRemote {
		err = r.setRef(r.syncedRef(name), t.remote)
	} else {
		err = r.removeRef(r.syncedRef(name))
	}
	if err != nil {
		return "", err
	}
	if err := r.setRef(r.localRef(name), c); err != nil {
		return "", err
	}
	return c.String(), nil
}

// BlockedDraft is a draft PushDrafts did not push, and why. The local work is
// kept.
type BlockedDraft struct {
	Name string
	Err  error // a *ConflictError (ConflictStale)
}

// PushResult is what PushDrafts did.
type PushResult struct {
	Pushed  []string       // drafts whose host branch was fast-forwarded (or created)
	Blocked []BlockedDraft // drafts left as they were
}

// errNoPush ends a push loop that found nothing to send.
var errNoPush = errors.New("gitsync: nothing to push")

// PushDrafts sends the drafts that are ahead of their host branch: one fetch,
// then one atomic push that fast-forwards each of them, so every save stays a
// commit on the host. With nothing ahead it uses no network. A draft that
// changed on the host since it was started here, or was published or
// discarded there, is blocked and left as it is.
func (r *Repo) PushDrafts(ctx context.Context) (PushResult, error) {
	var res PushResult
	pending, err := r.localDrafts()
	if err != nil {
		return res, err
	}
	for name, local := range pending { // nothing ahead: the local tip is only a leftover
		if remote, err := r.tracking(r.draftBranch(name)); err == nil && remote == local {
			if err := r.dropLocal(name); err != nil {
				return res, err
			}
			delete(pending, name)
		}
	}
	if len(pending) == 0 {
		return res, nil
	}
	names := make([]string, 0, len(pending))
	for n := range pending {
		names = append(names, n)
	}
	sort.Strings(names)

	var pushed []string
	_, err = r.pushLoopRaw(ctx, func() (plumbing.Hash, []pushRef, error) {
		res = PushResult{}
		pushed = nil
		var refs []pushRef
		for _, name := range names {
			t, err := r.tips(name)
			if err != nil {
				return plumbing.ZeroHash, nil, err
			}
			if reason := r.blockReason(name, t); reason != "" {
				res.Blocked = append(
					res.Blocked,
					BlockedDraft{
						Name: name,
						Err: &ConflictError{
							Kind: ConflictStale,
							Msg:  "draft " + name + " " + reason,
						},
					},
				)
				continue
			}
			old := plumbing.ZeroHash
			if t.hasRemote {
				old = t.remote
			}
			refs = append(refs, pushRef{r.draftBranch(name), old, t.local})
			pushed = append(pushed, name)
		}
		if len(refs) == 0 {
			return plumbing.ZeroHash, nil, errNoPush
		}
		return plumbing.ZeroHash, refs, nil
	})
	if err != nil && !errors.Is(err, errNoPush) {
		return PushResult{Blocked: res.Blocked}, r.unscope(err)
	}
	res.Pushed = pushed
	for _, name := range pushed {
		if err := r.dropLocal(name); err != nil {
			return res, fmt.Errorf("gitsync: forget pushed draft %s: %w", name, err)
		}
	}
	return res, nil
}
