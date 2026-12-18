package sitefeed

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

var good = Settings{Title: "My site", Description: "Notes", URL: "https://example.com/blog", Collection: "posts", Limit: 20}

func TestValidateRefusesBadSettings(t *testing.T) {
	cols := []string{"posts"}
	cases := map[string]func(s *Settings){
		"no title":       func(s *Settings) { s.Title = " " },
		"relative url":   func(s *Settings) { s.URL = "/blog" },
		"ftp url":        func(s *Settings) { s.URL = "ftp://example.com" },
		"unknown coll":   func(s *Settings) { s.Collection = "notes" },
		"zero limit":     func(s *Settings) { s.Limit = 0 },
		"limit over 100": func(s *Settings) { s.Limit = 101 },
	}
	for name, change := range cases {
		s := good
		change(&s)
		if err := s.Validate(cols); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if err := good.Validate(cols); err != nil {
		t.Fatalf("good settings: %v", err)
	}
}

func TestFeedIsTheAppsOwnOnlyWhileUnedited(t *testing.T) {
	body, err := Feed(good)
	if err != nil {
		t.Fatal(err)
	}
	site := fstest.MapFS{FeedPath: {Data: body}}
	f, err := ReadFeed(site)
	if err != nil || !f.Present || !f.Owned || f.Settings != good {
		t.Fatalf("written feed = %+v, %v", f, err)
	}

	edited := strings.Replace(string(body), "const escape", "// hand edit\nconst escape", 1)
	site[FeedPath] = &fstest.MapFile{Data: []byte(edited)}
	f, err = ReadFeed(site)
	if err != nil || !f.Present || f.Owned {
		t.Fatalf("edited feed = %+v, %v; want present and the site's own", f, err)
	}
}

func TestSitesOwnFeedIsReportedNotOwned(t *testing.T) {
	site := fstest.MapFS{FeedPath: {Data: []byte("export const GET = () => new Response('mine');\n")}}
	f, err := ReadFeed(site)
	if err != nil || !f.Present || f.Owned || f.FirstLine != "export const GET = () => new Response('mine');" {
		t.Fatalf("site's feed = %+v, %v", f, err)
	}
	f, err = ReadFeed(fstest.MapFS{})
	if err != nil || f.Present {
		t.Fatalf("no feed = %+v, %v", f, err)
	}
}

func TestRobotsIsOwnedWhenUnedited(t *testing.T) {
	f, err := ReadRobots(fstest.MapFS{RobotsPath: {Data: Robots()}})
	if err != nil || !f.Present || !f.Owned {
		t.Fatalf("robots = %+v, %v", f, err)
	}
	f, err = ReadRobots(fstest.MapFS{RobotsPath: {Data: []byte("User-agent: *\nDisallow: /\n")}})
	if err != nil || !f.Present || f.Owned {
		t.Fatalf("site's robots = %+v, %v", f, err)
	}
}

// TestFeedParses checks the written feed is valid JavaScript. It is not built with Astro here.
func TestFeedParses(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	body, err := Feed(good)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "rss.mjs")
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(node, "--check", path).CombinedOutput(); err != nil {
		t.Fatalf("node --check: %v\n%s", err, out)
	}
}
