package bridge

import (
	"context"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/wire"
)

// The history operations (ADR 0046). They read the publish branch's commits, so the shell fetches first; they do not
// fetch themselves. Opening an earlier version fetches its file if this clone never had it.

// EntryHistory lists the publish-branch commits that changed an entry, newest first. limit 0 is no cap.
func EntryHistory(dir, branch, prefix, username, token, collection, path string, limit int) *Reply {
	st, c, err := writeTarget(dir, branch, prefix, username, token, collection)
	if err != nil {
		return failureReply(err)
	}
	revs, more, err := content.History(st.s, c, path, limit)
	if err != nil {
		return failureReply(err)
	}
	out := wire.History{Revisions: []wire.Revision{}, More: more}
	for _, r := range revs {
		out.Revisions = append(out.Revisions, wire.Revision{
			Rev:     r.Rev,
			Message: r.Message,
			Author:  r.Author,
			When:    r.When.UTC().Format(time.RFC3339),
		})
	}
	return &Reply{Value: encode(out)}
}

// EntryAt opens an entry as it was at revision rev (a full commit id from EntryHistory). The result is read-only.
func EntryAt(dir, branch, prefix, username, token, collection, path, rev string) *Reply {
	st, c, err := writeTarget(dir, branch, prefix, username, token, collection)
	if err != nil {
		return failureReply(err)
	}
	e, err := content.OpenAt(context.Background(), st.s, c, path, rev)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(entryValue(e))}
}
