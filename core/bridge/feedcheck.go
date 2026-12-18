package bridge

import (
	"context"
	"net/http"

	"github.com/Omasiv/app/core/feedcheck"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/sitefeed"
	"github.com/Omasiv/app/core/wire"
)

// feedCheckHTTP is the client for the live check. Nil uses the default. Tests set it to reach a test server.
var feedCheckHTTP = func() *http.Client { return nil }

// FeedLiveCheck fetches the site's deployed feed at address and reports what it finds (ADR 0093). The feed path and the
// expected title and limit come from the site's config where the generator has one.
func FeedLiveCheck(dir, branch, prefix, username, token, address string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	gen := schema.DetectGenerator(st.snap.Main)
	var path string
	var want feedcheck.Expect
	switch gen {
	case "hugo", "zola", "jekyll":
		if err := st.snap.Ensure(configPaths...); err != nil {
			return failureReply(err)
		}
		c, err := sitefeed.ReadConfig(st.snap.Main, gen)
		if err != nil {
			path = map[string]string{"hugo": "/index.xml", "zola": "/atom.xml", "jekyll": "/feed.xml"}[gen]
			break
		}
		path = c.FeedPath
		want = feedcheck.Expect{Title: c.Title, Limit: c.Limit}
	case "astro":
		path = "/rss.xml"
	case "eleventy":
		path = "/feed.xml"
	default:
		return &Reply{Value: encode(wire.FeedLiveCheck{State: feedcheck.Neutral, Message: "This generator has no feed the app checks."})}
	}
	r := feedcheck.Check(context.Background(), feedCheckHTTP(), address, path, want)
	return &Reply{Value: encode(wire.FeedLiveCheck{State: r.State, URL: r.URL, Title: r.Title, Items: r.Items, Message: r.Message})}
}
