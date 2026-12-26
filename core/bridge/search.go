package bridge

import (
	"context"
	"errors"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/search"
	"github.com/Omasiv/app/core/wire"
)

// Search finds the posts whose title, text or tags match text, across the publish branch with drafts applied. With a
// collection, only its posts are searched and all that match are returned; else limit is the most, 0 for the default. A
// query the core refuses is "invalid".
func Search(dir, branch, prefix, username, token, text, collection string, limit int) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	page, err := search.Run(context.Background(), st.snap, search.Query{Text: text, Collection: collection, Limit: limit})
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
		out.Hits = append(out.Hits, searchHit(h))
	}
	return &Reply{Value: encode(out)}
}

func searchHit(h search.Hit) wire.SearchHit {
	return wire.SearchHit{Title: h.Title, Snippet: h.Snippet, Ref: entryRef(h.Ref), Tags: h.Tags, Draft: h.Draft, Score: h.Score}
}

// SearchSites is Search over several sites (ADR 0233). sitesJSON is a JSON array of wire.SearchSite. It reads only what is
// on this device and never uses the network, so it takes no sign-in. A site that cannot be searched is a gap, not a
// failure. Value is a wire.SitesSearchPage.
func SearchSites(sitesJSON, text string, limit int) *Reply {
	var list []wire.SearchSite
	if err := decodeList(sitesJSON, &list); err != nil {
		return failureReply(err)
	}
	labels := make([]map[string]string, len(list)) // each written by its own site's Open
	sites := make([]search.Site, len(list))
	at := map[string]int{}
	for i, s := range list {
		at[s.ID] = i
		sites[i] = search.Site{ID: s.ID, Open: func() (content.Snapshot, error) {
			st, err := openRead(s.Dir, s.Branch, s.Prefix, "", "")
			if err != nil {
				return content.Snapshot{}, err
			}
			snap, err := content.Local(st)
			if err != nil {
				return snap, err
			}
			sch, err := schema.Load(snap.Main)
			if err != nil {
				return snap, err
			}
			labels[i] = map[string]string{}
			for _, c := range sch.Collections {
				labels[i][c.Name] = c.Label
			}
			return snap, nil
		}}
	}
	page, err := search.Sites(context.Background(), sites, search.Query{Text: text, Limit: limit})
	if err != nil {
		return failureReply(err)
	}
	out := wire.SitesSearchPage{Hits: []wire.SiteSearchHit{}, Gaps: []wire.SiteSearchGap{}, More: page.More}
	for _, h := range page.Hits {
		label := labels[at[h.SiteID]][h.Ref.Collection]
		if label == "" {
			label = h.Ref.Collection
		}
		out.Hits = append(out.Hits, wire.SiteSearchHit{SiteID: h.SiteID, Collection: label, Hit: searchHit(h.Hit)})
	}
	for _, g := range page.Partial {
		reason := "unread"
		switch {
		case errors.Is(g.Err, repo.ErrBlobNotLocal) || g.Reason == search.ReasonNotLocal:
			reason = "notLocal"
		case g.Err != nil:
			reason = "failed"
		case g.Reason == search.ReasonLimit:
			reason = "limit"
		}
		out.Gaps = append(out.Gaps, wire.SiteSearchGap{SiteID: g.SiteID, Skipped: g.Skipped, Reason: reason})
	}
	return &Reply{Value: encode(out)}
}
