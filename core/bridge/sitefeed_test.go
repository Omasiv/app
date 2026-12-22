package bridge

import (
	"encoding/json"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

const feedSettings = `{"title":"My site","description":"Notes","url":"https://example.com/blog","collection":"posts","limit":20}`

func astroFiles() fstest.MapFS {
	return fstest.MapFS{
		"astro.config.mjs":       {Data: []byte("export default {};\n")},
		"omasiv.yml":             {Data: []byte(validateBridgeConfig)},
		"content/posts/hello.md": {Data: []byte("---\ntitle: Hello\nslug: hello\n---\nText.\n")},
	}
}

func feedStatus(t *testing.T, dir string) wire.SiteFeedStatus {
	t.Helper()
	var st wire.SiteFeedStatus
	mustValue(t, SiteFeedStatus(dir, "main", "omasiv", "", ""), &st)
	return st
}

func TestSiteFeedIsWrittenToADraftAndPublished(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, astroFiles())
	dir := cloneFor(t, url)

	st := feedStatus(t, dir)
	if st.Generator != "astro" || !st.Supported || st.Feed.Present || st.Robots.Present || len(st.Collections) != 1 {
		t.Fatalf("before = %+v", st)
	}

	r := SiteFeedSave(dir, "main", "omasiv", "", "", feedSettings, writeName, writeEmail)
	if r.Code != "" || r.Draft != SiteFeedDraft {
		t.Fatalf("save: code %q draft %q (%s)", r.Code, r.Draft, r.Message)
	}
	if p := Publish(dir, "main", "omasiv", "", "", "", "", SiteFeedDraft, "Add the site feed", "", "", writeName, writeEmail); p.Code != "" {
		t.Fatalf("publish: %s (%s)", p.Code, p.Message)
	}

	st = feedStatus(t, cloneFor(t, url))
	if !st.Feed.Owned || !st.Robots.Owned {
		t.Fatalf("after publish: feed %+v robots %+v", st.Feed, st.Robots)
	}
	var want wire.SiteFeedSettings
	if err := json.Unmarshal([]byte(feedSettings), &want); err != nil || st.Settings != want {
		t.Fatalf("settings = %+v, want %+v", st.Settings, want)
	}
}

func TestSiteFeedRefusesBadSettingsAndNonAstroSites(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, astroFiles()))
	if r := SiteFeedSave(dir, "main", "omasiv", "", "", `{"title":"","url":"https://e.com","collection":"posts","limit":5}`, writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("empty title: code %q, want invalid", r.Code)
	}

	hugo := fstest.MapFS{"hugo.toml": {Data: []byte("baseURL = 'https://e.com'\n")}, "omasiv.yml": {Data: []byte(validateBridgeConfig)}, "content/posts/hello.md": {Data: []byte("---\ntitle: Hello\nslug: hello\n---\nText.\n")}}
	hdir := cloneFor(t, readSite(t, testgit.New(t), hugo))
	if r := SiteFeedSave(hdir, "main", "omasiv", "", "", feedSettings, writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("hugo site: code %q, want invalid", r.Code)
	}
	if st := feedStatus(t, hdir); st.Supported || st.Generator != "hugo" {
		t.Fatalf("hugo status = %+v", st)
	}
}

func TestSiteFeedRefusesToReplaceTheSitesOwnFeed(t *testing.T) {
	srv := testgit.New(t)
	files := astroFiles()
	files["src/pages/rss.xml.js"] = &fstest.MapFile{Data: []byte("export const GET = () => new Response('mine');\n")}
	dir := cloneFor(t, readSite(t, srv, files))
	if r := SiteFeedSave(dir, "main", "omasiv", "", "", feedSettings, writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("own feed: code %q, want invalid", r.Code)
	}
}

func TestSiteFeedReportsAndKeepsAFeedTheSiteMadeItsOwnWay(t *testing.T) {
	srv := testgit.New(t)
	files := astroFiles()
	files["src/pages/rss.xml.ts"] = &fstest.MapFile{Data: []byte("export const GET = () => rss({});\n")}
	dir := cloneFor(t, readSite(t, srv, files))
	st := feedStatus(t, dir)
	if st.Own != "src/pages/rss.xml.ts" || st.OwnAddress != "/rss.xml" || st.Feed.Present {
		t.Fatalf("status = own %q at %q, app feed present %v", st.Own, st.OwnAddress, st.Feed.Present)
	}
	if r := SiteFeedSave(dir, "main", "omasiv", "", "", feedSettings, writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("a second feed beside the site's own: code %q, want invalid", r.Code)
	}
	var drafts []wire.Draft
	mustValue(t, Drafts(dir, "main", "omasiv", "", ""), &drafts)
	if len(drafts) != 0 {
		t.Fatalf("a refused save made a draft: %+v", drafts)
	}
}
