package gitsync

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/go-git/go-git/v6/plumbing"
)

const (
	trailerBase  = "Draft-Base: "
	trailerTouch = "Draft-Touched: "
)

func (r *Repo) draftBranch(name string) string { return r.opts.DraftPrefix + "/drafts/" + name }

// DraftRev is the last fetched revision of draft name, or ErrNotFound.
func (r *Repo) DraftRev(name string) (string, error) {
	h, err := r.tracking(r.draftBranch(name))
	if err != nil {
		return "", err
	}
	return h.String(), nil
}

// SaveDraft commits ch to draft name. With an empty ch.Base it starts a new
// draft from the publish branch and fails with ErrConflict if the draft exists.
func (r *Repo) SaveDraft(ctx context.Context, name string, ch Change) (string, error) {
	branch := r.draftBranch(name)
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
	return r.pushLoop(ctx, func() (plumbing.Hash, []pushRef, error) {
		tip, err := r.tracking(branch)
		exists := err == nil
		if err != nil && !errors.Is(err, ErrNotFound) {
			return plumbing.ZeroHash, nil, err
		}
		var parent, base plumbing.Hash
		touched := map[string]bool{}
		switch {
		case ch.Base == "" && exists:
			return plumbing.ZeroHash, nil, &ConflictError{Kind: ConflictExists, Msg: "draft " + name + " already exists"}
		case ch.Base == "":
			if parent, err = r.tracking(r.opts.Branch); err != nil {
				return plumbing.ZeroHash, nil, err
			}
			base = parent
			if ch.From != "" {
				if err := r.checkUnchanged(plumbing.NewHash(ch.From), parent, checked); err != nil {
					return plumbing.ZeroHash, nil, err
				}
			}
		case !exists:
			return plumbing.ZeroHash, nil, &ConflictError{Kind: ConflictStale, Msg: "draft " + name + " was published or discarded"}
		default:
			if err := r.checkUnchanged(plumbing.NewHash(ch.Base), tip, checked); err != nil {
				return plumbing.ZeroHash, nil, err
			}
			parent = tip
			if base, touched, err = r.draftMeta(tip); err != nil {
				return plumbing.ZeroHash, nil, err
			}
		}
		for _, p := range checked {
			touched[p] = true
		}
		c, err := r.commitOn(parent, blobs, draftMessage(ch.Message, base, touched), ch.Author)
		old := plumbing.ZeroHash
		if exists {
			old = tip
		}
		return c, []pushRef{{branch, old, c}}, err
	})
}

// staleDraft is the conflict for a draft that moved since the caller saw rev.
func staleDraft(name string) error {
	return &ConflictError{Kind: ConflictStale, Msg: "draft " + name + " changed since it was opened"}
}

// seenDraft returns the fetched tip of draft name, which must be rev.
func (r *Repo) seenDraft(name, rev string) (plumbing.Hash, error) {
	tip, err := r.tracking(r.draftBranch(name))
	if err != nil {
		return plumbing.ZeroHash, fmt.Errorf("draft %s: %w", name, err)
	}
	if tip.String() != rev {
		return plumbing.ZeroHash, staleDraft(name)
	}
	return tip, nil
}

// draftBlobs returns the draft's touched paths as they are at its tip.
func (r *Repo) draftBlobs(draft plumbing.Hash, touched map[string]bool) (map[string]plumbing.Hash, error) {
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
func (r *Repo) Publish(ctx context.Context, name, rev, message string, author Author) (string, error) {
	return r.PublishWith(ctx, name, rev, message, author, nil)
}

// PublishWith is Publish with some of the draft's touched files replaced in
// the squash commit (e.g. a link the app writes at publish time). The draft
// branch is not written, so a failure leaves it exactly as the caller saw it.
// Paths the draft does not touch are refused.
func (r *Repo) PublishWith(ctx context.Context, name, rev, message string, author Author, override map[string][]byte) (string, error) {
	branch := r.draftBranch(name)
	extra, err := r.writeBlobs(r.scope(Change{Files: override}).Files)
	if err != nil {
		return "", err
	}
	return r.pushLoop(ctx, func() (plumbing.Hash, []pushRef, error) {
		draft, err := r.seenDraft(name, rev)
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
		tip, err := r.tracking(r.opts.Branch)
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
		base, touched, err := r.draftMeta(draft)
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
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
				return plumbing.ZeroHash, nil, fmt.Errorf("gitsync: publish: %s is not part of draft %s", lp, name)
			}
			blobs[p] = h
		}
		c, err := r.commitOn(tip, blobs, message, author)
		return c, []pushRef{{r.opts.Branch, tip, c}, {branch, draft, plumbing.ZeroHash}}, err
	})
}

// DiscardDraft deletes draft name, leased on rev, the tip the caller saw. A
// missing draft is ErrNotFound; one that moved is ErrConflict (ConflictStale).
func (r *Repo) DiscardDraft(ctx context.Context, name, rev string) error {
	branch := r.draftBranch(name)
	_, err := r.pushLoop(ctx, func() (plumbing.Hash, []pushRef, error) {
		draft, err := r.seenDraft(name, rev)
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
		return plumbing.ZeroHash, []pushRef{{branch, draft, plumbing.ZeroHash}}, nil
	})
	return err
}

// RestartDraft resolves a publish conflict by keeping the draft's version: it
// replaces draft name (leased on rev) with one commit on the current publish
// branch holding the draft's touched files exactly as they are at rev, with a
// fresh base. Nothing is merged. seenMain is the publish-branch revision whose
// version the user chose to replace: if the draft's files changed on the
// publish branch since, it is ErrConflict (ConflictPath), so another device's
// publish is never overwritten unseen. The push rewrites the draft branch, so
// a host that protects draft branches against force pushes refuses it.
func (r *Repo) RestartDraft(ctx context.Context, name, rev, seenMain, message string, author Author) (string, error) {
	branch := r.draftBranch(name)
	return r.pushLoop(ctx, func() (plumbing.Hash, []pushRef, error) {
		draft, err := r.seenDraft(name, rev)
		if err != nil {
			return plumbing.ZeroHash, nil, err
		}
		tip, err := r.tracking(r.opts.Branch)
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
		return c, []pushRef{{branch, draft, c}}, err
	})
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
		return plumbing.ZeroHash, nil, fmt.Errorf("gitsync: draft commit %s has no %q trailer", tip, strings.TrimSpace(trailerBase))
	}
	return base, touched, nil
}

// DraftInfo describes one draft as last fetched.
type DraftInfo struct {
	Name    string    // e.g. "posts/hello"
	Rev     string    // the draft's tip
	Base    string    // the publish-branch revision it started from
	Touched []string  // paths the draft changed, sorted
	When    time.Time // the tip's commit time
}

// ListDrafts lists the drafts as last fetched, sorted by name. It uses no
// network. A draft whose tip has no draft metadata is skipped.
func (r *Repo) ListDrafts() ([]DraftInfo, error) {
	refs, err := r.r.References()
	if err != nil {
		return nil, err
	}
	defer refs.Close()
	prefix := plumbing.NewRemoteReferenceName(remoteName, r.draftBranch("")).String()
	out := []DraftInfo{}
	err = refs.ForEach(func(ref *plumbing.Reference) error {
		name, ok := strings.CutPrefix(ref.Name().String(), prefix)
		if !ok || name == "" || ref.Type() != plumbing.HashReference {
			return nil
		}
		base, touched, err := r.draftMeta(ref.Hash())
		if err != nil {
			return nil // not one of ours
		}
		c, err := r.r.CommitObject(ref.Hash())
		if err != nil {
			return err
		}
		var paths []string
		for _, p := range keys(touched) {
			if lp, ok := r.local(p); ok {
				paths = append(paths, lp)
			}
		}
		out = append(out, DraftInfo{Name: name, Rev: ref.Hash().String(), Base: base.String(), Touched: paths, When: c.Committer.When})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// DraftBehind reports whether the publish branch, as last fetched, changed
// any path the draft touches since the draft began: publishing it would be a
// ConflictPath. It never uses the network; a draft whose base commit this
// clone does not hold is reported as not behind (Publish checks for real).
func (r *Repo) DraftBehind(d DraftInfo) (bool, error) {
	base := plumbing.NewHash(d.Base)
	if _, err := r.r.CommitObject(base); err != nil {
		return false, nil
	}
	tip, err := r.tracking(r.opts.Branch)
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
