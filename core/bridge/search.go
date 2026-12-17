package bridge

import (
	"context"
	"encoding/json"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/search"
	"github.com/Omasiv/app/core/wire"
)

// Search finds entries and tags whose title, body or tags match text, across the publish branch with drafts applied.
// kindsJSON is a JSON array of "entry" and "tag", or "" for both; limit is the most hits, 0 for the default. A query
// the core refuses is "invalid".
func Search(dir, branch, prefix, username, token, text, kindsJSON string, limit int) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	var kinds []string
	if kindsJSON != "" {
		if err := json.Unmarshal([]byte(kindsJSON), &kinds); err != nil {
			return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
		}
	}
	page, err := search.Run(context.Background(), st.snap, search.Query{Text: text, Kinds: kinds, Limit: limit})
	if err != nil {
		return failureReply(err)
	}
	out := wire.SearchPage{
		Hits: []wire.SearchHit{},
		Coverage: wire.SearchCoverage{
			Complete: page.Coverage.Complete, Skipped: page.Coverage.Skipped, Reason: page.Coverage.Reason,
		},
	}
	for _, h := range page.Hits {
		out.Hits = append(out.Hits, wire.SearchHit{
			Kind: h.Kind, Title: h.Title, Snippet: h.Snippet, Ref: entryRef(h.Ref),
			Collection: h.Collection, Field: h.Field, Draft: h.Draft, Score: h.Score,
		})
	}
	return &Reply{Value: encode(out)}
}
