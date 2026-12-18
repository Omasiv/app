package sitefeed

import (
	"strings"
	"testing"
	"testing/fstest"
)

const hugoToml = `baseURL = 'https://example.org/'
title = 'Fixture'
# keep this comment
disableKinds = ['taxonomy', 'RSS']
enableRobotsTXT = true

[params]
  author = "Me"
`

const zolaToml = `base_url = "https://example.com"
title = "Fixture"
description = "A site"
generate_feeds = true

[[taxonomies]]
name = "tags"
`

func TestReadsHugo(t *testing.T) {
	c, err := ReadConfig(fstest.MapFS{"hugo.toml": {Data: []byte(hugoToml)}}, "hugo")
	if err != nil {
		t.Fatal(err)
	}
	if c.File != "hugo.toml" || c.Title != "Fixture" || c.FeedOn || !c.SitemapOn || !c.RobotsOn ||
		c.FeedPath != "/index.xml" || c.DescriptionEditable {
		t.Fatalf("hugo = %+v", c)
	}
}

func TestReadsZola(t *testing.T) {
	c, err := ReadConfig(fstest.MapFS{"config.toml": {Data: []byte(zolaToml)}}, "zola")
	if err != nil {
		t.Fatal(err)
	}
	if !c.FeedOn || c.Description != "A site" || !c.DescriptionEditable || c.RobotsEditable || !c.RobotsOn ||
		c.FeedPath != "/atom.xml" {
		t.Fatalf("zola = %+v", c)
	}
}

func TestTurningHugoFeedOnAndRobotsOnKeepsOtherLines(t *testing.T) {
	c, _ := parseConfig([]byte(hugoToml), "hugo", "hugo.toml")
	want := Desired{Title: "Fixture", FeedOn: true, RobotsOn: false, SitemapOn: false}
	out, err := ApplyConfig([]byte(hugoToml), "hugo", "hugo.toml", want)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := parseConfig(out, "hugo", "hugo.toml")
	if got.FeedOn != true || got.SitemapOn != false || got.RobotsOn != false {
		t.Fatalf("after = %+v (before %+v)", got, c)
	}
	// Only the changed keys' lines changed: the comment, the params table and the other kinds are untouched.
	for _, keep := range []string{"# keep this comment", "[params]", `author = "Me"`, "taxonomy"} {
		if !strings.Contains(string(out), keep) {
			t.Errorf("lost %q:\n%s", keep, out)
		}
	}
}

func TestZolaFeedOffAndTitleChange(t *testing.T) {
	want := Desired{Title: "New", Description: "A new site", FeedOn: false, RobotsOn: true, SitemapOn: true}
	out, err := ApplyConfig([]byte(zolaToml), "zola", "config.toml", want)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := parseConfig(out, "zola", "config.toml")
	if got.Title != "New" || got.Description != "A new site" || got.FeedOn {
		t.Fatalf("after = %+v", got)
	}
	if !strings.Contains(string(out), "[[taxonomies]]") {
		t.Fatalf("lost the taxonomies table:\n%s", out)
	}
}

func TestChangesToSettingsTheGeneratorDoesNotOfferAreRefused(t *testing.T) {
	if _, err := ApplyConfig([]byte(zolaToml), "zola", "config.toml", Desired{Title: "Fixture", Description: "A site", FeedOn: true, RobotsOn: false, SitemapOn: true}); err == nil {
		t.Fatal("zola robots change: no error")
	}
	if _, err := ApplyConfig([]byte(zolaToml), "zola", "config.toml", Desired{Title: "Fixture", Description: "A site", FeedOn: true, RobotsOn: true, SitemapOn: false}); err == nil {
		t.Fatal("zola sitemap change: no error")
	}
}

func TestBrokenConfigIsRefused(t *testing.T) {
	if _, err := ReadConfig(fstest.MapFS{"config.toml": {Data: []byte("title = \n")}}, "zola"); err == nil {
		t.Fatal("broken config: no error")
	}
}

func TestNoConfigIsRefused(t *testing.T) {
	if _, err := ReadConfig(fstest.MapFS{}, "hugo"); err != ErrNoConfig {
		t.Fatalf("no config = %v", err)
	}
}

const jekyllYml = `title: Fixture
description: A blog
# keep this comment
plugins:
  - jekyll-seo-tag
collections:
  recipes:
    output: true
`

func TestReadsJekyll(t *testing.T) {
	c, err := ReadConfig(fstest.MapFS{"_config.yml": {Data: []byte(jekyllYml)}}, "jekyll")
	if err != nil {
		t.Fatal(err)
	}
	if c.File != "_config.yml" || c.Title != "Fixture" || c.Description != "A blog" || c.FeedOn || c.SitemapOn || c.FeedPath != "/feed.xml" {
		t.Fatalf("jekyll = %+v", c)
	}
}

func TestJekyllPluginsAndTitleChangeKeepOtherLines(t *testing.T) {
	want := Desired{Title: "New", Description: "A blog", FeedOn: true, SitemapOn: true}
	out, err := ApplyConfig([]byte(jekyllYml), "jekyll", "_config.yml", want)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := parseConfig(out, "jekyll", "_config.yml")
	if got.Title != "New" || !got.FeedOn || !got.SitemapOn {
		t.Fatalf("after = %+v", got)
	}
	for _, keep := range []string{"# keep this comment", "jekyll-seo-tag", "recipes:", "output: true"} {
		if !strings.Contains(string(out), keep) {
			t.Errorf("lost %q:\n%s", keep, out)
		}
	}
}
