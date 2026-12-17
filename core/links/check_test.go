package links

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	mux.HandleFunc("/moved", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/ok", http.StatusMovedPermanently)
	})
	mux.HandleFunc("/gone", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(404) })
	mux.HandleFunc("/boom", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) })
	mux.HandleFunc("/forbidden", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(403) })
	mux.HandleFunc("/loop", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/loop", http.StatusFound)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func checkAll(t *testing.T, urls []string, allowLocal bool) map[string]Result {
	t.Helper()
	var mu sync.Mutex
	out := map[string]Result{}
	Check(context.Background(), urls, CheckOptions{AllowLocal: allowLocal}, func(r Result) {
		mu.Lock()
		out[r.URL] = r
		mu.Unlock()
	})
	return out
}

func TestCheckClassifiesEachAnswer(t *testing.T) {
	srv := testServer(t)
	base := srv.URL
	got := checkAll(t, []string{base + "/ok", base + "/moved", base + "/gone", base + "/boom", base + "/forbidden", base + "/loop"}, true)
	want := map[string]string{
		"/ok":        "ok",
		"/moved":     "moved",
		"/gone":      "broken",
		"/boom":      "unreachable",
		"/forbidden": "unknown",
		"/loop":      "unreachable",
	}
	for path, status := range want {
		r, ok := got[base+path]
		if !ok {
			t.Fatalf("no result for %s", path)
		}
		if r.Status != status {
			t.Fatalf("%s: status %q (%q), want %q", path, r.Status, r.Detail, status)
		}
	}
	if got[base+"/moved"].To != base+"/ok" {
		t.Fatalf("moved to %q", got[base+"/moved"].To)
	}
	if got[base+"/loop"].Detail != "Too many redirects" {
		t.Fatalf("loop detail %q", got[base+"/loop"].Detail)
	}
}

func TestCheckRefusesLocalAddressesUnlessAllowed(t *testing.T) {
	srv := testServer(t)
	got := checkAll(t, []string{srv.URL + "/ok"}, false)
	r := got[srv.URL+"/ok"]
	if r.Status != "unknown" || r.Detail != "Skipped: local address" {
		t.Fatalf("local = %+v", r)
	}
}

func TestCheckDoesNotReportACancelledCheck(t *testing.T) {
	srv := testServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var n int
	Check(ctx, []string{srv.URL + "/ok"}, CheckOptions{AllowLocal: true}, func(Result) { n++ })
	if n != 0 {
		t.Fatalf("a cancelled check reported %d results", n)
	}
}

func TestApplyFillsResultsAndMarksWhatIsMissingStaleOrIgnored(t *testing.T) {
	now := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	ls := []Link{
		{Kind: "external", URL: "https://a.example/"},
		{Kind: "external", URL: "https://b.example/"},
		{Kind: "external", URL: "https://c.example/"},
		{Kind: "internal", URL: "/blog/x/", Status: "ok"},
	}
	results := map[string]Result{
		"https://a.example/": {Status: "ok", Checked: now},
		"https://b.example/": {Status: "broken", Detail: "404", Checked: now.Add(-30 * 24 * time.Hour)},
	}
	out := Apply(ls, results, map[string]bool{"https://c.example/": true}, now)
	if out[0].Status != "ok" || out[0].Stale {
		t.Fatalf("a = %+v", out[0])
	}
	if out[1].Status != "broken" || !out[1].Stale {
		t.Fatalf("b = %+v", out[1])
	}
	if out[2].Status != "unchecked" || !out[2].Ignored {
		t.Fatalf("c = %+v", out[2])
	}
	if out[3].Status != "ok" || out[3].Kind != "internal" {
		t.Fatalf("internal link changed: %+v", out[3])
	}
}

func TestInterleaveSpreadsHosts(t *testing.T) {
	got := interleaveByHost([]string{"https://a.example/1", "https://a.example/2", "https://b.example/1"})
	if got[0] != "https://a.example/1" || got[1] != "https://b.example/1" || got[2] != "https://a.example/2" {
		t.Fatalf("order = %v", got)
	}
}
