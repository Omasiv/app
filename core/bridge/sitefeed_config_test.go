package bridge

import (
	"encoding/json"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

const hugoSite = "title = 'Fixture'\ndisableKinds = ['taxonomy']\nenableRobotsTXT = false\n"

func hugoFiles() fstest.MapFS {
	return fstest.MapFS{
		"hugo.toml":              {Data: []byte(hugoSite)},
		"omasiv.yml":             {Data: []byte(validateBridgeConfig)},
		"content/posts/hello.md": {Data: []byte("---\ntitle: Hello\nslug: hello\n---\nText.\n")},
	}
}

func configStatus(t *testing.T, dir string) wire.ConfigFeedStatus {
	t.Helper()
	var st wire.ConfigFeedStatus
	mustValue(t, ConfigFeedStatus(dir, "main", "omasiv", "", ""), &st)
	return st
}

func TestHugoFeedSettingsAreReadSavedAndPublished(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, hugoFiles())
	dir := cloneFor(t, url)

	st := configStatus(t, dir)
	if st.Generator != "hugo" || !st.Supported || st.File != "hugo.toml" || !st.FeedOn || st.RobotsOn || st.Title != "Fixture" {
		t.Fatalf("before = %+v", st)
	}

	want := wire.ConfigFeedDesired{Title: "My site", FeedOn: false, RobotsOn: true, SitemapOn: true}
	b, _ := json.Marshal(want)
	r := ConfigFeedSave(dir, "main", "omasiv", "", "", string(b), writeName, writeEmail)
	if r.Code != "" || r.Draft != SiteFeedDraft {
		t.Fatalf("save: code %q draft %q (%s)", r.Code, r.Draft, r.Message)
	}
	if p := Publish(dir, "main", "omasiv", "", "", SiteFeedDraft, "Turn the feed off", "", "", writeName, writeEmail); p.Code != "" {
		t.Fatalf("publish: %s (%s)", p.Code, p.Message)
	}

	after := configStatus(t, cloneFor(t, url))
	if after.Title != "My site" || after.FeedOn || !after.RobotsOn {
		t.Fatalf("after publish = %+v", after)
	}
}

func TestConfigFeedSaveRefusesAnotherGeneratorsSettingAndNonConfigSites(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, hugoFiles()))
	// A save whose JSON does not decode is refused as invalid.
	if r := ConfigFeedSave(dir, "main", "omasiv", "", "", `{"title":`, writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("bad JSON: code %q, want invalid", r.Code)
	}

	astro := astroFiles()
	adir := cloneFor(t, readSite(t, testgit.New(t), astro))
	if r := ConfigFeedSave(adir, "main", "omasiv", "", "", `{"title":"x","feedOn":true}`, writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("astro site: code %q, want invalid", r.Code)
	}
}
