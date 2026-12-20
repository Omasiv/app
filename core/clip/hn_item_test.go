package clip

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHNItemID(t *testing.T) {
	tests := []struct {
		url string
		id  int
		ok  bool
	}{
		{"https://news.ycombinator.com/item?id=42", 42, true},
		{"http://www.news.ycombinator.com/item?id=7", 7, true},
		{"https://news.ycombinator.com/item?id=abc", 0, false},
		{"https://news.ycombinator.com/news", 0, false},
		{"https://example.com/item?id=1", 0, false},
	}
	for _, tt := range tests {
		id, ok := HNItemID(tt.url)
		if id != tt.id || ok != tt.ok {
			t.Errorf("HNItemID(%q) = %d, %v; want %d, %v", tt.url, id, ok, tt.id, tt.ok)
		}
	}
}

func TestResolveHN(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/item/42.json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":42,"type":"story","title":"T","url":"https://a.example/p"}`))
	})
	mux.HandleFunc("/item/43.json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":43,"type":"story","title":"Ask HN: X","text":"Why?"}`))
	})
	mux.HandleFunc("/item/44.json", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`null`)) })
	srv := httptest.NewServer(mux)
	defer srv.Close()
	ctx := context.Background()

	got, err := ResolveHN(ctx, srv.Client(), srv.URL, 42)
	if err != nil {
		t.Fatal(err)
	}
	if want := (HNItem{Title: "T", URL: "https://a.example/p", Discussion: "https://news.ycombinator.com/item?id=42"}); got != want {
		t.Errorf("story = %+v, want %+v", got, want)
	}
	got, err = ResolveHN(ctx, srv.Client(), srv.URL, 43)
	if err != nil {
		t.Fatal(err)
	}
	if want := (HNItem{Title: "Ask HN: X", URL: "https://news.ycombinator.com/item?id=43", Text: "Why?"}); got != want {
		t.Errorf("ask = %+v, want %+v", got, want)
	}
	for _, id := range []int{44, 45} {
		if _, err := ResolveHN(ctx, srv.Client(), srv.URL, id); err == nil {
			t.Errorf("item %d resolved, want an error", id)
		}
	}
}
