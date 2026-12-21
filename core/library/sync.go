package library

import (
	"context"
	"time"

	"github.com/Omasiv/app/core/filesync"
	"github.com/Omasiv/app/core/repo"
)

// Sync rules are shared with the Reader repository (ADR 0078); see package filesync (ADR 0075).

// Choice sides for a conflicting file.
const (
	SideLocal  = filesync.SideLocal
	SideRemote = filesync.SideRemote
)

// Errors a sync can return. The bridge maps them to reply codes.
var (
	ErrSyncStale  = filesync.ErrStale
	ErrSyncChoice = filesync.ErrChoice
)

// Sync-result shapes, shared with the Reader repository.
type (
	Conflict = filesync.Conflict
	Result   = filesync.Result
	Choice   = filesync.Choice
)

// target is the library's branch, held under the library's write lock.
var target = filesync.Target{Branch: Branch, Lock: &writeMu, Message: "Sync library"}

// Status is the number of files changed on this device since the last sync. It makes no network call.
func Status(r *repo.Repo) (int, error) { return filesync.Status(r, target) }

// Incoming reports whether another device has sent changes since this one last synced. It asks the remote for the
// branch's tip and fetches nothing.
func Incoming(ctx context.Context, r *repo.Repo) (bool, error) {
	return filesync.Incoming(ctx, r, target)
}

// Sync fetches the remote, sends this device's changes, and brings in the remote's. A file changed on both sides is a
// conflict: nothing is pushed and the result lists it.
func Sync(ctx context.Context, r *repo.Repo, now time.Time) (Result, error) {
	return filesync.Sync(ctx, r, target, now)
}

// Resolve syncs with the given side for each conflicting file. expectedRevision is the revision the conflicts were shown at.
func Resolve(ctx context.Context, r *repo.Repo, expectedRevision string, choices []Choice, now time.Time) (Result, error) {
	return filesync.Resolve(ctx, r, target, expectedRevision, choices, now)
}
