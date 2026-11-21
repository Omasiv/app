// Package explore finds things to follow: curated OPML lists fetched at runtime and a directory
// of Standard.site publications from an atproto relay (ADR 0043). Pure Go; the caller passes the
// HTTP client and the cache directory.
package explore

import (
	"strings"

	"github.com/webxsid/pressroom/core/reader"
)

// Source is one curated list of feeds.
type Source struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Group       string `json:"group"`
	URL         string `json:"url"`
	License     string `json:"license,omitempty"`
	// Feeds: a list that is built in, with nothing to fetch. URL is empty then.
	Feeds []reader.Source `json:"-"`
}

const plenary = "https://raw.githubusercontent.com/plenaryapp/awesome-rss-feeds/master/recommended/with_category/"

var topics = []string{
	"Android Development", "Android", "Animal & Wildlife", "Apple", "Architecture", "Beauty", "Books",
	"Business & Economy", "Cars", "Chess", "Cricket", "Cryptocurrency", "Cyber security", "DIY",
	"Environment", "Fashion", "Food", "Football", "Funny", "Gaming", "History", "Interior design",
	"Memes", "Movies", "Music", "Nature", "News", "Personal finance", "Photography", "Programming",
	"Science", "Space", "Sports", "Startups", "Tech", "Television", "Tennis", "Travel", "UI - UX",
	"Web Development", "iOS Development",
}

// hnFeeds are Hacker News's own views, as RSS from hnrss.org.
func hnFeeds() []reader.Source {
	views := []struct{ path, title string }{
		{"frontpage", "Front page"},
		{"newest", "Newest"},
		{"best", "Best"},
		{"ask", "Ask HN"},
		{"show", "Show HN"},
		{"jobs", "Jobs"},
	}
	out := make([]reader.Source, 0, len(views))
	for _, v := range views {
		u := "https://hnrss.org/" + v.path
		out = append(out, reader.Source{
			ID: reader.SourceID(reader.KindFeed, u), Kind: reader.KindFeed, URL: u,
			Title: "Hacker News: " + v.title, SiteURL: "https://news.ycombinator.com",
			Folder: "Hacker News",
		})
	}
	return out
}

// Sources lists the curated sources: Kagi Small Web first, then Hacker News, then the topic lists.
func Sources() []Source {
	out := []Source{{
		ID: "kagi-small-web", Title: "Small Web", Group: "Small web",
		Description: "Personal and independent blogs, picked by Kagi.",
		URL:         "https://kagi.com/smallweb/opml",
	}}
	out = append(out, Source{
		ID: "hacker-news", Title: "Hacker News", Group: "Hacker News",
		Description: "Front page, newest, best, Ask HN, Show HN and jobs, as feeds.",
		Feeds:       hnFeeds(),
	})
	for _, t := range topics {
		out = append(out, Source{
			ID: topicID(t), Title: t, Group: "Topics", License: "CC0",
			Description: "Feeds about " + strings.ToLower(t) + ", from awesome-rss-feeds.",
			URL:         plenary + strings.ReplaceAll(escape(t), "+", "%20") + ".opml",
		})
	}
	return out
}

// Find returns the source with that id.
func Find(id string) (Source, bool) {
	for _, s := range Sources() {
		if s.ID == id {
			return s, true
		}
	}
	return Source{}, false
}

func topicID(t string) string {
	r := strings.NewReplacer(" & ", "-", " - ", "-", " ", "-")
	return "topic-" + strings.ToLower(r.Replace(t))
}

func escape(s string) string {
	r := strings.NewReplacer("&", "%26", " ", "+")
	return r.Replace(s)
}
