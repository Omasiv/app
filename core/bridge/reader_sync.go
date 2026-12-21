package bridge

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Omasiv/app/core/filesync"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/subscriptions"
	"github.com/Omasiv/app/core/wire"
)

// ReaderSyncStatus returns how many files of the Reader repository changed here since the last sync. It makes no network call.
func ReaderSyncStatus(dataDir string) *Reply {
	r, err := subscriptions.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	n, err := subscriptions.Status(r)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(syncStateWire(filesync.Result{Pending: n}))}
}

// ReaderSync fetches the Reader repository's remote, sends this device's changes and brings in the remote's. A change to
// subscriptions.opml on both sides is returned as a conflict and nothing is pushed.
func ReaderSync(dataDir, username, token string, events EventCallback) *Reply {
	r, err := subscriptions.Open(dataDir, options(username, token, events))
	if err != nil {
		return failureReply(err)
	}
	res, err := subscriptions.Sync(context.Background(), r, time.Now())
	return syncReply(readerSlot(dataDir), res, err)
}

// ReaderSyncResolve syncs with the side given for each conflicting file in choicesJSON, a JSON array of {path, side}.
// expectedRevision is the revision the conflicts were shown at. A different one is "stale".
func ReaderSyncResolve(dataDir, expectedRevision, choicesJSON, username, token string, events EventCallback) *Reply {
	var in []syncChoiceJSON
	if err := json.Unmarshal([]byte(choicesJSON), &in); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	choices := make([]filesync.Choice, 0, len(in))
	for _, c := range in {
		choices = append(choices, filesync.Choice{Path: c.Path, Side: c.Side})
	}
	r, err := subscriptions.Open(dataDir, options(username, token, events))
	if err != nil {
		return failureReply(err)
	}
	res, err := subscriptions.Resolve(context.Background(), r, expectedRevision, choices, time.Now())
	return syncReply(readerSlot(dataDir), res, err)
}

// ReaderSyncIncoming asks the Reader repository's remote whether another device has sent changes since the last sync. It
// fetches nothing.
func ReaderSyncIncoming(dataDir, username, token string) *Reply {
	r, err := subscriptions.Open(dataDir, options(username, token, nil))
	if err != nil {
		return failureReply(err)
	}
	in, err := subscriptions.Incoming(context.Background(), r)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.SyncIncoming{Incoming: in})}
}
