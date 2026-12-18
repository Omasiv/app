package sitefeed

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

var elevSettings = Settings{Title: "My site", Description: "Notes", URL: "https://example.com/blog", Collection: "posts", Limit: 20}

func TestEleventyInputIsTheLiteralOrTheDefault(t *testing.T) {
	cases := map[string]struct {
		files fstest.MapFS
		want  string
		err   error
	}{
		"literal":  {fstest.MapFS{".eleventy.js": {Data: []byte("module.exports = function (c) { return { dir: { input: \"src\", output: \"_site\" } }; };")}}, "src", nil},
		"default":  {fstest.MapFS{".eleventy.js": {Data: []byte("module.exports = function () { return {}; };")}}, ".", nil},
		"computed": {fstest.MapFS{".eleventy.js": {Data: []byte("const input = 'x'; module.exports = { dir: { input } };")}}, "", ErrComputedInput},
		"outside":  {fstest.MapFS{".eleventy.js": {Data: []byte("module.exports = { dir: { input: '../up' } };")}}, "", nil},
	}
	for name, c := range cases {
		got, err := EleventyInput(c.files)
		if c.err != nil && !errors.Is(err, c.err) {
			t.Errorf("%s: err = %v, want %v", name, err, c.err)
		}
		if c.err == nil && name == "outside" && err == nil {
			t.Errorf("%s: no error for a folder outside the site (got %q)", name, got)
		}
		if c.err == nil && name != "outside" && (err != nil || got != c.want) {
			t.Errorf("%s: got %q, %v; want %q", name, got, err, c.want)
		}
	}
}

// TestEleventyTemplatesParse checks the three templates are valid JavaScript. They are not built with Eleventy here.
func TestEleventyTemplatesParse(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	feed, _ := EleventyFeed(elevSettings)
	sitemap, _ := EleventySitemap(elevSettings)
	for name, body := range map[string][]byte{"feed": feed, "sitemap": sitemap, "robots": EleventyRobots()} {
		p := filepath.Join(t.TempDir(), name+".11ty.cjs")
		if err := os.WriteFile(p, body, 0o600); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command(node, "--check", p).CombinedOutput(); err != nil {
			t.Fatalf("%s: node --check: %v\n%s", name, err, out)
		}
	}
}

func TestEleventyFilesAreOwnedWhileUnedited(t *testing.T) {
	feed, _ := EleventyFeed(elevSettings)
	sm, _ := EleventySitemap(elevSettings)
	site := fstest.MapFS{
		"feed.11ty.cjs":    {Data: feed},
		"sitemap.11ty.cjs": {Data: sm},
		"robots.11ty.cjs":  {Data: EleventyRobots()},
	}
	f, err := ReadEleventyFeed(site, "feed.11ty.cjs")
	if err != nil || !f.Owned || f.Settings != elevSettings {
		t.Fatalf("feed = %+v, %v", f, err)
	}
	s, err := ReadEleventySitemap(site, "sitemap.11ty.cjs")
	if err != nil || !s.Owned {
		t.Fatalf("sitemap = %+v, %v", s, err)
	}
	r, err := ReadEleventyRobots(site, "robots.11ty.cjs")
	if err != nil || !r.Owned {
		t.Fatalf("robots = %+v, %v", r, err)
	}

	site["feed.11ty.cjs"] = &fstest.MapFile{Data: []byte(strings.Replace(string(feed), "const escape", "// hand\nconst escape", 1))}
	f, err = ReadEleventyFeed(site, "feed.11ty.cjs")
	if err != nil || !f.Present || f.Owned {
		t.Fatalf("edited feed = %+v, %v; want the site's own", f, err)
	}
}

func TestEleventyFeedShowsItemsOfTheFolder(t *testing.T) {
	feed, _ := EleventyFeed(elevSettings)
	body := string(feed)
	for _, want := range []string{"item.inputPath.includes('/' + settings.collection + '/')", "new URL(item.url, site)", "permalink: '/feed.xml'"} {
		if !strings.Contains(body, want) {
			t.Errorf("feed lacks %q", want)
		}
	}
}

func TestGemfileFeedLineIsAddedAndRemoved(t *testing.T) {
	gem := []byte("source \"https://rubygems.org\"\ngem \"jekyll\"\n")
	added, changed := GemfileFeed(gem, true)
	if !changed || !HasGemFeed(added) || !strings.Contains(string(added), "gem \"jekyll\"") {
		t.Fatalf("add: changed %v:\n%s", changed, added)
	}
	removed, changed := GemfileFeed(added, false)
	if !changed || HasGemFeed(removed) || !strings.Contains(string(removed), "gem \"jekyll\"") {
		t.Fatalf("remove: changed %v:\n%s", changed, removed)
	}
	if _, changed := GemfileFeed([]byte("gem \"github-pages\"\n"), true); changed {
		t.Fatal("a github-pages Gemfile was changed")
	}
}
