package clip

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestFetch(t *testing.T) {
	article := fixture(t, "article.html")
	var gotUA string
	mux := http.NewServeMux()
	mux.HandleFunc(
		"/old",
		func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/article", http.StatusFound) },
	)
	mux.HandleFunc("/article", func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.UserAgent()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(article)
	})
	mux.HandleFunc("/png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte("png"))
	})
	mux.HandleFunc("/big", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write(bytes.Repeat([]byte("a"), 6<<20))
	})
	mux.HandleFunc(
		"/forbidden",
		func(w http.ResponseWriter, r *http.Request) { http.Error(w, "no", http.StatusForbidden) },
	)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	ctx := context.Background()
	p, err := Fetch(ctx, srv.Client(), srv.URL+"/old")
	if err != nil {
		t.Fatal(err)
	}
	if p.URL != srv.URL+"/article" {
		t.Errorf("URL = %q, want the final URL", p.URL)
	}
	if !bytes.Equal(p.HTML, article) {
		t.Error("HTML differs from the served page")
	}
	if gotUA != UserAgent {
		t.Errorf("User-Agent = %q", gotUA)
	}

	tests := []struct {
		path  string
		check func(error) bool
	}{
		{"/png", func(err error) bool { return errors.Is(err, ErrNotHTML) }},
		{"/big", func(err error) bool { return errors.Is(err, ErrTooLarge) }},
		{"/forbidden", func(err error) bool {
			var se *StatusError
			return errors.As(err, &se) && se.Code == http.StatusForbidden
		}},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			_, err := Fetch(ctx, srv.Client(), srv.URL+tt.path)
			if !tt.check(err) {
				t.Errorf("err = %v", err)
			}
		})
	}
}

func TestExtract(t *testing.T) {
	a, err := Extract(
		Page{
			URL:         "https://www.example.com/a",
			HTML:        fixture(t, "article.html"),
			ContentType: "text/html; charset=utf-8",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if a.Title != "Fixture Article" {
		t.Errorf("Title = %q", a.Title)
	}
	if a.Site != "example.com" {
		t.Errorf("Site = %q", a.Site)
	}
	for _, want := range []string{"## Second heading", "[a link](https://example.com/x)"} {
		if !strings.Contains(a.Markdown, want) {
			t.Errorf("Markdown lacks %q:\n%s", want, a.Markdown)
		}
	}
	if strings.Contains(a.Markdown, "Site menu") {
		t.Errorf("Markdown keeps the navigation:\n%s", a.Markdown)
	}

	l, err := Extract(
		Page{
			URL:         "https://example.com/l",
			HTML:        fixture(t, "latin1.html"),
			ContentType: "text/html",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(l.Markdown, "café") {
		t.Errorf("windows-1252 page not decoded:\n%s", l.Markdown)
	}

	if _, err := Extract(Page{URL: "https://example.com/e", HTML: []byte("<html><body></body></html>")}); !errors.Is(
		err,
		ErrNoContent,
	) {
		t.Errorf("empty page: err = %v, want ErrNoContent", err)
	}
}
