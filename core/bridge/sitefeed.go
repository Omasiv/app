package bridge

import (
	"encoding/json"
	"errors"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/sitefeed"
	"github.com/Omasiv/app/core/wire"
)

// SiteFeedDraft is the draft a feed save writes to. Publishing it is the caller's step (ADR 0045).
const SiteFeedDraft = "site-files/feed"

// SiteFeedStatus reports the feed and robots.txt of an Astro site, read from the publish branch (ADR 0083).
func SiteFeedStatus(dir, branch, prefix, username, token string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	if err := st.snap.Ensure(sitefeed.FeedPath, sitefeed.RobotsPath); err != nil {
		return failureReply(err)
	}
	out := wire.SiteFeedStatus{
		Generator:   schema.DetectGenerator(st.snap.Main),
		Collections: collectionNames(st.sch),
	}
	if out.Generator == "eleventy" {
		return eleventyStatus(st, out)
	}
	out.Supported = out.Generator == "astro"
	if out.Supported {
		own, err := sitefeed.OwnFeed(st.snap.Main, st.snap.Ensure, false, sitefeed.FeedPath)
		if err != nil {
			return failureReply(err)
		}
		out.Own, out.OwnAddress = own, sitefeed.AstroRoute(own)
	}
	feed, err := sitefeed.ReadFeed(st.snap.Main)
	if err != nil {
		return failureReply(err)
	}
	robots, err := sitefeed.ReadRobots(st.snap.Main)
	if err != nil {
		return failureReply(err)
	}
	out.Feed = wire.SiteFeedFile{Present: feed.Present, Owned: feed.Owned, FirstLine: feed.FirstLine}
	out.Robots = wire.SiteFeedFile{Present: robots.Present, Owned: robots.Owned, FirstLine: robots.FirstLine}
	if feed.Owned {
		s := feed.Settings
		out.Settings = wire.SiteFeedSettings{Title: s.Title, Description: s.Description, URL: s.URL, Collection: s.Collection, Limit: s.Limit}
	}
	return &Reply{Value: encode(out)}
}

// SiteFeedSave writes the feed (and robots.txt, unless the site has its own) into the site-feed draft. The feed is
// refused when the site has its own feed file, because that file is not the app's to change.
func SiteFeedSave(dir, branch, prefix, username, token, settingsJSON, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	if err := st.snap.Ensure(sitefeed.FeedPath, sitefeed.RobotsPath); err != nil {
		return failureReply(err)
	}
	gen := schema.DetectGenerator(st.snap.Main)
	if gen != "astro" && gen != "eleventy" {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errors.New("this generator's feed is set in its config or not offered")})
	}
	var in wire.SiteFeedSettings
	if err := json.Unmarshal([]byte(settingsJSON), &in); err != nil {
		return failureReply(repo.ErrInvalid)
	}
	if gen == "eleventy" {
		return eleventySave(st, in, name, email)
	}
	s := sitefeed.Settings{Title: in.Title, Description: in.Description, URL: in.URL, Collection: in.Collection, Limit: in.Limit}
	if err := s.Validate(collectionNames(st.sch)); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	feed, err := sitefeed.ReadFeed(st.snap.Main)
	if err != nil {
		return failureReply(err)
	}
	if feed.Present && !feed.Owned {
		return failureReply(sitefeed.ErrSiteOwned)
	}
	// A second feed beside the site's own would serve the same address twice (ADR 0198).
	if own, err := sitefeed.OwnFeed(st.snap.Main, st.snap.Ensure, false, sitefeed.FeedPath); err != nil {
		return failureReply(err)
	} else if own != "" {
		return failureReply(sitefeed.ErrSiteOwned)
	}
	body, err := sitefeed.Feed(s)
	if err != nil {
		return failureReply(err)
	}
	changes := []repo.Change{{Path: sitefeed.FeedPath, Content: body}}
	robots, err := sitefeed.ReadRobots(st.snap.Main)
	if err != nil {
		return failureReply(err)
	}
	if !robots.Present || robots.Owned {
		changes = append(changes, repo.Change{Path: sitefeed.RobotsPath, Content: sitefeed.Robots()})
	}
	hash, err := st.s.Save(SiteFeedDraft, changes, signature(name, email))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Draft: SiteFeedDraft, Value: hash.String()}
}

func collectionNames(sch schema.Schema) []string {
	out := make([]string, 0, len(sch.Collections))
	for _, c := range sch.Collections {
		out = append(out, c.Name)
	}
	return out
}
