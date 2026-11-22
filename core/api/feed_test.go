package api

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/secrets"
)

type feedSiteRT map[string]string // URL -> body; others 404

func (m feedSiteRT) RoundTrip(r *http.Request) (*http.Response, error) {
	body, ok := m[r.URL.String()]
	code := http.StatusOK
	if !ok {
		code = http.StatusNotFound
	}
	return &http.Response{
		StatusCode: code,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     http.Header{},
		Request:    r,
	}, nil
}

func TestFeed(t *testing.T) {
	const cfg = "baseURL = \"https://h.example/blog/\"\ntitle = \"H\"\n"
	srv, url := seedFiles(
		t,
		map[string]string{"hugo.toml": cfg, "content/posts/a.md": "---\ntitle: A\n---\n"},
	)
	s, err := New(
		t.TempDir(),
		secrets.NewMemory(),
		Options{
			HTTPClient: &http.Client{
				Transport: feedSiteRT{
					"https://h.example/blog/index.xml": "<rss version=\"2.0\"></rss>",
				},
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	site, err := s.AddSite(ctx, url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	st, err := s.GetFeed(site.ID)
	if err != nil || st.Generator != "hugo" || !st.Settings.Enabled {
		t.Fatalf("feed = %+v, %v", st, err)
	}
	live, err := s.CheckFeedLive(ctx, site.ID)
	if err != nil || !live.OK || live.URL != "https://h.example/blog/index.xml" {
		t.Fatalf("live = %+v, %v", live, err)
	}
	seen := st.Settings
	w := seen
	w.Limit = 12
	got, err := s.SaveFeed(ctx, site.ID, FeedEdit{Seen: seen, Settings: w})
	if err != nil || got.Settings.Limit != 12 {
		t.Fatalf("save = %+v, %v", got, err)
	}
	pushHeld(t, s, site.ID)
	if f := onServer(t, srv, "main", "hugo.toml"); f != cfg+"services = { rss = { limit = 12 } }\n" {
		t.Fatalf("hugo.toml:\n%s", f)
	}
	if _, err := s.SaveFeed(ctx, site.ID, FeedEdit{Seen: seen, Settings: w}); err == nil {
		t.Fatal("stale save accepted")
	} else {
		wantConflict(t, err, ConflictStale)
	}
	w = got.Settings
	w.FullContent = true
	if _, err := s.SaveFeed(ctx, site.ID, FeedEdit{Seen: got.Settings, Settings: w}); err == nil ||
		!strings.Contains(err.Error(), "full content") {
		t.Fatalf("fixed setting changed: %v", err)
	}
}
