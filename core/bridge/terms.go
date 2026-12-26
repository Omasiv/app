package bridge

import (
	"context"
	"slices"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/wire"
)

// Terms lists the tags, categories or other values a field has over a collection, with drafts applied (ADR 0232). The
// field is text or a list of text. Value is a wire.TermList.
func Terms(dir, branch, prefix, username, token, collection, field string) *Reply {
	st, c, err := writeTarget(dir, branch, prefix, username, token, collection)
	if err != nil {
		return failureReply(err)
	}
	list, err := content.ListTerms(st.snap, c, field)
	if err != nil {
		return failureReply(err)
	}
	out := wire.TermList{Terms: []wire.Term{}, Unreadable: list.Unreadable, Truncated: list.Truncated}
	for _, t := range list.Terms {
		out.Terms = append(out.Terms, wire.Term{Value: t.Value, Paths: t.Paths})
	}
	return &Reply{Value: encode(out)}
}

// ChangeTerms puts the value to in the place of each value of fromJSON, a JSON array, on every post of the collection
// that has one: a rename, or a merge when to is there already. Each post is changed in its own draft, one at a time, as
// BulkEntries does, and nothing is undone when a later one fails. Value is a JSON array of wire.BulkOutcome, one for each
// post that had a value.
func ChangeTerms(dir, branch, prefix, username, token, collection, field, fromJSON, to, name, email string) *Reply {
	change := content.TermChange{Field: field, To: to}
	if err := decodeList(fromJSON, &change.From); err != nil {
		return failureReply(err)
	}
	st, c, err := writeTarget(dir, branch, prefix, username, token, collection)
	if err != nil {
		return failureReply(err)
	}
	if change, err = change.Clean(c); err != nil {
		return failureReply(err)
	}
	list, err := content.ListTerms(st.snap, c, field)
	if err != nil {
		return failureReply(err)
	}
	var paths []string
	for _, t := range list.Terms {
		if slices.Contains(change.From, t.Value) {
			paths = append(paths, t.Paths...)
		}
	}
	slices.Sort(paths)
	out := []wire.BulkOutcome{}
	snap := st.snap
	for _, p := range slices.Compact(paths) {
		o := wire.BulkOutcome{Path: p, Title: content.Slug(p), Result: "done"}
		// Read again for each, so that a save made meanwhile is not lost.
		if snap, err = snap.Refresh(context.Background(), st.s); err == nil {
			var e content.Entry
			e, o.Detail, err = content.ChangeTerms(st.s, snap, c, p, change, signature(name, email))
			if e.Slug != "" {
				o.Title = content.TitleOf(e.Fields, e.Slug)
			}
			if o.Detail != "" {
				o.Result = "skipped"
			}
		}
		if err != nil {
			f := failureReply(err)
			o.Result, o.Detail, o.Code = "failed", f.Message, f.Code
		}
		out = append(out, o)
	}
	return &Reply{Value: encode(out)}
}
