package bridge

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Omasiv/app/core/account"
	"github.com/Omasiv/app/core/filesync"
	"github.com/Omasiv/app/core/library"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// syncChoiceJSON is one file's side in a resolve, as the shell sends it. Side is "local" or "remote".
type syncChoiceJSON struct {
	Path string `json:"path"`
	Side string `json:"side"`
}

func syncStateWire(res filesync.Result) wire.SyncState {
	out := wire.SyncState{Synced: res.Synced, Pending: res.Pending, Revision: res.Revision, Conflicts: []wire.SyncConflict{}}
	for _, c := range res.Conflicts {
		out.Conflicts = append(out.Conflicts, wire.SyncConflict{
			Path: c.Path, Local: c.Local, Remote: c.Remote, LocalDeleted: c.LocalDeleted, RemoteDeleted: c.RemoteDeleted,
		})
	}
	return out
}

// syncReply records when a sync matched the remote, and returns its result.
func syncReply(slot account.Slot, res filesync.Result, err error) *Reply {
	if err == nil && res.Synced {
		err = slot.MarkSynced(time.Now())
	}
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(syncStateWire(res))}
}

// LibrarySyncStatus returns how many files changed here since the last sync. It makes no network call.
func LibrarySyncStatus(dataDir string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	n, err := library.Status(r)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.SyncState{Pending: n, Conflicts: []wire.SyncConflict{}})}
}

// LibrarySync fetches the library's remote, sends this device's changes and brings in the remote's. A file changed on both
// sides is returned as a conflict and nothing is pushed.
func LibrarySync(dataDir, username, token string, events EventCallback) *Reply {
	r, err := library.Open(dataDir, options(username, token, events))
	if err != nil {
		return failureReply(err)
	}
	res, err := library.Sync(context.Background(), r, time.Now())
	return syncReply(librarySlot(dataDir), res, err)
}

// LibrarySyncResolve syncs with the side given for each conflicting file in choicesJSON, a JSON array of {path, side}.
// expectedRevision is the revision the conflicts were shown at. A different one is "stale".
func LibrarySyncResolve(dataDir, expectedRevision, choicesJSON, username, token string, events EventCallback) *Reply {
	var in []syncChoiceJSON
	if err := json.Unmarshal([]byte(choicesJSON), &in); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	choices := make([]library.Choice, 0, len(in))
	for _, c := range in {
		choices = append(choices, library.Choice{Path: c.Path, Side: c.Side})
	}
	r, err := library.Open(dataDir, options(username, token, events))
	if err != nil {
		return failureReply(err)
	}
	res, err := library.Resolve(context.Background(), r, expectedRevision, choices, time.Now())
	return syncReply(librarySlot(dataDir), res, err)
}

// LibrarySyncIncoming asks the library's remote whether another device has sent changes since the last sync. It fetches
// nothing.
func LibrarySyncIncoming(dataDir, username, token string) *Reply {
	r, err := library.Open(dataDir, options(username, token, nil))
	if err != nil {
		return failureReply(err)
	}
	in, err := library.Incoming(context.Background(), r)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.SyncIncoming{Incoming: in})}
}
