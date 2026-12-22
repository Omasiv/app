package bridge

import (
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/sitefeed"
	"github.com/Omasiv/app/core/wire"
)

// Eleventy's feed, sitemap and robots.txt are templates in the input folder (ADR 0085).

// eleventyStatus fills a status for an Eleventy site from the three templates.
func eleventyStatus(st readState, out wire.SiteFeedStatus) *Reply {
	if err := st.snap.Ensure(sitefeed.EleventyConfigs()...); err != nil {
		return failureReply(err)
	}
	input, err := sitefeed.EleventyInput(st.snap.Main)
	if err != nil {
		out.Problem = err.Error()
		return &Reply{Value: encode(out)}
	}
	feedP, sitemapP, robotsP := sitefeed.EleventyPaths(input)
	if err := st.snap.Ensure(feedP, sitemapP, robotsP); err != nil {
		return failureReply(err)
	}
	out.Supported = true
	out.Input = input
	own, err := sitefeed.OwnFeed(st.snap.Main, st.snap.Ensure, true, feedP)
	if err != nil {
		return failureReply(err)
	}
	out.Own = own
	feed, err := sitefeed.ReadEleventyFeed(st.snap.Main, feedP)
	if err != nil {
		return failureReply(err)
	}
	sitemap, err := sitefeed.ReadEleventySitemap(st.snap.Main, sitemapP)
	if err != nil {
		return failureReply(err)
	}
	robots, err := sitefeed.ReadEleventyRobots(st.snap.Main, robotsP)
	if err != nil {
		return failureReply(err)
	}
	out.Feed = wire.SiteFeedFile{Present: feed.Present, Owned: feed.Owned, FirstLine: feed.FirstLine}
	out.Sitemap = wire.SiteFeedFile{Present: sitemap.Present, Owned: sitemap.Owned, FirstLine: sitemap.FirstLine}
	out.Robots = wire.SiteFeedFile{Present: robots.Present, Owned: robots.Owned, FirstLine: robots.FirstLine}
	if feed.Owned {
		s := feed.Settings
		out.Settings = wire.SiteFeedSettings{
			Title: s.Title, Description: s.Description, URL: s.URL, Collection: s.Collection, Limit: s.Limit,
			Robots: robots.Owned, Sitemap: sitemap.Owned,
		}
	}
	return &Reply{Value: encode(out)}
}

// eleventySave writes the feed, and the sitemap and robots.txt when on, into the site-files/feed draft. A file the site
// wrote itself is never replaced.
func eleventySave(st readState, in wire.SiteFeedSettings, name, email string) *Reply {
	s := sitefeed.Settings{Title: in.Title, Description: in.Description, URL: in.URL, Collection: in.Collection, Limit: in.Limit}
	if err := s.Validate(collectionNames(st.sch)); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	if err := st.snap.Ensure(sitefeed.EleventyConfigs()...); err != nil {
		return failureReply(err)
	}
	input, err := sitefeed.EleventyInput(st.snap.Main)
	if err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	feedP, sitemapP, robotsP := sitefeed.EleventyPaths(input)
	if err := st.snap.Ensure(feedP, sitemapP, robotsP); err != nil {
		return failureReply(err)
	}
	feed, err := sitefeed.ReadEleventyFeed(st.snap.Main, feedP)
	if err != nil {
		return failureReply(err)
	}
	// A second feed beside the site's own would serve the same address twice (ADR 0198).
	if own, err := sitefeed.OwnFeed(st.snap.Main, st.snap.Ensure, true, feedP); err != nil {
		return failureReply(err)
	} else if own != "" {
		return failureReply(sitefeed.ErrSiteOwned)
	}
	sitemap, err := sitefeed.ReadEleventySitemap(st.snap.Main, sitemapP)
	if err != nil {
		return failureReply(err)
	}
	robots, err := sitefeed.ReadEleventyRobots(st.snap.Main, robotsP)
	if err != nil {
		return failureReply(err)
	}
	var changes []repo.Change
	feedChange, _, err := sitefeed.Plan(feed, true, feedP, func() []byte { b, _ := sitefeed.EleventyFeed(s); return b })
	if err != nil {
		return failureReply(err)
	}
	changes = append(changes, feedChange)
	for _, f := range []struct {
		on      bool
		cur     sitefeed.File
		path    string
		content func() []byte
	}{
		{in.Sitemap, sitemap, sitemapP, func() []byte { b, _ := sitefeed.EleventySitemap(s); return b }},
		{in.Robots, robots, robotsP, sitefeed.EleventyRobots},
	} {
		if f.cur.Present && !f.cur.Owned {
			continue // the site's own file is left as it is (ADR 0083)
		}
		c, ok, err := sitefeed.Plan(f.cur, f.on, f.path, f.content)
		if err != nil {
			return failureReply(err)
		}
		if ok {
			changes = append(changes, c)
		}
	}
	hash, err := st.s.Save(SiteFeedDraft, changes, signature(name, email))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Draft: SiteFeedDraft, Value: hash.String()}
}
