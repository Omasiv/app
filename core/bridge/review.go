package bridge

import (
	"context"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/site"
	"github.com/Omasiv/app/core/wire"
)

// DraftReview reads what publishing a draft would change, and what stops it (ADR 0225). It writes nothing. Value is a
// wire.DraftReview.
func DraftReview(dir, branch, prefix, username, token, draft string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	r, err := content.ReviewDraft(context.Background(), st.s, st.snap, st.sch, draft)
	if err != nil {
		return failureReply(err)
	}
	out := wire.DraftReview{
		Draft: r.Draft.Name, Tip: r.Draft.Tip.String(), Entries: []wire.ReviewEntry{}, Files: []wire.ReviewFile{},
		Rules: rulesRows(r.Rules),
	}
	for _, e := range r.Entries {
		row := wire.ReviewEntry{Change: changeWire(e.Change)}
		row.Was, row.HasWas = reviewSide(e.Was)
		row.Now, row.HasNow = reviewSide(e.Now)
		shown := e.Now
		if shown == nil {
			shown = e.Was
		}
		if shown != nil {
			row.Title = content.TitleOf(shown.Fields, shown.Slug)
		}
		out.Entries = append(out.Entries, row)
	}
	for _, f := range r.Files {
		out.Files = append(out.Files, wire.ReviewFile{Change: changeWire(f.Change), IsText: f.IsText, Was: f.Was, Now: f.Now})
	}
	return &Reply{Value: encode(out)}
}

func changeWire(c site.FileChange) wire.ReviewChange {
	return wire.ReviewChange{Path: c.Path, Kind: c.Kind, Size: c.Size, Clashes: c.Clashes}
}

func reviewSide(e *content.Entry) (wire.Entry, bool) {
	if e == nil {
		return entryValue(content.Entry{Keys: []string{}}), false
	}
	return entryValue(*e), true
}
