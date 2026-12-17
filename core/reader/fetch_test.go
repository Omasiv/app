package reader

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// site serves feeds and pages that name one.
func site(t *testing.T) (*httptest.Server, *int32) {
	t.Helper()
	var hits int32
	mux := http.NewServeMux()
	mux.HandleFunc("/feed.xml", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		if r.Header.Get("If-None-Match") == `"v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = fmt.Fprint(w, rssFixture)
	})
	mux.HandleFunc(
		"/gone.xml",
		func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) },
	)
	mux.HandleFunc("/blog", func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(
			w,
			`<html><head><title>Blog</title><link rel="alternate" type="application/atom+xml" title="Posts" href="/atom.xml"><link rel="alternate" type="application/rss+xml" href="/feed.xml"></head></html>`,
		)
	})
	mux.HandleFunc(
		"/plain",
		func(w http.ResponseWriter, r *http.Request) {
			_, _ = fmt.Fprint(w, `<html><body>no links</body></html>`)
		},
	)
	mux.HandleFunc(
		"/nofeeds",
		func(w http.ResponseWriter, r *http.Request) {
			_, _ = fmt.Fprint(w, `<html><body>nothing</body></html>`)
		},
	)
	mux.HandleFunc(
		"/index.xml",
		func(w http.ResponseWriter, r *http.Request) { _, _ = fmt.Fprint(w, atomFixture) },
	)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, &hits
}

func TestFetchFeedSetsIdsAndUsesValidators(t *testing.T) {
	srv, hits := site(t)
	f := &Fetcher{Client: srv.Client()}
	s := NewSource(KindFeed, srv.URL+"/feed.xml", "")
	res, err := f.Fetch(context.Background(), s, Validators{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 2 || res.Title != "Field & Notes" || res.Validators.ETag != `"v1"` {
		t.Fatalf("result = %+v", res)
	}
	for _, it := range res.Items {
		if it.SourceID != s.ID || len(it.ID) != 16 {
			t.Errorf("item ids not set: %+v", it)
		}
	}
	again, _ := f.Fetch(context.Background(), s, Validators{})
	if res.Items[0].ID != again.Items[0].ID {
		t.Error("an item's id changed between fetches")
	}
	nm, err := f.Fetch(context.Background(), s, res.Validators)
	if err != nil || !nm.NotModified || len(nm.Items) != 0 || nm.Validators.ETag != `"v1"` {
		t.Fatalf("conditional fetch = %+v, %v", nm, err)
	}
	if *hits != 3 {
		t.Errorf("hits = %d", *hits)
	}
}

func TestFetchFeedReadsAgainWhenTheParserChanged(t *testing.T) {
	srv, _ := site(t)
	f := &Fetcher{Client: srv.Client()}
	s := NewSource(KindFeed, srv.URL+"/feed.xml", "")
	// Validators saved by an older parser (Parser 0) must not be answered "not modified".
	res, err := f.Fetch(context.Background(), s, Validators{ETag: `"v1"`})
	if err != nil || res.NotModified || len(res.Items) != 2 {
		t.Fatalf("result = %+v, %v", res, err)
	}
	if res.Validators.Parser != ParserVersion {
		t.Errorf("parser = %d, want %d", res.Validators.Parser, ParserVersion)
	}
}

func TestFetchFeedErrors(t *testing.T) {
	srv, _ := site(t)
	f := &Fetcher{Client: srv.Client()}
	_, err := f.Fetch(
		context.Background(),
		NewSource(KindFeed, srv.URL+"/gone.xml", ""),
		Validators{},
	)
	var se *StatusError
	if !errors.As(err, &se) || se.Code != 404 {
		t.Errorf("err = %v, want a 404 StatusError", err)
	}
	if _, err := f.Fetch(context.Background(), NewSource(KindFeed, srv.URL+"/plain", ""), Validators{}); !errors.Is(
		err,
		ErrNotAFeed,
	) {
		t.Errorf("a page is not a feed: %v", err)
	}
	if _, err := f.Fetch(context.Background(), NewSource(KindFeed, "file:///etc/passwd", ""), Validators{}); err == nil {
		t.Error("a file address was followed")
	}
}

func TestRefreshKeepsGoingAndRecordsErrors(t *testing.T) {
	srv, _ := site(t)
	f := &Fetcher{Client: srv.Client()}
	st := NewStore(t.TempDir())
	good, bad := NewSource(
		KindFeed,
		srv.URL+"/feed.xml",
		"Good",
	), NewSource(
		KindFeed,
		srv.URL+"/gone.xml",
		"Bad",
	)
	now := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)

	out := Refresh(context.Background(), st, f, []Source{good, bad}, 2, now)
	if out[0].Err != nil || out[0].Added != 2 || out[0].Title != "Field & Notes" {
		t.Errorf("good = %+v", out[0])
	}
	var se *StatusError
	if !errors.As(out[1].Err, &se) {
		t.Fatalf("bad err = %v", out[1].Err)
	}
	if s, _ := st.State(bad.ID); s.ErrorStatus != 404 || s.LastError == "" ||
		!s.LastFetch.IsZero() {
		t.Errorf("bad state = %+v", s)
	}
	if s, _ := st.State(good.ID); s.LastError != "" || s.ETag != `"v1"` {
		t.Errorf("good state = %+v", s)
	}

	// A second refresh costs a conditional request and adds nothing; the items stay.
	out = Refresh(context.Background(), st, f, []Source{good}, 1, now.Add(time.Hour))
	if !out[0].NotModified || out[0].Added != 0 {
		t.Errorf("second refresh = %+v", out[0])
	}
	if items, _ := st.Items(good.ID); len(items) != 2 {
		t.Errorf("items after 304 = %d", len(items))
	}
}

// redirectSite serves /feed.xml and redirects /old* with the given hops, each a status code.
func redirectSite(t *testing.T, hops map[string]struct {
	code int
	to   string
},
) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/feed.xml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = fmt.Fprint(w, rssFixture)
	})
	for from, hop := range hops {
		mux.HandleFunc(from, func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, hop.to, hop.code)
		})
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestFetch_permanentRedirectSetsMovedTo(t *testing.T) {
	srv := redirectSite(t, map[string]struct {
		code int
		to   string
	}{
		"/old": {http.StatusMovedPermanently, "/mid"},
		"/mid": {http.StatusPermanentRedirect, "/feed.xml"},
	})
	f := &Fetcher{Client: srv.Client()}
	s := NewSource(KindFeed, srv.URL+"/old", "")
	res, err := f.Fetch(context.Background(), s, Validators{})
	if err != nil {
		t.Fatal(err)
	}
	if want := srv.URL + "/feed.xml"; res.MovedTo != want {
		t.Errorf("MovedTo = %q, want %q", res.MovedTo, want)
	}
}

func TestFetch_temporaryRedirectLeavesMovedToEmpty(t *testing.T) {
	srv := redirectSite(t, map[string]struct {
		code int
		to   string
	}{
		"/old": {http.StatusFound, "/feed.xml"},
	})
	f := &Fetcher{Client: srv.Client()}
	res, err := f.Fetch(context.Background(), NewSource(KindFeed, srv.URL+"/old", ""), Validators{})
	if err != nil {
		t.Fatal(err)
	}
	if res.MovedTo != "" {
		t.Errorf("MovedTo = %q, want empty", res.MovedTo)
	}
}

func TestFetch_mixedChainIsNotMoved(t *testing.T) {
	srv := redirectSite(t, map[string]struct {
		code int
		to   string
	}{
		"/old": {http.StatusMovedPermanently, "/mid"},
		"/mid": {http.StatusFound, "/feed.xml"},
	})
	f := &Fetcher{Client: srv.Client()}
	res, err := f.Fetch(context.Background(), NewSource(KindFeed, srv.URL+"/old", ""), Validators{})
	if err != nil {
		t.Fatal(err)
	}
	if res.MovedTo != "" {
		t.Errorf("MovedTo = %q, want empty", res.MovedTo)
	}
}

func TestFetch_permanentChainEndingAtSourceIsNotMoved(t *testing.T) {
	var hits int
	mux := http.NewServeMux()
	mux.HandleFunc("/s", func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits == 1 {
			http.Redirect(w, r, "/t", http.StatusMovedPermanently)
			return
		}
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = fmt.Fprint(w, rssFixture)
	})
	mux.HandleFunc("/t", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/s", http.StatusMovedPermanently)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	f := &Fetcher{Client: srv.Client()}
	res, err := f.Fetch(context.Background(), NewSource(KindFeed, srv.URL+"/s", ""), Validators{})
	if err != nil {
		t.Fatal(err)
	}
	if res.MovedTo != "" {
		t.Errorf("MovedTo = %q, want empty", res.MovedTo)
	}
}

func TestFetch_movedToSurvivesNotModified(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/feed.xml", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == `"v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = fmt.Fprint(w, rssFixture)
	})
	mux.HandleFunc("/old", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/feed.xml", http.StatusMovedPermanently)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	f := &Fetcher{Client: srv.Client()}
	s := NewSource(KindFeed, srv.URL+"/old", "")
	first, err := f.Fetch(context.Background(), s, Validators{})
	if err != nil {
		t.Fatal(err)
	}
	res, err := f.Fetch(context.Background(), s, first.Validators)
	if err != nil {
		t.Fatal(err)
	}
	if !res.NotModified {
		t.Fatal("second fetch was not a 304")
	}
	if want := srv.URL + "/feed.xml"; res.MovedTo != want {
		t.Errorf("MovedTo after 304 = %q, want %q", res.MovedTo, want)
	}
}
