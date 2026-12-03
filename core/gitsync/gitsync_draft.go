package gitsync

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/object"
)

const (
	trailerBase  = "Draft-Base: "
	trailerTouch = "Draft-Touched: "
)

func (r *Repo) draftBranch(name string) string { return r.opts.DraftPrefix + "/drafts/" + name }

// DraftRev is the tip of draft name as readers see it: the local tip when the
// draft has unsynced saves, else the last fetched one. ErrNotFound if neither.
func (r *Repo) DraftRev(name string) (string, error) {
	t, err := r.tips(name)
	if err != nil {
		return "", err
	}
	return t.effective().String(), nil
}

// DraftHasMessage reports whether marker appears in the first-parent history of
// a draft. It lets local operation receipts recognize a draft after ordinary
// edits have replaced its tip commit message.
func (r *Repo) DraftHasMessage(name, marker string) (bool, error) {
	if marker == "" {
		return false, fmt.Errorf("gitsync: empty draft message marker")
	}
	tips, err := r.tips(name)
	if err != nil {
		return false, err
	}
	hash := tips.effective()
	for steps := 0; !hash.IsZero() && steps < 100000; steps++ {
		commit, err := r.r.CommitObject(hash)
		if err != nil {
			return false, err
		}
		if strings.Contains(commit.Message, marker) {
			return true, nil
		}
		if len(commit.ParentHashes) == 0 {
			return false, nil
		}
		hash = commit.ParentHashes[0]
	}
	if !hash.IsZero() {
		return false, fmt.Errorf("gitsync: draft history exceeds recovery scan limit")
	}
	return false, nil
}

// SaveDraft commits ch to draft name on this device only: no fetch, no push
// (ADR 0032). PushDrafts sends it later. With an empty ch.Base it starts a new
// draft from the publish branch as last fetched and fails with ErrConflict if
// the draft exists (here, or on the host as last fetched).
func (r *Repo) SaveDraft(ctx context.Context, name string, ch Change) (string, error) {
	ch = r.scope(ch)
	blobs, err := r.writeBlobs(ch.Files)
	if err != nil {
		return "", err
	}
	checked := keys(blobs)
	for _, p := range ch.Touch {
		if _, ok := blobs[p]; !ok {
			checked = append(checked, p)
		}
	}
	t, err := r.tips(name)
	exists := err == nil
	if err != nil && !errors.Is(err, ErrNotFound) {
		return "", err
	}
	tip := t.effective()
	var parent, base plumbing.Hash
	touched := map[string]bool{}
	switch {
	case ch.Base == "" && exists:
		return "", &ConflictError{Kind: ConflictExists, Msg: "draft " + name + " already exists"}
	case ch.Base == "":
		if parent, err = r.effectiveMain(); err != nil {
			return "", err
		}
		base = parent
		if ch.From != "" {
			if err := r.checkUnchanged(plumbing.NewHash(ch.From), parent, checked); err != nil {
				return "", err
			}
		}
	case !exists:
		return "", &ConflictError{
			Kind: ConflictStale,
			Msg:  "draft " + name + " was published or discarded",
		}
	default:
		if err := r.checkUnchanged(plumbing.NewHash(ch.Base), tip, checked); err != nil {
			return "", err
		}
		parent = tip
		if base, touched, err = r.draftMeta(tip); err != nil {
			return "", err
		}
	}
	for _, p := range checked {
		touched[p] = true
	}
	if r.opts.SquashSaves && t.hasLocal && ch.Base != "" {
		// Replace the unsynced chain: the new commit sits on the host's tip (or
		// on the publish branch it started from) and carries every file the chain
		// touched, with this save's files over them.
		prev, err := r.draftBlobs(tip, touched)
		if err != nil {
			return "", err
		}
		for p, h := range blobs {
			prev[p] = h
		}
		blobs = prev
		if t.hasRemote {
			parent = t.remote
		} else {
			parent = base
		}
	}
	c, err := r.commitOn(parent, blobs, draftMessage(ch.Message, base, touched), ch.Author)
	if err != nil {
		return "", err
	}
	if err := r.startLocal(name, t); err != nil {
		return "", err
	}
	if err := r.setRef(r.localRef(name), c); err != nil {
		return "", err
	}
	return c.String(), nil
}

// staleDraft is the conflict for a draft that moved since the caller saw rev.
func staleDraft(name string) error {
	return &ConflictError{
		Kind: ConflictStale,
		Msg:  "draft " + name + " changed since it was opened",
	}
}

// seenDraft returns the tips of draft name, whose effective tip must be rev.
func (r *Repo) seenDraft(name, rev string) (draftTips, error) {
	t, err := r.tips(name)
	if err != nil {
		return t, fmt.Errorf("draft %s: %w", name, err)
	}
	if t.effective().String() != rev {
		return t, staleDraft(name)
	}
	return t, nil
}

// draftBlobs returns the draft's touched paths as they are at its tip.
func (r *Repo) draftBlobs(
	draft plumbing.Hash,
	touched map[string]bool,
) (map[string]plumbing.Hash, error) {
	blobs := map[string]plumbing.Hash{}
	for _, p := range keys(touched) {
		h, err := r.entry(draft, p)
		if err != nil {
			return nil, err
		}
		blobs[p] = h
	}
	return blobs, nil
}

// Publish squashes draft name onto the latest publish branch as one commit and
// deletes the draft branch in the same atomic push. rev is the draft tip the
// caller saw: if the draft moved since, it is ErrConflict (ConflictStale). It
// is also ErrConflict (ConflictPath) if the publish branch changed any path
// the draft touched.
func (r *Repo) Publish(
	ctx context.Context,
	name, rev, message string,
	author Author,
) (string, error) {
	return r.PublishWith(ctx, name, rev, message, author, nil)
}

// PublishWith is Publish with some of the draft's touched files replaced in
// the squash commit (e.g. a link the app writes at publish time). The draft
// branch is not written, so a failure leaves it exactly as the caller saw it.
// Paths the draft does not touch are refused.
func (r *Repo) PublishWith(
	ctx context.Context,
	name, rev, message string,
	author Author,
	override map[string][]byte,
) (string, error) {
	rev2, _, err := r.PublishWithExtra(ctx, name, rev, message, author, override, nil, "")
	return rev2, err
}

// HeldNone, as PublishWithExtra's heldUpto, sends none of the held commits.
const HeldNone = "none"

// PublishInfo says what else a publish sent.
type PublishInfo struct {
	// PushedHeld is how many held publish-branch commits (Options.HoldMain)
	// went out in the same push.
	PushedHeld int
}

// PublishWithExtra is PublishWith that also writes files the draft does not touch (a build marker, say):
// they are added to the squash commit as they are, with no conflict check, and a nil value deletes the path.
//
// With Options.HoldMain the push also carries the held publish-branch
// commits (ADR 0062): all of them when heldUpto is "", else those up to and
// including heldUpto. They are replayed onto the host's tip first if it
// moved; a clash refuses the whole publish (ErrConflict, the clashing held
// commits Blocked). Held commits after heldUpto stay held, rebuilt on top of
// the published tip.
func (r *Repo) PublishWithExtra(
	ctx context.Context,
	name, rev, message string,
	author Author,
	override, add map[string][]byte,
	heldUpto string,
) (string, PublishInfo, error) {
	var info PublishInfo
	branch := r.draftBranch(name)
	extra, err := r.writeBlobs(r.scope(Change{Files: override}).Files)
	if err != nil {
		return "", info, err
	}
	added, err := r.writeBlobs(r.scope(Change{Files: add}).Files)
	if err != nil {
		return "", info, err
	}
	var b rebuilt
	var prefix, rest []*object.Commit
	rev2, err := r.pushLoop(ctx, func() (plumbing.Hash, []pushRef, error) {
		var synced plumbing.Hash
		var err error
		if prefix, rest, synced, err = r.heldSplit(heldUpto); err != nil { // after the fetch's rebase
			return plumbing.ZeroHash, nil, err
		}
		dt, err := r.seenDraft(name, rev)
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
		draft := dt.effective()
		host, err := r.tracking(r.opts.Branch)
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
		tip := host
		b = rebuilt{mapping: map[plumbing.Hash]plumbing.Hash{}}
		if len(prefix) > 0 {
			if b, err = r.rebuild(prefix, synced, host, plumbing.ZeroHash, nil); err != nil {
				return plumbing.ZeroHash, nil, err
			}
			if len(b.conflict) > 0 {
				if err := r.markBlocked(b.conflict); err != nil {
					return plumbing.ZeroHash, nil, err
				}
				return plumbing.ZeroHash, nil, r.clashError(b)
			}
			tip = b.tip
		}
		base, touched, err := r.draftMeta(draft)
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
		// base stays the commit the draft was started from, even when it was a
		// held commit since rebuilt or discarded: the object is still here, and
		// its version of the draft's paths is what the user edited.
		if err := r.ensureCommit(ctx, base); err != nil {
			return plumbing.ZeroHash, nil, err
		}
		if err := r.checkUnchanged(base, tip, keys(touched)); err != nil {
			return plumbing.ZeroHash, nil, err
		}
		blobs, err := r.draftBlobs(draft, touched)
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
		for p, h := range extra {
			if !touched[p] {
				lp, _ := r.local(p)
				return plumbing.ZeroHash, nil, fmt.Errorf(
					"gitsync: publish: %s is not part of draft %s",
					lp,
					name,
				)
			}
			blobs[p] = h
		}
		for p, h := range added {
			blobs[p] = h
		}
		c, err := r.commitOn(tip, blobs, message, author)
		refs := []pushRef{{r.opts.Branch, host, c}}
		if dt.hasRemote { // a draft never pushed has no host branch to delete
			refs = append(refs, pushRef{branch, dt.remote, plumbing.ZeroHash})
		}
		return c, refs, err
	})
	if err != nil {
		return "", info, err
	}
	info.PushedHeld = len(prefix)
	if len(prefix) > 0 || len(rest) > 0 {
		if err := r.afterHeldPublish(prefix, rest, b.mapping, plumbing.NewHash(rev2)); err != nil {
			return rev2, info, err
		}
	}
	return rev2, info, r.dropLocal(name)
}

// heldSplit splits the held chain at heldUpto ("" = all of it is the
// prefix; HeldNone or a change no longer held = none of it), and returns the
// host tip it is built on.
func (r *Repo) heldSplit(
	heldUpto string,
) (prefix, rest []*object.Commit, synced plumbing.Hash, err error) {
	chain, err := r.heldChain()
	if err != nil {
		return nil, nil, plumbing.ZeroHash, err
	}
	if _, synced, _, err = r.mainTips(); err != nil {
		return nil, nil, plumbing.ZeroHash, err
	}
	if heldUpto == "" {
		return chain, nil, synced, nil
	}
	prefix, rest = nil, chain
	if plumbing.IsHash(heldUpto) {
		upto := r.resolveHeld(plumbing.NewHash(heldUpto))
		for i, c := range chain {
			if c.Hash == upto {
				prefix, rest = chain[:i+1], chain[i+1:]
			}
		}
	}
	return prefix, rest, synced, nil
}

// afterHeldPublish updates the held state once prefix went out in a publish
// whose new host tip is published: rest is rebuilt on top of it, or, if it
// clashes with what was published, kept as it is (built on the last prefix
// commit) for the next push to report.
func (r *Repo) afterHeldPublish(
	prefix, rest []*object.Commit,
	mapping map[plumbing.Hash]plumbing.Hash,
	published plumbing.Hash,
) error {
	if err := r.remember(mapping); err != nil {
		return err
	}
	if len(rest) == 0 {
		return r.forgetHeld()
	}
	for _, c := range prefix {
		if err := r.removeRef(r.ownRef(mainQuietRefs + c.Hash.String())); err != nil {
			return err
		}
	}
	_, last, _, err := r.mainTips()
	if err != nil {
		return err
	}
	if len(prefix) > 0 {
		last = prefix[len(prefix)-1].Hash
	}
	b, err := r.rebuild(rest, last, published, plumbing.ZeroHash, nil)
	if err != nil {
		return err
	}
	if len(b.conflict) > 0 {
		return r.setRef(r.ownRef(mainSyncedSuffix), last)
	}
	if err := r.remember(b.mapping); err != nil {
		return err
	}
	if err := r.setRef(r.ownRef(mainSyncedSuffix), published); err != nil {
		return err
	}
	return r.setRef(r.ownRef(mainLocalSuffix), b.tip)
}

// DiscardDraft deletes draft name, leased on rev, the tip the caller saw: its
// local work, and its branch on the host if it has one (that is a network
// call; a draft that was never pushed needs none). A missing draft is
// ErrNotFound; one that moved is ErrConflict (ConflictStale).
func (r *Repo) DiscardDraft(ctx context.Context, name, rev string) error {
	t, err := r.seenDraft(name, rev)
	if err != nil {
		return err
	}
	if !t.hasRemote {
		return r.dropLocal(name)
	}
	branch := r.draftBranch(name)
	_, err = r.pushLoop(ctx, func() (plumbing.Hash, []pushRef, error) {
		t, err := r.seenDraft(name, rev)
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
		if !t.hasRemote { // gone from the host while we fetched: nothing left to delete there
			return plumbing.ZeroHash, nil, errNoPush
		}
		return plumbing.ZeroHash, []pushRef{{branch, t.remote, plumbing.ZeroHash}}, nil
	})
	if err != nil && !errors.Is(err, errNoPush) {
		return err
	}
	return r.dropLocal(name)
}

// RestartDraft resolves a publish conflict by keeping the draft's version: it
// replaces draft name (leased on rev) with one commit on the current publish
// branch holding the draft's touched files exactly as they are at rev, with a
// fresh base. Nothing is merged. seenMain is the publish-branch revision whose
// version the user chose to replace: if the draft's files changed on the
// publish branch since, it is ErrConflict (ConflictPath), so another device's
// publish is never overwritten unseen. The push rewrites the draft branch, so
// a host that protects draft branches against force pushes refuses it.
func (r *Repo) RestartDraft(
	ctx context.Context,
	name, rev, seenMain, message string,
	author Author,
) (string, error) {
	branch := r.draftBranch(name)
	out, err := r.pushLoop(ctx, func() (plumbing.Hash, []pushRef, error) {
		dt, err := r.seenDraft(name, rev)
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
		draft := dt.effective()
		tip, err := r.effectiveMain()
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
		_, touched, err := r.draftMeta(draft)
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
		seen := plumbing.NewHash(seenMain)
		if err := r.ensureCommit(ctx, seen); err != nil {
			return plumbing.ZeroHash, nil, err
		}
		if err := r.checkUnchanged(seen, tip, keys(touched)); err != nil {
			return plumbing.ZeroHash, nil, err
		}
		blobs, err := r.draftBlobs(draft, touched)
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
		c, err := r.commitOn(tip, blobs, draftMessage(message, tip, touched), author)
		old := plumbing.ZeroHash
		if dt.hasRemote {
			old = dt.remote
		}
		return c, []pushRef{{branch, old, c}}, err
	})
	if err != nil {
		return "", err
	}
	return out, r.dropLocal(name)
}

func draftMessage(msg string, base plumbing.Hash, touched map[string]bool) string {
	var b strings.Builder
	b.WriteString(strings.TrimRight(msg, "\n"))
	b.WriteString("\n\n")
	b.WriteString(trailerBase)
	b.WriteString(base.String())
	b.WriteString("\n")
	for _, p := range keys(touched) {
		b.WriteString(trailerTouch)
		b.WriteString(p)
		b.WriteString("\n")
	}
	return b.String()
}

// draftMeta reads the base revision and touched paths from a draft tip's trailers.
func (r *Repo) draftMeta(tip plumbing.Hash) (plumbing.Hash, map[string]bool, error) {
	c, err := r.r.CommitObject(tip)
	if err != nil {
		return plumbing.ZeroHash, nil, err
	}
	var base plumbing.Hash
	touched := map[string]bool{}
	for line := range strings.SplitSeq(c.Message, "\n") {
		if v, ok := strings.CutPrefix(line, trailerBase); ok {
			base = plumbing.NewHash(v)
		} else if v, ok := strings.CutPrefix(line, trailerTouch); ok {
			touched[v] = true
		}
	}
	if base.IsZero() {
		return plumbing.ZeroHash, nil, fmt.Errorf(
			"gitsync: draft commit %s has no %q trailer",
			tip,
			strings.TrimSpace(trailerBase),
		)
	}
	return base, touched, nil
}

// DraftInfo describes one draft.
type DraftInfo struct {
	Name    string    // e.g. "posts/hello"
	Message string    // latest commit message (useful for app-local recovery markers)
	Rev     string    // the tip readers see: the local one when the draft has unsynced saves
	Base    string    // the publish-branch revision it started from
	Touched []string  // paths the draft changed, sorted
	When    time.Time // the tip's commit time
	// Remote is the draft's tip on the host as last fetched; "" if the host
	// does not have it. Pending: the draft has saves PushDrafts has not sent.
	Remote  string
	Pending bool
	// Blocked says why PushDrafts will not send the draft's saves: the host's
	// draft moved on another device, or was published or discarded there. "" if
	// it can be sent (or has nothing to send). The local work is kept.
	Blocked string
}

// ListDrafts lists the drafts, sorted by name: those fetched from the host,
// and those with local saves (which show their local tip). It uses no
// network. A draft whose tip has no draft metadata is skipped.
func (r *Repo) ListDrafts() ([]DraftInfo, error) {
	refs, err := r.r.References()
	if err != nil {
		return nil, err
	}
	defer refs.Close()
	prefix := r.trackingRef(r.draftBranch("")).String()
	remotes := map[string]plumbing.Hash{}
	err = refs.ForEach(func(ref *plumbing.Reference) error {
		if name, ok := strings.CutPrefix(ref.Name().String(), prefix); ok && name != "" &&
			ref.Type() == plumbing.HashReference {
			remotes[name] = ref.Hash()
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	locals, err := r.localDrafts()
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	for n := range remotes {
		names[n] = true
	}
	for n := range locals {
		names[n] = true
	}
	out := []DraftInfo{}
	for name := range names {
		remote, hasRemote := remotes[name]
		tip, hasLocal := locals[name]
		if !hasLocal {
			tip = remote
		}
		base, touched, err := r.draftMeta(tip)
		if err != nil {
			continue // not one of ours
		}
		c, err := r.r.CommitObject(tip)
		if err != nil {
			return nil, err
		}
		var paths []string
		for _, p := range keys(touched) {
			if lp, ok := r.local(p); ok {
				paths = append(paths, lp)
			}
		}
		info := DraftInfo{
			Name:    name,
			Message: c.Message,
			Rev:     tip.String(),
			Base:    base.String(),
			Touched: paths,
			When:    c.Committer.When,
			Pending: hasLocal && (!hasRemote || remote != tip),
		}
		if hasRemote {
			info.Remote = remote.String()
		}
		info.Blocked = r.blockReason(
			name,
			draftTips{local: tip, remote: remote, hasLocal: hasLocal, hasRemote: hasRemote},
		)
		out = append(out, info)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// DraftBehind reports whether the publish branch, as last fetched, changed
// any path the draft touches since the draft began: publishing it would be a
// ConflictPath. It never uses the network; a draft whose base commit this
// clone does not hold is reported as not behind (Publish checks for real).
func (r *Repo) DraftBehind(d DraftInfo) (bool, error) {
	return r.draftBehind(d, r.effectiveMain)
}

// DraftsBehind is DraftBehind for many drafts: the publish branch is resolved once, when the first
// draft that needs it is checked. The result is in the order of ds.
func (r *Repo) DraftsBehind(ds []DraftInfo) ([]bool, error) {
	var tip plumbing.Hash
	var tipErr error
	resolved := false
	main := func() (plumbing.Hash, error) {
		if !resolved {
			tip, tipErr = r.effectiveMain()
			resolved = true
		}
		return tip, tipErr
	}
	out := make([]bool, len(ds))
	for i, d := range ds {
		behind, err := r.draftBehind(d, main)
		if err != nil {
			return nil, err
		}
		out[i] = behind
	}
	return out, nil
}

func (r *Repo) draftBehind(d DraftInfo, main func() (plumbing.Hash, error)) (bool, error) {
	base := plumbing.NewHash(d.Base)
	if _, err := r.r.CommitObject(base); err != nil {
		return false, nil
	}
	tip, err := main()
	if err != nil {
		return false, err
	}
	err = r.checkUnchanged(base, tip, d.Touched)
	var ce *ConflictError
	if errors.As(err, &ce) {
		return true, nil
	}
	return false, err
}
