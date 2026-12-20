package reader

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPageIconTakesTheBestOneThatCanBeDrawn(t *testing.T) {
	for name, tc := range map[string]struct{ page, want string }{
		"touch icon first":   {`<link rel="icon" sizes="512x512" href="/big.png"><link rel="apple-touch-icon" href="Touch.png">`, "https://a.example/blog/Touch.png"},
		"largest icon":       {`<link rel="icon" sizes="16x16" href="/s.png"><link rel="shortcut icon" sizes="32x32 96x96" href="/l.png">`, "https://a.example/l.png"},
		"no svg":             {`<link rel="icon" type="image/svg+xml" href="/i"><link rel="icon" href="/i.svg?v=2"><link rel="icon" href="/i.ico">`, "https://a.example/i.ico"},
		"not one for dark":   {`<link rel="icon" media="(prefers-color-scheme: dark)" sizes="64x64" href="/d.png"><link rel="icon" href="/l.png">`, "https://a.example/l.png"},
		"no data or others":  {`<link rel="icon" href="data:image/png;base64,AA"><link rel="mask-icon" href="/m.png"><link rel="icon" href="">`, ""},
		"on another address": {`<link rel="icon" href="//cdn.example/i.png">`, "https://cdn.example/i.png"},
	} {
		if got := pageIcon([]byte(tc.page), "https://a.example/blog/"); got != tc.want {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
}

func TestRefreshLooksForTheIconOnceAMonth(t *testing.T) {
	pages, status := 0, http.StatusOK
	icon := `<link rel="icon" href="/one.png">`
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/feed" {
			_, _ = fmt.Fprintf(w, `<rss version="2.0"><channel><title>A</title><link>%s/home</link></channel></rss>`, srv.URL)
			return
		}
		pages++
		w.WriteHeader(status)
		_, _ = fmt.Fprint(w, icon)
	}))
	defer srv.Close()
	st, s := NewStore(t.TempDir()), NewSource(KindFeed, srv.URL+"/feed", "A")
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	refresh := func(after time.Duration, icons bool) string {
		t.Helper()
		if out := Refresh(context.Background(), st, &Fetcher{Client: srv.Client(), Icons: icons}, []Source{s}, 1, now.Add(after)); out[0].Err != nil {
			t.Fatal(out[0].Err)
		}
		state, err := st.State(s.ID)
		if err != nil {
			t.Fatal(err)
		}
		return state.Icon
	}
	if got := refresh(0, false); got != "" || pages != 0 {
		t.Fatalf("icons are off: %q, %d pages", got, pages)
	}
	if got := refresh(0, true); got != srv.URL+"/one.png" {
		t.Fatalf("icon = %q", got)
	}
	icon = ""
	if refresh(time.Hour, true); pages != 1 {
		t.Fatalf("the page was read %d times in an hour", pages)
	}
	status = http.StatusInternalServerError
	if got := refresh(iconAge, true); got != srv.URL+"/one.png" || pages != 2 {
		t.Fatalf("a page that fails keeps the icon: %q, %d pages", got, pages)
	}
	status = http.StatusOK
	if got := refresh(2*iconAge, true); got != srv.URL+"/favicon.ico" {
		t.Fatalf("a page that names none: %q", got)
	}
}
