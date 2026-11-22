package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/webxsid/pressroom/core/feed"
)

func TestBuildMarkerShowsWhenTheLiveSiteCatchesUp(t *testing.T) {
	var live atomic.Value // what the live site's marker says
	live.Store(`{"build":"old"}`)
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/pressroom-build.json" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(live.Load().(string)))
	}))
	t.Cleanup(web.Close)

	files := map[string]string{"hugo.toml": "baseURL = '" + web.URL + "/'\n"}
	for p, c := range contentFiles {
		files[p] = c
	}
	srv, url := seedFiles(t, files)
	s := newService(t, t.TempDir())
	ctx := context.Background()
	site, err := s.AddSite(ctx, url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}

	// Off by default, and no host API: nothing to report.
	m, err := s.GetBuildMarker(site.ID)
	if err != nil || !m.Supported || m.On || m.File != "static/pressroom-build.json" ||
		m.SiteURL != web.URL+"/" {
		t.Fatalf("marker = %+v, %v", m, err)
	}
	if _, err := s.DeployStatus(ctx, site.ID, ""); !errors.Is(err, ErrNoHostAPI) {
		t.Fatalf("DeployStatus without a marker = %v, want ErrNoHostAPI", err)
	}

	if m, err = s.SaveBuildMarker(ctx, site.ID, true); err != nil || !m.On {
		t.Fatalf("turn on = %+v, %v", m, err)
	}
	pushHeld(t, s, site.ID)
	first := feed.MarkerToken([]byte(onServer(t, srv, "main", m.File)))
	if first == "" {
		t.Fatalf("no token committed: %q", onServer(t, srv, "main", m.File))
	}

	// A publish writes a fresh token into the same commit.
	d := editHello(t, s, site.ID, "Published")
	r, err := s.Publish(ctx, site.ID, d, PublishOptions{})
	if err != nil {
		t.Fatal(err)
	}
	second := feed.MarkerToken([]byte(onServer(t, srv, "main", m.File)))
	if second == "" || second == first {
		t.Fatalf("token after publish = %q (was %q)", second, first)
	}

	st, err := s.DeployStatus(ctx, site.ID, r.MainRev)
	if err != nil || st.State != "pending" || len(st.Checks) != 1 ||
		st.Checks[0].Name != "Live site" {
		t.Fatalf("before the deploy = %+v, %v", st, err)
	}
	live.Store(`{"build":"` + second + `"}`)
	if st, err = s.DeployStatus(ctx, site.ID, r.MainRev); err != nil || st.State != "success" {
		t.Fatalf("after the deploy = %+v, %v", st, err)
	}

	// Off again removes the file.
	if m, err = s.SaveBuildMarker(ctx, site.ID, false); err != nil || m.On {
		t.Fatalf("turn off = %+v, %v", m, err)
	}
}

func TestBuildMarkerTokenRoundTrips(t *testing.T) {
	for _, gen := range []string{"hugo", "eleventy"} {
		got := feed.MarkerToken(feed.MarkerFile(feed.Marker{Generator: gen}, "abc123"))
		if got != "abc123" {
			t.Errorf("%s: token = %q", gen, got)
		}
	}
}

func TestLiveURLOverridesTheConfigAddress(t *testing.T) {
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"build":"x"}`))
	}))
	t.Cleanup(web.Close)
	files := map[string]string{"hugo.toml": "baseURL = 'https://config.example.org/'\n"}
	for p, c := range contentFiles {
		files[p] = c
	}
	_, url := seedFiles(t, files)
	s := newService(t, t.TempDir())
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	m, _ := s.GetBuildMarker(site.ID)
	if m.SiteURL != "https://config.example.org/" || m.ConfigURL != m.SiteURL {
		t.Fatalf("from config = %+v", m)
	}
	if err := s.SetLiveURL(site.ID, "ftp://nope"); err == nil {
		t.Fatal("accepted a non-http address")
	}
	if err := s.SetLiveURL(site.ID, " "+web.URL+" "); err != nil {
		t.Fatal(err)
	}
	m, _ = s.GetBuildMarker(site.ID)
	if m.SiteURL != web.URL || m.ConfigURL != "https://config.example.org/" {
		t.Fatalf("set = %+v", m)
	}
	if sites, _ := s.ListSites(); sites[0].LiveURL != web.URL {
		t.Fatalf("summary = %+v", sites[0])
	}
	if err := s.SetLiveURL(site.ID, ""); err != nil {
		t.Fatal(err)
	}
	if m, _ = s.GetBuildMarker(site.ID); m.SiteURL != "https://config.example.org/" {
		t.Fatalf("cleared = %+v", m)
	}
}

func TestCheckFeedLiveUsesTheLiveAddressWhenTheFeedHasNone(t *testing.T) {
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<rss></rss>"))
	}))
	t.Cleanup(web.Close)
	files := map[string]string{"hugo.toml": "title = 'x'\n"} // no baseURL
	for p, c := range contentFiles {
		files[p] = c
	}
	_, url := seedFiles(t, files)
	s := newService(t, t.TempDir())
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CheckFeedLive(context.Background(), site.ID); err == nil {
		t.Fatal("no address anywhere should be an error")
	}
	if err := s.SetLiveURL(site.ID, web.URL); err != nil {
		t.Fatal(err)
	}
	got, err := s.CheckFeedLive(context.Background(), site.ID)
	if err != nil || !got.OK {
		t.Fatalf("CheckFeedLive = %+v, %v", got, err)
	}
}
