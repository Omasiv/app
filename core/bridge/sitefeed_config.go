package bridge

import (
	"bytes"
	"encoding/json"
	"io/fs"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/sitefeed"
	"github.com/Omasiv/app/core/wire"
)

// configPaths are the config files a Hugo or Zola site may have, which the snapshot must fetch before they are read.
var configPaths = []string{
	"hugo.toml", "config.toml", "hugo.yaml", "hugo.yml", "config.yaml", "hugo.json", "config.json",
	"_config.yml", "_config.yaml", "Gemfile", jekyllRobotsPath,
}

// jekyllRobotsPath is Jekyll's robots.txt, at the site root.
const jekyllRobotsPath = "robots.txt"

// ConfigFeedStatus reports a Hugo or Zola site's feed settings from its config (ADR 0084). Other generators are not
// supported here; Astro has its own status (ADR 0083).
func ConfigFeedStatus(dir, branch, prefix, username, token string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	if err := st.snap.Ensure(configPaths...); err != nil {
		return failureReply(err)
	}
	gen := schema.DetectGenerator(st.snap.Main)
	out := wire.ConfigFeedStatus{Generator: gen}
	if gen != "hugo" && gen != "zola" && gen != "jekyll" {
		return &Reply{Value: encode(out)}
	}
	c, err := sitefeed.ReadConfig(st.snap.Main, gen)
	if err != nil {
		out.Problem = err.Error()
		return &Reply{Value: encode(out)}
	}
	out.Supported = true
	out.File = c.File
	out.Title, out.Description, out.DescriptionEditable = c.Title, c.Description, c.DescriptionEditable
	out.Editable = c.Editable
	out.FeedOn, out.FeedPath = c.FeedOn, c.FeedPath
	out.RobotsOn, out.RobotsEditable = c.RobotsOn, c.RobotsEditable
	out.SitemapOn, out.SitemapEditable = c.SitemapOn, c.SitemapEditable
	out.Limit, out.LimitEditable, out.LimitNote = c.Limit, c.LimitEditable, c.LimitNote
	if gen == "jekyll" {
		robots, err := sitefeed.ReadRobotsAt(st.snap.Main, jekyllRobotsPath)
		if err != nil {
			return failureReply(err)
		}
		out.RobotsOn, out.RobotsEditable = robots.Present, true
		if g, err := fs.ReadFile(st.snap.Main, "Gemfile"); err == nil && sitefeed.HasGemFeed(g) {
			out.Note = "The Gemfile lists jekyll-feed. Run bundle install to update Gemfile.lock."
		}
	}
	return &Reply{Value: encode(out)}
}

// ConfigFeedSave writes the desired feed settings into the site's config, in the site-files/feed draft.
func ConfigFeedSave(dir, branch, prefix, username, token, desiredJSON, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	if err := st.snap.Ensure(configPaths...); err != nil {
		return failureReply(err)
	}
	gen := schema.DetectGenerator(st.snap.Main)
	file, err := sitefeed.ConfigFile(st.snap.Main, gen)
	if err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	var in wire.ConfigFeedDesired
	if err := json.Unmarshal([]byte(desiredJSON), &in); err != nil {
		return failureReply(repo.ErrInvalid)
	}
	src, err := fs.ReadFile(st.snap.Main, file)
	if err != nil {
		return failureReply(err)
	}
	out, err := sitefeed.ApplyConfig(src, gen, file, sitefeed.Desired{
		Title: in.Title, Description: in.Description, FeedOn: in.FeedOn, RobotsOn: in.RobotsOn, SitemapOn: in.SitemapOn,
		Limit: in.Limit,
	})
	if err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	changes := []repo.Change{}
	if !bytes.Equal(out, src) {
		changes = append(changes, repo.Change{Path: file, Content: out})
	}
	if gen == "jekyll" {
		more, err := jekyllChanges(st, in)
		if err != nil {
			return failureReply(err)
		}
		changes = append(changes, more...)
	}
	if len(changes) == 0 {
		return &Reply{} // nothing to change: no draft, no error (ADR 0086)
	}
	hash, err := st.s.Save(SiteFeedDraft, changes, signature(name, email))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Draft: SiteFeedDraft, Value: hash.String()}
}

// jekyllChanges are the Gemfile line and the robots.txt file that a Jekyll save changes. A file the site wrote itself is
// left as it is (ADR 0083, ADR 0085).
func jekyllChanges(st readState, in wire.ConfigFeedDesired) ([]repo.Change, error) {
	var out []repo.Change
	if g, err := fs.ReadFile(st.snap.Main, "Gemfile"); err == nil {
		next, changed := sitefeed.GemfileFeed(g, in.FeedOn)
		if changed {
			out = append(out, repo.Change{Path: "Gemfile", Content: next})
		}
	}
	robots, err := sitefeed.ReadRobotsAt(st.snap.Main, jekyllRobotsPath)
	if err != nil {
		return nil, err
	}
	if (robots.Present && !robots.Owned) || robots.Present == in.RobotsOn {
		return out, nil
	}
	c, ok, err := sitefeed.Plan(robots, in.RobotsOn, jekyllRobotsPath, sitefeed.Robots)
	if err != nil {
		return nil, err
	}
	if ok {
		out = append(out, c)
	}
	return out, nil
}
