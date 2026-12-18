package bridge

import (
	"encoding/json"
	"io/fs"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/sitefeed"
	"github.com/Omasiv/app/core/wire"
)

// configPaths are the config files a Hugo or Zola site may have, which the snapshot must fetch before they are read.
var configPaths = []string{"hugo.toml", "config.toml"}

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
	if gen != "hugo" && gen != "zola" {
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
	out.FeedOn, out.FeedPath = c.FeedOn, c.FeedPath
	out.RobotsOn, out.RobotsEditable = c.RobotsOn, c.RobotsEditable
	out.SitemapOn, out.SitemapEditable = c.SitemapOn, c.SitemapEditable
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
	})
	if err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	hash, err := st.s.Save(SiteFeedDraft, []repo.Change{{Path: file, Content: out}}, signature(name, email))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Draft: SiteFeedDraft, Value: hash.String()}
}
