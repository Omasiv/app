package bridge

import (
	"time"

	"github.com/Omasiv/app/core/fediversepost"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// PostTemplatePreview fills a cross-post template that is not saved yet with the collection's newest published entry
// (ADR 0197). kind is "bluesky", "fediverse" or "micropub". It reads this device's copy only.
func PostTemplatePreview(dir, branch, prefix, username, token, kind, collection, template, siteURL, urlPattern string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	p, err := fediversepost.PreviewTemplate(st.snap, fediversepost.TemplateInput{
		Kind: kind, Collection: collection, Template: template, SiteURL: siteURL, URLPattern: urlPattern,
	}, time.Now())
	if err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	return &Reply{Value: encode(wire.PostTemplatePreview{
		Text: p.Text, Count: p.Count, Limit: p.Limit, HasEntry: p.HasEntry, Entry: p.Entry, Fields: p.Fields,
	})}
}
