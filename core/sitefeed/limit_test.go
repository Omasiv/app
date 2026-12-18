package sitefeed

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"
)

// limitWant is the save that changes only the limit: every other setting stays as it is.
func limitWant(c Config, n int) Desired {
	return Desired{Title: c.Title, Description: c.Description, FeedOn: c.FeedOn, RobotsOn: c.RobotsOn,
		SitemapOn: c.SitemapOn, Limit: n}
}

func readLimit(t *testing.T, site fstest.MapFS, gen string) Config {
	t.Helper()
	c, err := ReadConfig(site, gen)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestHugoRssLimitIsReadAndEditedKeepingOtherLines(t *testing.T) {
	src := []byte("baseURL = 'https://e.example/'\n# keep me\ntitle = 'Site'\nrssLimit = 10\n")
	site := fstest.MapFS{"hugo.toml": {Data: src}}
	c := readLimit(t, site, "hugo")
	if c.Limit != 10 || !c.LimitEditable {
		t.Fatalf("read: limit %d editable %v", c.Limit, c.LimitEditable)
	}
	out, err := ApplyConfig(src, "hugo", "hugo.toml", limitWant(c, 25))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "rssLimit = 25") || !strings.Contains(string(out), "# keep me") {
		t.Fatalf("out:\n%s", out)
	}
}

func TestHugoNestedLimitIsReadOnlyWithAReason(t *testing.T) {
	src := []byte("baseURL = 'https://e.example/'\n\n[services]\n  [services.rss]\n    limit = 15\n")
	site := fstest.MapFS{"hugo.toml": {Data: src}}
	c := readLimit(t, site, "hugo")
	if c.Limit != 15 || c.LimitEditable || !strings.Contains(c.LimitNote, "services.rss.limit") {
		t.Fatalf("nested: %+v", c)
	}
	if _, err := ApplyConfig(src, "hugo", "hugo.toml", limitWant(c, 20)); !errors.Is(err, ErrNotOffered) {
		t.Fatalf("change to a nested limit: %v", err)
	}
}

func TestHugoWithNoLimitSaysSo(t *testing.T) {
	site := fstest.MapFS{"hugo.toml": {Data: []byte("baseURL = 'https://e.example/'\n")}}
	c := readLimit(t, site, "hugo")
	if c.Limit != 0 || c.LimitEditable || c.LimitNote == "" {
		t.Fatalf("no limit: %+v", c)
	}
}

func TestJekyllPostsLimitIsEditedInItsFeedSection(t *testing.T) {
	src := []byte("title: Site\n# the feed\nfeed:\n  path: feed.xml\n  posts_limit: 10\n")
	site := fstest.MapFS{"_config.yml": {Data: src}}
	c := readLimit(t, site, "jekyll")
	if c.Limit != 10 || !c.LimitEditable {
		t.Fatalf("read: %+v", c)
	}
	out, err := ApplyConfig(src, "jekyll", "_config.yml", limitWant(c, 30))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "posts_limit: 30") || !strings.Contains(string(out), "# the feed") ||
		!strings.Contains(string(out), "path: feed.xml") {
		t.Fatalf("out:\n%s", out)
	}
}

func TestJekyllWithoutAFeedSectionGetsOne(t *testing.T) {
	src := []byte("title: Site\n")
	site := fstest.MapFS{"_config.yml": {Data: src}}
	c := readLimit(t, site, "jekyll")
	out, err := ApplyConfig(src, "jekyll", "_config.yml", limitWant(c, 12))
	if err != nil {
		t.Fatal(err)
	}
	if got := readLimit(t, fstest.MapFS{"_config.yml": {Data: out}}, "jekyll"); got.Limit != 12 {
		t.Fatalf("limit after adding the section = %d\n%s", got.Limit, out)
	}
}

func TestLimitOutOfRangeAndUnchangedAreHandled(t *testing.T) {
	src := []byte("feed:\n  posts_limit: 10\n")
	c := readLimit(t, fstest.MapFS{"_config.yml": {Data: src}}, "jekyll")
	for _, n := range []int{-1, 101} {
		if _, err := ApplyConfig(src, "jekyll", "_config.yml", limitWant(c, n)); err == nil {
			t.Errorf("limit %d was accepted", n)
		}
	}
	out, err := ApplyConfig(src, "jekyll", "_config.yml", limitWant(c, 10))
	if err != nil || string(out) != string(src) {
		t.Fatalf("unchanged limit changed the file: %v\n%s", err, out)
	}
}
