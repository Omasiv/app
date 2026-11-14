package gitsync

import (
	"context"
	"errors"
	"fmt"

	git "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/config"
	"github.com/go-git/go-git/v6/plumbing"
)

// pushRef moves remote branch from old (ZeroHash = must not exist) to new (ZeroHash = delete).
type pushRef struct {
	branch   string
	old, new plumbing.Hash
}

// pushLoop is fetch → build → push, retried when the remote moved under us.
func (r *Repo) pushLoop(ctx context.Context, build func() (plumbing.Hash, []pushRef, error)) (string, error) {
	var lastErr error
	for range maxAttempts {
		if err := r.Fetch(ctx); err != nil {
			return "", err
		}
		c, refs, err := build()
		if err != nil {
			return "", err
		}
		if lastErr = r.push(ctx, refs); lastErr == nil {
			return c.String(), nil
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
	}
	return "", fmt.Errorf("gitsync: push failed after %d attempts: %w", maxAttempts, lastErr)
}

// push sends refs in one atomic push. Updates to existing refs are forced:
// go-git's client-side fast-forward walk treats parents of shallow commits as
// boundaries, so a depth-1 draft whose parent is the main tip makes every main
// push look non-fast-forward (v6.0.0-beta.1, remote.go isFastForward). That
// is safe because each command carries the advertised old hash, which
// RequireRemoteRefs pins to the value we built on, and receive-pack rejects
// the update if the ref has moved since: in effect --force-with-lease.
func (r *Repo) push(ctx context.Context, refs []pushRef) error {
	var specs, require []config.RefSpec
	for _, p := range refs {
		dst := "refs/heads/" + p.branch
		switch {
		case p.new.IsZero():
			specs = append(specs, config.RefSpec(":"+dst))
		case p.old.IsZero():
			// New ref: no lease to pin, so keep go-git's check that it is absent.
			specs = append(specs, config.RefSpec(p.new.String()+":"+dst))
		default:
			// "+" skips go-git's local fast-forward walk; see the doc comment on push.
			specs = append(specs, config.RefSpec("+"+p.new.String()+":"+dst))
		}
		if !p.old.IsZero() {
			require = append(require, config.RefSpec(p.old.String()+":"+dst))
		}
	}
	err := r.r.PushContext(ctx, &git.PushOptions{
		RemoteName:        remoteName,
		RefSpecs:          specs,
		RequireRemoteRefs: require,
		Atomic:            true,
	})
	if err != nil {
		return err
	}
	// Mirror the push into the remote-tracking refs so reads see it without a fetch.
	for _, p := range refs {
		name := plumbing.NewRemoteReferenceName(remoteName, p.branch)
		if p.new.IsZero() {
			err = r.r.Storer.RemoveReference(name)
		} else {
			err = r.r.Storer.SetReference(plumbing.NewHashReference(name, p.new))
		}
		if err != nil {
			return fmt.Errorf("gitsync: update %s: %w", name, err)
		}
	}
	return nil
}

// checkUnchanged returns ErrConflict if any path differs between base and tip.
func (r *Repo) checkUnchanged(base, tip plumbing.Hash, paths []string) error {
	if base == tip {
		return nil
	}
	for _, p := range paths {
		a, err := r.entry(base, p)
		if err != nil {
			return err
		}
		b, err := r.entry(tip, p)
		if err != nil {
			return err
		}
		if a != b {
			return fmt.Errorf("%w: %s changed remotely", ErrConflict, p)
		}
	}
	return nil
}

// ensureCommit fetches commit h (depth 1) if a shallow clone never saw it.
func (r *Repo) ensureCommit(ctx context.Context, h plumbing.Hash) error {
	if _, err := r.r.CommitObject(h); err == nil {
		return nil
	}
	err := r.r.FetchContext(ctx, &git.FetchOptions{
		RemoteName: remoteName,
		RefSpecs:   []config.RefSpec{config.RefSpec(h.String() + ":refs/gitsync/base")},
		Depth:      1,
		Tags:       plumbing.NoTags,
		Filter:     filter(r.opts.BlobLimit),
	})
	if err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) {
		return fmt.Errorf("gitsync: fetch draft base %s: %w", h, err)
	}
	_ = r.r.Storer.RemoveReference("refs/gitsync/base")
	return nil
}
