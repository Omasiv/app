package bridge

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

// limitDesired is a save that changes only the limit, keeping the other settings the status reports.
func limitDesired(t *testing.T, st wire.ConfigFeedStatus, n int) string {
	t.Helper()
	b, err := json.Marshal(wire.ConfigFeedDesired{Title: st.Title, Description: st.Description, FeedOn: st.FeedOn,
		RobotsOn: st.RobotsOn, SitemapOn: st.SitemapOn, Limit: n})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestConfigFeedLimitIsSavedToADraftAndPublished(t *testing.T) {
	files := fstest.MapFS{
		"_config.yml":            {Data: []byte("title: Site\nfeed:\n  path: feed.xml\n  posts_limit: 10\n")},
		"omasiv.yml":             {Data: []byte(validateBridgeConfig)},
		"content/posts/hello.md": {Data: []byte("---\ntitle: Hello\nslug: hello\n---\nText.\n")},
	}
	srv := testgit.New(t)
	url := readSite(t, srv, files)
	dir := cloneFor(t, url)

	st := configStatus(t, dir)
	if st.Limit != 10 || !st.LimitEditable {
		t.Fatalf("before: %+v", st)
	}
	r := ConfigFeedSave(dir, "main", "omasiv", "", "", limitDesired(t, st, 30), writeName, writeEmail)
	if r.Code != "" || r.Draft != SiteFeedDraft {
		t.Fatalf("save: code %q draft %q (%s)", r.Code, r.Draft, r.Message)
	}
	if p := Publish(dir, "main", "omasiv", "", "", "", "", SiteFeedDraft, "Feed item limit", "", "", writeName, writeEmail); p.Code != "" {
		t.Fatalf("publish: %s (%s)", p.Code, p.Message)
	}
	if after := configStatus(t, cloneFor(t, url)); after.Limit != 30 {
		t.Fatalf("after: limit %d", after.Limit)
	}
}

func TestConfigFeedLimitRefusesANestedHugoLimitAndOutOfRange(t *testing.T) {
	files := fstest.MapFS{
		"hugo.toml":              {Data: []byte("baseURL = 'https://e.example/'\n\n[services]\n  [services.rss]\n    limit = 15\n")},
		"omasiv.yml":             {Data: []byte(validateBridgeConfig)},
		"content/posts/hello.md": {Data: []byte("---\ntitle: Hello\nslug: hello\n---\nText.\n")},
	}
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, files))

	st := configStatus(t, dir)
	if st.LimitEditable || !strings.Contains(st.LimitNote, "services.rss.limit") {
		t.Fatalf("status: %+v", st)
	}
	if r := ConfigFeedSave(dir, "main", "omasiv", "", "", limitDesired(t, st, 20), writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("nested change: code %q (%s)", r.Code, r.Message)
	}
	if r := ConfigFeedSave(dir, "main", "omasiv", "", "", limitDesired(t, st, 500), writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("out of range: code %q", r.Code)
	}
}
