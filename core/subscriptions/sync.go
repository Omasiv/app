package subscriptions

import (
	"context"
	"time"

	"github.com/Omasiv/app/core/filesync"
	"github.com/Omasiv/app/core/repo"
)

// target is the Reader repository's branch, held under the subscriptions' write lock, so no subscription change lands
// between a sync's check and its push (ADR 0078, ADR 0075).
var target = filesync.Target{Branch: Branch, Lock: &writeMu, Message: "Sync the Reader"}

// Status is the number of files changed on this device since the last sync. It makes no network call.
func Status(r *repo.Repo) (int, error) { return filesync.Status(r, target) }

// Incoming reports whether another device has sent changes since this one last synced. It asks the remote for the
// branch's tip and fetches nothing.
func Incoming(ctx context.Context, r *repo.Repo) (bool, error) {
	return filesync.Incoming(ctx, r, target)
}

// Sync fetches the Reader repository's remote, sends this device's changes and brings in the remote's. A change to
// subscriptions.opml on both sides is a conflict: nothing is pushed and the result shows both lists.
func Sync(ctx context.Context, r *repo.Repo, now time.Time) (filesync.Result, error) {
	return filesync.Sync(ctx, r, target, now)
}

// Resolve syncs with the side given for each conflicting file. expectedRevision is the revision the conflicts were shown at.
func Resolve(ctx context.Context, r *repo.Repo, expectedRevision string, choices []filesync.Choice, now time.Time) (filesync.Result, error) {
	return filesync.Resolve(ctx, r, target, expectedRevision, choices, now)
}
