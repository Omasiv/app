package gitsync

import (
	"context"
	"errors"
	"fmt"
	"io"

	git "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/config"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/client"
	"github.com/go-git/go-git/v6/plumbing/format/packfile"
	"github.com/go-git/go-git/v6/plumbing/protocol/capability"
	"github.com/go-git/go-git/v6/plumbing/protocol/packp"
	"github.com/go-git/go-git/v6/plumbing/revlist"
	"github.com/go-git/go-git/v6/plumbing/transport"
)

// pushRef moves remote branch from old (ZeroHash = must not exist) to new (ZeroHash = delete).
type pushRef struct {
	branch   string
	old, new plumbing.Hash
}

// pushLoop is fetch → build → push, retried when the remote moved under us:
// the server refused a ref because its lease no longer held. Anything else
// (auth, network, no atomic support) would fail the same way again, so it is
// returned at once.
func (r *Repo) pushLoop(
	ctx context.Context,
	build func() (plumbing.Hash, []pushRef, error),
) (string, error) {
	rev, err := r.pushLoopRaw(ctx, build)
	return rev, r.unscope(err)
}

func (r *Repo) pushLoopRaw(
	ctx context.Context,
	build func() (plumbing.Hash, []pushRef, error),
) (string, error) {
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
			if a, ok := r.advanced[c]; ok && !a.IsZero() {
				delete(r.advanced, c)
				return a.String(), nil
			}
			return c.String(), nil
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		var rejected packp.CommandStatusErr
		if !errors.As(lastErr, &rejected) && !errors.Is(lastErr, ErrBranchMoved) {
			return "", lastErr
		}
	}
	return "", fmt.Errorf("gitsync: push failed after %d attempts: %w", maxAttempts, lastErr)
}

// push sends refs in one atomic push, talking receive-pack directly instead of
// going through go-git's Remote.Push. Each command carries the old hash we
// built on (ZeroHash = the branch must not exist yet), and receive-pack applies
// all of them in one transaction only if every ref still has that value: a
// lease per ref, like --force-with-lease, including "must be absent", which
// go-git's PushOptions cannot express (v6.0.0-beta.1 always takes the old hash
// from the server's advertisement). It also skips go-git's client-side
// fast-forward walk, which is wrong in shallow clones; the lease makes it
// unnecessary.
func (r *Repo) push(ctx context.Context, refs []pushRef) (err error) {
	if r.opts.Checkout != nil {
		return r.pushCheckout(ctx, refs)
	}
	if r.opts.URL == "" {
		return r.pushLocal(refs)
	}
	remote, err := r.r.Remote(remoteName)
	if err != nil {
		return fmt.Errorf("gitsync: %w", err)
	}
	urls := remote.Config().URLs
	if len(urls) == 0 {
		return fmt.Errorf("gitsync: remote %s has no URL", remoteName)
	}
	u, err := transport.ParseURL(urls[0])
	if err != nil {
		return fmt.Errorf("gitsync: remote URL: %w", err)
	}
	auth, err := r.opts.clientOptions(ctx)
	if err != nil {
		return err
	}
	sess, err := client.New(auth.opts...).
		Handshake(ctx, &transport.Request{URL: u, Command: transport.ReceivePackService})
	if err != nil {
		return fmt.Errorf("gitsync: connect: %w", auth.err(err))
	}
	defer func() {
		if cerr := sess.Close(); err == nil && cerr != nil {
			err = fmt.Errorf("gitsync: close push session: %w", cerr)
		}
	}()
	caps := sess.Capabilities()
	if len(refs) > 1 && !caps.Supports(capability.Atomic) {
		return fmt.Errorf("gitsync: server does not support atomic pushes")
	}

	cmds := make([]*packp.Command, 0, len(refs))
	var wants []plumbing.Hash
	needPack := false // go-git wants a packfile with any create or update, even an empty one
	for _, p := range refs {
		cmds = append(
			cmds,
			&packp.Command{Name: plumbing.NewBranchReferenceName(p.branch), Old: p.old, New: p.new},
		)
		if !p.new.IsZero() {
			wants = append(wants, p.new)
			needPack = true
		}
	}

	// Send only objects the server lacks: everything reachable from the new
	// tips, minus what its advertised refs and our shallow boundary cover.
	// This is the same have-set go-git's own push uses.
	adv, err := sess.GetRemoteRefs(ctx, nil)
	if err != nil {
		return fmt.Errorf("gitsync: list remote refs: %w", auth.err(err))
	}
	haves, err := r.r.Storer.Shallow()
	if err != nil {
		return err
	}
	for _, ref := range adv.References {
		if ref.Type() == plumbing.HashReference {
			haves = append(haves, ref.Hash())
		}
	}
	var objs []plumbing.Hash
	if len(wants) > 0 {
		if objs, err = revlist.Objects(r.r.Storer, wants, haves); err != nil {
			return fmt.Errorf("gitsync: list objects to push: %w", err)
		}
	}

	req := &transport.PushRequest{Commands: cmds, Atomic: true}
	encoded := make(chan error, 1)
	if !needPack {
		close(encoded)
	} else {
		cfg, err := r.r.Storer.Config()
		if err != nil {
			return err
		}
		rd, wr := io.Pipe()
		req.Packfile = rd
		go func() {
			enc := packfile.NewEncoder(wr, r.r.Storer, !caps.Supports(capability.OFSDelta))
			_, err := enc.Encode(objs, cfg.Pack.Window)
			encoded <- wr.CloseWithError(err) // nil err closes normally
		}()
		defer rd.Close() // unblocks the encoder if Push returns early
	}
	if err := sess.Push(ctx, r.r.Storer, req); err != nil {
		return fmt.Errorf("gitsync: push: %w", auth.err(err))
	}
	if err := <-encoded; err != nil {
		return fmt.Errorf("gitsync: encode pack: %w", err)
	}

	// Mirror the push into the remote-tracking refs so reads see it without a fetch.
	for _, p := range refs {
		name := r.trackingRef(p.branch)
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
			return &ConflictError{Kind: ConflictPath, Path: p, Msg: p + " changed remotely"}
		}
	}
	return nil
}

// ensureCommit fetches commit h (depth 1) if a shallow clone never saw it.
func (r *Repo) ensureCommit(ctx context.Context, h plumbing.Hash) error {
	if _, err := r.r.CommitObject(h); err == nil {
		return nil
	}
	auth, err := r.opts.clientOptions(ctx)
	if err != nil {
		return err
	}
	err = r.r.FetchContext(ctx, &git.FetchOptions{
		ClientOptions: auth.opts,
		RemoteName:    remoteName,
		RefSpecs:      []config.RefSpec{config.RefSpec(h.String() + ":refs/gitsync/base")},
		Depth:         1,
		Tags:          plumbing.NoTags,
		Filter:        filter(r.opts.BlobLimit),
	})
	if err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) {
		return fmt.Errorf("gitsync: fetch commit %s: %w", h, auth.err(err))
	}
	_ = r.r.Storer.RemoveReference("refs/gitsync/base")
	return nil
}
