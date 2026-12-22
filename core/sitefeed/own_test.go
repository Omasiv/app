package sitefeed

import (
	"testing"
	"testing/fstest"
)

func none(...string) error { return nil }

func TestOwnFeedFindsTheSitesFeedBesideTheApps(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files fstest.MapFS
		want  string
	}{
		{"a TypeScript page", fstest.MapFS{"src/pages/rss.xml.ts": {}, "src/pages/index.astro": {}}, "src/pages/rss.xml.ts"},
		{"a folder page", fstest.MapFS{"src/pages/feed.xml/index.js": {}}, "src/pages/feed.xml/index.js"},
		{"the app's own file", fstest.MapFS{FeedPath: {}}, ""},
		{"no pages", fstest.MapFS{"README.md": {}}, ""},
		{"too deep", fstest.MapFS{"src/pages/a/b/c/rss.xml.js": {}}, ""},
	} {
		got, err := OwnFeed(tc.files, none, false, FeedPath)
		if err != nil || got != tc.want {
			t.Errorf("%s: OwnFeed = %q, %v; want %q", tc.name, got, err, tc.want)
		}
	}
}

func TestOwnFeedOfEleventyNeedsAnXMLTemplateOrThePlugin(t *testing.T) {
	page := fstest.MapFS{"src/feed.njk": {Data: []byte("---\npermalink: /about/\n---\n")}}
	if got, _ := OwnFeed(page, none, true, "src/omasiv-feed.11ty.js"); got != "" {
		t.Fatalf("a template that writes HTML is not a feed: %q", got)
	}
	xml := fstest.MapFS{"src/feed.njk": {Data: []byte("---\npermalink: /feed.xml\n---\n")}}
	if got, _ := OwnFeed(xml, none, true, "src/omasiv-feed.11ty.js"); got != "src/feed.njk" {
		t.Fatalf("OwnFeed = %q", got)
	}
	plugin := fstest.MapFS{"package.json": {Data: []byte(`{"dependencies":{"@11ty/eleventy-plugin-rss":"2"}}`)}}
	if got, _ := OwnFeed(plugin, none, true, "src/omasiv-feed.11ty.js"); got != EleventyPlugin {
		t.Fatalf("OwnFeed = %q", got)
	}
}

func TestAstroRouteIsTheAddressThePageServes(t *testing.T) {
	for in, want := range map[string]string{
		"src/pages/rss.xml.ts":        "/rss.xml",
		"src/pages/feed.xml/index.js": "/feed.xml",
		"src/pages/blog/rss.xml.mjs":  "/blog/rss.xml",
		"site/feed.njk":               "",
	} {
		if got := AstroRoute(in); got != want {
			t.Errorf("AstroRoute(%q) = %q, want %q", in, got, want)
		}
	}
}
