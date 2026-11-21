package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/secrets"
)

// plainClient has no keep-alives, so finished checks leave no goroutines behind.
func plainClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, Transport: &http.Transport{DisableKeepAlives: true}}
}

func TestCheckURLClassification(t *testing.T) {
	var mu sync.Mutex
	seen := map[string][]string{} // path -> methods
	mux := http.NewServeMux()
	handle := func(path string, h http.HandlerFunc) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			seen[path] = append(seen[path], r.Method)
			mu.Unlock()
			h(w, r)
		})
	}
	status := func(code int) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(code) }
	}
	redirect := func(code int, to string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, to, code) }
	}
	handle("/ok", status(200))
	handle("/gone", status(404))
	handle("/gone410", status(410))
	handle("/moved", redirect(301, "/new"))
	handle("/moved308", redirect(308, "/new"))
	handle("/temp", redirect(302, "/new"))
	handle("/new", status(200))
	handle("/forbidden", status(403))
	handle("/ratelimit", status(429))
	handle("/head405", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.WriteHeader(405)
			return
		}
		w.WriteHeader(200)
	})
	handle("/head403get200", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.WriteHeader(403)
			return
		}
		w.WriteHeader(200)
	})
	handle("/boom", status(500))
	handle("/loop", redirect(302, "/loop"))
	handle("/slow", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second):
		case <-r.Context().Done():
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	for _, c := range []struct {
		path, status, detail, to string
	}{
		{"/ok", "ok", "", ""},
		{"/gone", "broken", "404", ""},
		{"/gone410", "broken", "410", ""},
		{"/moved", "moved", "Moved permanently", srv.URL + "/new"},
		{"/moved308", "moved", "Moved permanently", srv.URL + "/new"},
		{"/temp", "ok", "", ""},
		{"/forbidden", "unknown", "Can't tell (403)", ""},
		{"/ratelimit", "unknown", "Can't tell (429)", ""},
		{"/head405", "ok", "", ""},
		{"/head403get200", "ok", "", ""},
		{"/boom", "unreachable", "500", ""},
		{"/loop", "unreachable", "Too many redirects", ""},
		{"/slow", "unreachable", "Timed out", ""},
	} {
		r := checkURL(context.Background(), plainClient(300*time.Millisecond), srv.URL+c.path, true)
		if r.Status != c.status || r.Detail != c.detail || r.To != c.to || r.Checked.IsZero() {
			t.Errorf("%s: %+v, want %s %q %q", c.path, r, c.status, c.detail, c.to)
		}
	}
	mu.Lock()
	if m := seen["/head405"]; len(m) != 2 || m[0] != "HEAD" || m[1] != "GET" {
		t.Errorf("/head405 requests = %v, want HEAD then GET", m)
	}
	if m := seen["/ratelimit"]; len(m) != 1 {
		t.Errorf("/ratelimit requests = %v, want one HEAD", m)
	}
	mu.Unlock()

	url := srv.URL
	srv.Close()
	if r := checkURL(context.Background(), plainClient(time.Second), url+"/ok", true); r.Status != "unreachable" {
		t.Errorf("closed server: %+v", r)
	}
}

func TestCheckURLSkipsLocal(t *testing.T) {
	var hits atomic.Int32
	var auth atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		auth.Store(r.Header.Get("Authorization") + "|" + r.Header.Get("User-Agent"))
	}))
	defer srv.Close()
	for _, u := range []string{
		srv.URL + "/x", "http://127.0.0.1:1/x", "http://localhost/x", "http://192.168.1.5/x", "http://[::1]/x", "http://10.0.0.1/x", "http://169.254.1.1/x",
	} {
		if r := checkURL(context.Background(), plainClient(time.Second), u, false); r.Status != "unknown" ||
			r.Detail != "Skipped: local address" {
			t.Errorf("%s: %+v", u, r)
		}
	}
	if hits.Load() != 0 {
		t.Fatalf("server got %d requests", hits.Load())
	}
	// Credentials in the address are not sent.
	withUser := strings.Replace(srv.URL, "http://", "http://user:pass@", 1) + "/x"
	if r := checkURL(context.Background(), plainClient(time.Second), withUser, true); r.Status != "ok" {
		t.Fatalf("%+v", r)
	}
	if got, _ := auth.Load().(string); got != "|pressroom-link-check" {
		t.Errorf("Authorization and User-Agent = %q", got)
	}
}

// linkSite is a service with one site whose only entry links to urls.
func linkSite(t *testing.T, opts Options, urls []string) (*Service, SiteSummary) {
	t.Helper()
	var body []string
	for _, u := range urls {
		body = append(body, "[l]("+u+")")
	}
	_, url := seedFiles(t, map[string]string{
		"pressroom.yml":         contentConfig,
		"content/posts/post.md": "---\ntitle: Post\n---\n" + strings.Join(body, "\n") + "\n",
	})
	s, err := New(t.TempDir(), secrets.NewMemory(), opts)
	if err != nil {
		t.Fatal(err)
	}
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	return s, site
}

func waitIdle(t *testing.T, s *Service, id string) ExternalCheckStatus {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		st := s.ExternalCheckStatus(id)
		if !st.Running {
			return st
		}
		if time.Now().After(deadline) {
			t.Fatalf("still running: %+v", st)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestExternalCheckRunsOnce(t *testing.T) {
	var mu sync.Mutex
	hits := map[string]int{}
	var inflight, maxInflight int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		if r.Method == http.MethodHead { // a HEAD 404 is confirmed with a GET: one check, two requests
			hits[r.URL.Path]++
		}
		inflight++
		maxInflight = max(maxInflight, inflight)
		mu.Unlock()
		time.Sleep(20 * time.Millisecond)
		mu.Lock()
		inflight--
		mu.Unlock()
		if r.URL.Path == "/p/3" {
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	var urls []string
	for i := 0; i < 20; i++ {
		urls = append(urls, fmt.Sprintf("%s/p/%d", srv.URL, i))
	}
	s, site := linkSite(
		t,
		Options{LinkClient: plainClient(5 * time.Second), AllowLocalLinks: true},
		urls,
	)
	if err := s.StartExternalCheck(site.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.StartExternalCheck(site.ID); err != nil { // while running: nothing
		t.Fatal(err)
	}
	st := waitIdle(t, s, site.ID)
	if st.Done != 20 || st.Total != 20 || st.Cancelled {
		t.Errorf("status = %+v", st)
	}
	mu.Lock()
	for p, n := range hits {
		if n != 1 {
			t.Errorf("%s requested %d times", p, n)
		}
	}
	if len(hits) != 20 || maxInflight != 1 {
		t.Errorf("%d URLs, max in flight on one host = %d", len(hits), maxInflight)
	}
	mu.Unlock()
	res, _, err := openLinkStore(s.dataDir, site.ID).Results()
	if err != nil || len(res) != 20 || res[urls[3]].Status != "broken" ||
		res[urls[0]].Status != "ok" {
		t.Errorf("cache: %d results, %v", len(res), err)
	}
	// A finished run can be started again; fresh results are not requested again.
	if err := s.StartExternalCheck(site.ID); err != nil {
		t.Fatal(err)
	}
	if st := waitIdle(t, s, site.ID); st.Total != 0 {
		t.Errorf("second run total = %d, want 0 (all fresh)", st.Total)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(hits) != 20 {
		t.Errorf("hits changed: %d", len(hits))
	}
}

func TestExternalCheckParallelAcrossHostsUpToEight(t *testing.T) {
	var mu sync.Mutex
	var inflight, maxInflight int
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		inflight++
		maxInflight = max(maxInflight, inflight)
		mu.Unlock()
		time.Sleep(80 * time.Millisecond)
		mu.Lock()
		inflight--
		mu.Unlock()
	})
	var urls []string
	for i := 0; i < 16; i++ {
		srv := httptest.NewServer(h)
		defer srv.Close()
		urls = append(urls, srv.URL+"/x")
	}
	s, site := linkSite(
		t,
		Options{LinkClient: plainClient(5 * time.Second), AllowLocalLinks: true},
		urls,
	)
	if err := s.StartExternalCheck(site.ID); err != nil {
		t.Fatal(err)
	}
	waitIdle(t, s, site.ID)
	mu.Lock()
	defer mu.Unlock()
	if maxInflight > 8 || maxInflight < 2 {
		t.Errorf("max in flight = %d, want 2..8", maxInflight)
	}
}

func TestExternalCheckCancel(t *testing.T) {
	fast := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer fast.Close()
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(5 * time.Second):
		case <-r.Context().Done():
		}
	}))
	defer slow.Close()
	urls := []string{fast.URL + "/fast", slow.URL + "/slow", slow.URL + "/slow2"}
	s, site := linkSite(
		t,
		Options{LinkClient: plainClient(10 * time.Second), AllowLocalLinks: true},
		urls,
	)
	base := runtime.NumGoroutine()
	if err := s.StartExternalCheck(site.ID); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(5 * time.Second); s.ExternalCheckStatus(site.ID).Done < 1; {
		if time.Now().After(deadline) {
			t.Fatal("the fast URL never finished")
		}
		time.Sleep(5 * time.Millisecond)
	}
	s.CancelExternalCheck(site.ID)
	st := waitIdle(t, s, site.ID)
	if !st.Cancelled || st.Done != 1 || st.Total != 3 {
		t.Errorf("status = %+v", st)
	}
	res, _, _ := openLinkStore(s.dataDir, site.ID).Results()
	if res[urls[0]].Status != "ok" || len(res) != 1 {
		t.Errorf("cache after cancel = %+v", res)
	}
	for deadline := time.Now().Add(2 * time.Second); runtime.NumGoroutine() > base && time.Now().Before(deadline); {
		time.Sleep(20 * time.Millisecond)
	}
	if n := runtime.NumGoroutine(); n > base {
		t.Errorf("goroutines: %d, started with %d", n, base)
	}
}

func TestRecheckLink(t *testing.T) {
	var code atomic.Int32
	code.Store(404)
	srv := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(int(code.Load())) },
		),
	)
	defer srv.Close()
	u := srv.URL + "/page"
	s, site := linkSite(
		t,
		Options{LinkClient: plainClient(5 * time.Second), AllowLocalLinks: true},
		[]string{u},
	)
	if err := openLinkStore(s.dataDir, site.ID).Put(u, linkResult{Status: "broken", Detail: "404", Checked: time.Now()}); err != nil {
		t.Fatal(err)
	}
	code.Store(200)
	l, err := s.RecheckLink(site.ID, u)
	if err != nil || l.Status != "ok" || l.URL != u || l.Kind != "external" {
		t.Fatalf("%+v %v", l, err)
	}
	if res, _, _ := openLinkStore(s.dataDir, site.ID).Results(); res[u].Status != "ok" {
		t.Errorf("cache = %+v", res)
	}
	if _, err := s.RecheckLink(site.ID, "/posts/x/"); err == nil {
		t.Error("an internal URL should not be rechecked over the network")
	}
}
