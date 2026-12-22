package bridge

import (
	"encoding/json"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

const jekyllSite = "title: Fixture\ndescription: A blog\nplugins:\n  - jekyll-seo-tag\n"

func jekyllFiles() fstest.MapFS {
	return fstest.MapFS{
		"_config.yml":                {Data: []byte(jekyllSite)},
		"Gemfile":                    {Data: []byte("source \"https://rubygems.org\"\ngem \"jekyll\"\n")},
		"omasiv.yml":                 {Data: []byte(validateBridgeConfig)},
		"_posts/2026-01-01-hello.md": {Data: []byte("---\ntitle: Hello\nslug: hello\n---\nText.\n")},
	}
}

func jekyllStatus(t *testing.T, dir string) wire.ConfigFeedStatus {
	t.Helper()
	var st wire.ConfigFeedStatus
	mustValue(t, ConfigFeedStatus(dir, "main", "omasiv", "", ""), &st)
	return st
}

func TestJekyllFeedSitemapAndRobotsAreSavedAndPublished(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, jekyllFiles())
	dir := cloneFor(t, url)

	st := jekyllStatus(t, dir)
	if st.Generator != "jekyll" || !st.Supported || st.File != "_config.yml" || st.FeedOn || st.RobotsOn {
		t.Fatalf("before = %+v", st)
	}

	want := wire.ConfigFeedDesired{Title: "Fixture", Description: "A blog", FeedOn: true, RobotsOn: true, SitemapOn: true}
	b, _ := json.Marshal(want)
	if r := ConfigFeedSave(dir, "main", "omasiv", "", "", string(b), writeName, writeEmail); r.Code != "" || r.Draft != SiteFeedDraft {
		t.Fatalf("save: code %q draft %q (%s)", r.Code, r.Draft, r.Message)
	}
	if p := Publish(dir, "main", "omasiv", "", "", "", "", SiteFeedDraft, "Turn on the feed", "", "", writeName, writeEmail); p.Code != "" {
		t.Fatalf("publish: %s (%s)", p.Code, p.Message)
	}

	after := jekyllStatus(t, cloneFor(t, url))
	if !after.FeedOn || !after.SitemapOn || !after.RobotsOn {
		t.Fatalf("after publish = %+v", after)
	}
	if after.Note == "" {
		t.Fatal("no bundle install note after the jekyll-feed Gemfile line was added")
	}
}
