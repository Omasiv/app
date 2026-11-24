package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/secrets"
)

func TestGetHNThread(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(
			[]byte(`{"id":5,"type":"story","author":"pg","title":"T","url":"https://a.example/",
"points":3,"created_at_i":1700000000,"children":[{"id":6,"type":"comment","author":"ann","text":"Hi",
"created_at_i":1700000100,"children":[]}]}`),
		)
	}))
	s, err := New(t.TempDir(), secrets.NewMemory(),
		Options{HTTPClient: srv.Client(), HNAlgoliaBase: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	th, err := s.GetHNThread(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if th.Comments != 1 || len(th.Replies) != 1 || th.Replies[0].Author != "ann" ||
		th.Link != "https://news.ycombinator.com/item?id=5" {
		t.Fatalf("thread = %+v", th)
	}
	srv.Close()
	if _, err := s.GetHNThread(context.Background(), 5); !errors.Is(err, ErrOffline) {
		t.Fatalf("with the server gone = %v, want ErrOffline", err)
	}
}

func TestReadArticle(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Header().
			Set("X-Frame-Options", "DENY")
			// what keeps it out of a frame doesn't matter here
		_, _ = w.Write([]byte(`<html><head><title>On frames</title></head><body><article>
<h1>On frames</h1><p>A first paragraph that is long enough to count as the article's own text, and then some more words.</p>
<p>A second paragraph, also with enough words in it to look like the body of an article.</p></article></body></html>`))
	}))
	s, err := New(t.TempDir(), secrets.NewMemory(), Options{HTTPClient: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.ReadArticle(context.Background(), srv.URL+"/post")
	if err != nil {
		t.Fatal(err)
	}
	if a.Title != "On frames" || !strings.Contains(a.Markdown, "second paragraph") {
		t.Fatalf("article = %+v", a)
	}
	srv.Close()
	if _, err := s.ReadArticle(context.Background(), srv.URL+"/post"); !errors.Is(err, ErrOffline) {
		t.Fatalf("with the server gone = %v, want ErrOffline", err)
	}
}
