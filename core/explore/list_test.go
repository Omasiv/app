package explore

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/reader"
)

const sample = `<opml version="1.0"><body>
<outline text="Photo"><outline text="A" type="rss" xmlUrl="https://a.example/feed" htmlUrl="https://a.example"/></outline>
<outline text="NoFeed"/>
<outline text="B" type="rss" xmlUrl="https://b.example/rss"/></body></opml>`

func TestSources(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range Sources() {
		if seen[s.ID] || (len(s.Feeds) == 0 && !strings.HasPrefix(s.URL, "https://")) {
			t.Fatalf("bad source %+v", s)
		}
		seen[s.ID] = true
		if got, ok := Find(s.ID); !ok || got.URL != s.URL {
			t.Fatalf("Find(%q) = %+v", s.ID, got)
		}
	}
	if len(seen) != 43 {
		t.Fatalf("want 43 sources, got %d", len(seen))
	}
	s, _ := Find("topic-business-economy")
	if !strings.HasSuffix(s.URL, "Business%20%26%20Economy.opml") {
		t.Fatalf("url %q", s.URL)
	}
}

func serve(t *testing.T, status *atomic.Int32, body string) (*httptest.Server, *atomic.Int32) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if st := int(status.Load()); st != 200 {
			http.Error(w, "no", st)
			return
		}
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

func TestListCachesAndExpires(t *testing.T) {
	var status atomic.Int32
	status.Store(200)
	srv, hits := serve(t, &status, sample)
	now := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	c := &Client{Dir: t.TempDir(), Now: func() time.Time { return now }}
	src := Source{ID: "x", URL: srv.URL}

	l, err := c.List(context.Background(), src, false)
	if err != nil || len(l.Feeds) != 2 || l.Feeds[0].Folder != "Photo" || l.Stale {
		t.Fatalf("first: %+v %v", l, err)
	}
	if _, err := c.List(context.Background(), src, false); err != nil || hits.Load() != 1 {
		t.Fatalf("within TTL must not fetch: hits=%d err=%v", hits.Load(), err)
	}
	now = now.Add(25 * time.Hour)
	if _, err := c.List(context.Background(), src, false); err != nil || hits.Load() != 2 {
		t.Fatalf("expired must refetch: hits=%d err=%v", hits.Load(), err)
	}
	if _, err := c.List(context.Background(), src, true); err != nil || hits.Load() != 3 {
		t.Fatalf("refresh must fetch: hits=%d", hits.Load())
	}
}

func TestListServesStaleWhenOffline(t *testing.T) {
	var status atomic.Int32
	status.Store(200)
	srv, _ := serve(t, &status, sample)
	now := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	c := &Client{Dir: t.TempDir(), Now: func() time.Time { return now }}
	src := Source{ID: "x", URL: srv.URL}
	if _, err := c.List(context.Background(), src, false); err != nil {
		t.Fatal(err)
	}
	status.Store(500)
	now = now.Add(48 * time.Hour)
	l, err := c.List(context.Background(), src, false)
	if err != nil || !l.Stale || len(l.Feeds) != 2 ||
		!l.FetchedAt.Equal(time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)) {
		t.Fatalf("stale: %+v %v", l, err)
	}
}

func TestListErrors(t *testing.T) {
	var status atomic.Int32
	status.Store(500)
	srv, _ := serve(t, &status, sample)
	c := &Client{Dir: t.TempDir()}
	if _, err := c.List(context.Background(), Source{ID: "x", URL: srv.URL}, false); err == nil {
		t.Fatal("500 without cache must fail")
	}
	status.Store(200)
	bad, _ := serve(t, &status, "<html>not opml")
	if _, err := c.List(context.Background(), Source{ID: "y", URL: bad.URL}, false); err == nil {
		t.Fatal("garbage must fail")
	}
	if _, err := os.Stat(filepath.Join(c.Dir, "y.opml")); err == nil {
		t.Fatal("garbage must not be cached")
	}
	big, _ := serve(t, &status, strings.Repeat("a", maxOPML+10))
	if _, err := c.List(context.Background(), Source{ID: "z", URL: big.URL}, false); err != ErrTooLarge {
		t.Fatalf("oversize: %v", err)
	}
	if _, err := os.Stat(filepath.Join(c.Dir, "z.opml")); err == nil {
		t.Fatal("oversize must not be cached")
	}
}

func TestHackerNewsIsAListWithItsFeedsBuiltIn(t *testing.T) {
	src, ok := Find("hacker-news")
	if !ok || src.Group != "Hacker News" {
		t.Fatalf("source = %+v, %v", src, ok)
	}
	// no HTTP client: a built-in list must never touch the network
	c := &Client{HTTP: &http.Client{Transport: failTransport{t}}, Dir: t.TempDir()}
	l, err := c.List(context.Background(), src, false)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{
		"https://hnrss.org/frontpage": false, "https://hnrss.org/newest": false,
		"https://hnrss.org/best": false, "https://hnrss.org/ask": false,
		"https://hnrss.org/show": false, "https://hnrss.org/jobs": false,
	}
	for _, f := range l.Feeds {
		if _, ok := want[f.URL]; !ok || f.ID == "" || f.Title == "" || f.Kind != reader.KindFeed {
			t.Fatalf("feed = %+v", f)
		}
		want[f.URL] = true
	}
	for u, seen := range want {
		if !seen {
			t.Fatalf("missing %s", u)
		}
	}
}

type failTransport struct{ t *testing.T }

func (f failTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	f.t.Fatalf("a built-in list fetched %s", r.URL)
	return nil, nil
}
