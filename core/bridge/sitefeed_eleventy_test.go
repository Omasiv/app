package bridge

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

const elevSettingsJSON = `{"title":"My site","description":"Notes","url":"https://example.com/blog","collection":"posts","limit":20,"robots":true,"sitemap":true}`

func elevFiles() fstest.MapFS {
	return fstest.MapFS{
		".eleventy.js":   {Data: []byte("module.exports = function () { return { dir: { input: '.' } }; };\n")},
		"omasiv.yml":     {Data: []byte(validateBridgeConfig)},
		"posts/hello.md": {Data: []byte("---\ntitle: Hello\nslug: hello\n---\nText.\n")},
	}
}

func elevStatus(t *testing.T, dir string) wire.SiteFeedStatus {
	t.Helper()
	var st wire.SiteFeedStatus
	mustValue(t, SiteFeedStatus(dir, "main", "omasiv", "", ""), &st)
	return st
}

func TestEleventyFeedSitemapAndRobotsAreSavedPublishedAndReadBack(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, elevFiles())
	dir := cloneFor(t, url)

	st := elevStatus(t, dir)
	if st.Generator != "eleventy" || !st.Supported || st.Input != "." || st.Feed.Present {
		t.Fatalf("before = %+v", st)
	}

	r := SiteFeedSave(dir, "main", "omasiv", "", "", elevSettingsJSON, writeName, writeEmail)
	if r.Code != "" || r.Draft != SiteFeedDraft {
		t.Fatalf("save: code %q draft %q (%s)", r.Code, r.Draft, r.Message)
	}
	if p := Publish(dir, "main", "omasiv", "", "", "", "", SiteFeedDraft, "Add the feed", "", "", writeName, writeEmail); p.Code != "" {
		t.Fatalf("publish: %s (%s)", p.Code, p.Message)
	}

	after := elevStatus(t, cloneFor(t, url))
	if !after.Feed.Owned || !after.Sitemap.Owned || !after.Robots.Owned {
		t.Fatalf("after publish: feed %+v sitemap %+v robots %+v", after.Feed, after.Sitemap, after.Robots)
	}
	var want wire.SiteFeedSettings
	if err := json.Unmarshal([]byte(elevSettingsJSON), &want); err != nil || after.Settings != want {
		t.Fatalf("settings = %+v, want %+v", after.Settings, want)
	}
}

func TestEleventyLeavesASitesOwnSitemapAndRefusesItsOwnFeed(t *testing.T) {
	srv := testgit.New(t)
	files := elevFiles()
	files["sitemap.11ty.cjs"] = &fstest.MapFile{Data: []byte("module.exports = class { render() { return 'mine'; } };\n")}
	dir := cloneFor(t, readSite(t, srv, files))
	// The sitemap is the site's own, so the save writes the feed and leaves the sitemap alone.
	if r := SiteFeedSave(dir, "main", "omasiv", "", "", elevSettingsJSON, writeName, writeEmail); r.Code != "" {
		t.Fatalf("save with the site's own sitemap: code %q (%s)", r.Code, r.Message)
	}

	files2 := elevFiles()
	files2["feed.11ty.cjs"] = &fstest.MapFile{Data: []byte("module.exports = class { render() { return 'mine'; } };\n")}
	dir2 := cloneFor(t, readSite(t, testgit.New(t), files2))
	if r := SiteFeedSave(dir2, "main", "omasiv", "", "", elevSettingsJSON, writeName, writeEmail); r.Code != "invalid" || !strings.Contains(r.Message, "own feed") {
		t.Fatalf("site's own feed: code %q (%s), want invalid", r.Code, r.Message)
	}
}

func TestEleventyRefusesAComputedInputFolder(t *testing.T) {
	files := elevFiles()
	files[".eleventy.js"] = &fstest.MapFile{Data: []byte("const input = 'x'; module.exports = { dir: { input } };\n")}
	dir := cloneFor(t, readSite(t, testgit.New(t), files))
	if st := elevStatus(t, dir); st.Problem == "" || st.Supported {
		t.Fatalf("computed input: %+v", st)
	}
	if r := SiteFeedSave(dir, "main", "omasiv", "", "", elevSettingsJSON, writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("computed input save: code %q, want invalid", r.Code)
	}
}
