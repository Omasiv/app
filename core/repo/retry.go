package repo

import (
	"context"
	"fmt"
	"strings"

	"github.com/go-git/go-git/v6/plumbing"
)

// MaxPushAttempts is how many times PushWithRetry tries before it gives up (ADR 0007).
const MaxPushAttempts = 3

// Build makes the updates to push, from the remote's tips as the last fetch saw them. tips maps
// each branch's full name (refs/heads/...) to its tip. Build may run more than once: each attempt
// fetches first, so it always sees the newest tips. Build returns no updates when there is
// nothing to do, and PushWithRetry then returns without pushing.
type Build func(tips map[string]plumbing.Hash) ([]Update, error)

// PushWithRetry fetches, asks build for the updates, and pushes them atomically (ADR 0007). A
// push refused because a ref moved (CodeStale or CodeRejected) fetches again, rebuilds on the
// newer tips and tries again, up to MaxPushAttempts times. Any other error is returned at once,
// and so is an error from build. After the last attempt it returns CodeStale.
func (r *Repo) PushWithRetry(ctx context.Context, build Build) error {
	var last error
	for attempt := 1; attempt <= MaxPushAttempts; attempt++ {
		if attempt > 1 {
			emit(r.opts.Events, Event{Operation: "push", Phase: "retrying",
				Done: int64(attempt), Total: MaxPushAttempts})
		}
		if err := r.Fetch(ctx); err != nil {
			return err
		}
		tips, err := r.remoteTips()
		if err != nil {
			return err
		}
		updates, err := build(tips)
		if err != nil {
			return err
		}
		if len(updates) == 0 {
			return nil
		}
		err = r.Push(ctx, updates)
		if err == nil {
			return nil
		}
		if c := CodeOf(err); c != CodeStale && c != CodeRejected {
			return err
		}
		last = err
	}
	return &Error{Code: CodeStale, Err: fmt.Errorf("gave up after %d attempts: %w", MaxPushAttempts, last)}
}

// remoteTips returns the branch tips the last fetch saw, keyed by refs/heads/... name. They are
// the tracking refs under refs/remotes/origin/, renamed.
func (r *Repo) remoteTips() (map[string]plumbing.Hash, error) {
	const prefix = "refs/remotes/origin/"
	tips := map[string]plumbing.Hash{}
	iter, err := r.git.References()
	if err != nil {
		return nil, &Error{Code: CodeNetwork, Err: err}
	}
	defer iter.Close()
	err = iter.ForEach(func(ref *plumbing.Reference) error {
		name := ref.Name().String()
		if ref.Type() != plumbing.HashReference || !strings.HasPrefix(name, prefix) {
			return nil
		}
		tips["refs/heads/"+strings.TrimPrefix(name, prefix)] = ref.Hash()
		return nil
	})
	if err != nil {
		return nil, &Error{Code: CodeNetwork, Err: err}
	}
	return tips, nil
}
