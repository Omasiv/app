package gitsync

import (
	"context"
	"errors"
	"fmt"
	"strings"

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
	blobs, err := r.writeBlobs(ch.Files)
	if err != nil {
		return "", err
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
			return plumbing.ZeroHash, nil, fmt.Errorf("%w: draft %s already exists", ErrConflict, name)
		case ch.Base == "":
			if parent, err = r.tracking(r.opts.Branch); err != nil {
				return plumbing.ZeroHash, nil, err
			}
			base = parent
		case !exists:
			return plumbing.ZeroHash, nil, fmt.Errorf("%w: draft %s was published or discarded", ErrConflict, name)
		default:
			if err := r.checkUnchanged(plumbing.NewHash(ch.Base), tip, keys(blobs)); err != nil {
				return plumbing.ZeroHash, nil, err
			}
			parent = tip
			if base, touched, err = r.draftMeta(tip); err != nil {
				return plumbing.ZeroHash, nil, err
			}
		}
		for p := range blobs {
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

// Publish squashes draft name onto the latest publish branch as one commit and
// deletes the draft branch in the same atomic push. It fails with ErrConflict
// if the publish branch changed any path the draft touched.
func (r *Repo) Publish(ctx context.Context, name, message string, author Author) (string, error) {
	branch := r.draftBranch(name)
	return r.pushLoop(ctx, func() (plumbing.Hash, []pushRef, error) {
		draft, err := r.tracking(branch)
		if err != nil {
			return plumbing.ZeroHash, nil, fmt.Errorf("draft %s: %w", name, err)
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
		paths := keys(touched)
		if err := r.checkUnchanged(base, tip, paths); err != nil {
			return plumbing.ZeroHash, nil, err
		}
		blobs := map[string]plumbing.Hash{}
		for _, p := range paths {
			if blobs[p], err = r.entry(draft, p); err != nil {
				return plumbing.ZeroHash, nil, err
			}
		}
		c, err := r.commitOn(tip, blobs, message, author)
		return c, []pushRef{{r.opts.Branch, tip, c}, {branch, draft, plumbing.ZeroHash}}, err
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
