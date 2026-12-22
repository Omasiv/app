package bridge

import (
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/seo"
	"github.com/Omasiv/app/core/wire"
)

// SEODraft is the draft that sets up sharing (ADR 0089).
const SEODraft = "site-files/seo"

// SEOStatus reports the site's sharing tags, Astro sitemap and collection fields (ADR 0089).
func SEOStatus(dir, branch, prefix, username, token string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	gen := schema.DetectGenerator(st.snap.Main)
	r, err := seo.Read(st.snap.Main, st.snap.Ensure, st.sch, gen)
	if err != nil {
		return failureReply(err)
	}
	out := wire.SEOStatus{
		Generator: r.Generator,
		Sharing: wire.SEOSharing{State: r.Sharing.State, File: r.Sharing.File, Writable: r.Sharing.Writable,
			Lines: r.Sharing.Lines, Message: r.Sharing.Message},
		Sitemap:  wire.SEOSitemap{Supported: r.Sitemap.Supported, On: r.Sitemap.On, Message: r.Sitemap.Message},
		Editable: r.Editable,
	}
	// Lists cross as arrays, never null: the shell's decoder needs them.
	if out.Sharing.Lines == nil {
		out.Sharing.Lines = []string{}
	}
	out.Collections = []wire.SEOCollection{}
	for _, c := range r.Collections {
		missing := c.Missing
		if missing == nil {
			missing = []string{}
		}
		out.Collections = append(out.Collections, wire.SEOCollection{Name: c.Name, Missing: missing})
	}
	return &Reply{Value: encode(out)}
}

// SEOSetUp writes whatever sharing still needs, in one draft: the collection fields (omasiv.yml sites) and the Hugo head
// lines. A site with nothing to do gets an empty reply and no draft.
func SEOSetUp(dir, branch, prefix, username, token, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	gen := schema.DetectGenerator(st.snap.Main)
	changes, err := seo.Plan(st.snap.Main, st.snap.Ensure, st.sch, gen)
	if err != nil {
		return failureReply(err)
	}
	if len(changes) == 0 {
		return &Reply{}
	}
	hash, err := st.s.Save(SEODraft, changes, signature(name, email))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Draft: SEODraft, Value: hash.String()}
}
