package api

import (
	"context"
	"errors"
	"testing"
)

func TestSaveSEO(t *testing.T) {
	srv, url := seedFiles(t, map[string]string{
		"_config.yml":            "title: Blog\nurl: https://j.example.com\n",
		"_posts/2026-01-01-a.md": "---\ntitle: A\n---\n",
	})
	s, site := siteOn(t, url)
	st, err := s.GetSEO(site.ID)
	if err != nil || st.Generator != "jekyll" || st.Robots.State != "none" {
		t.Fatalf("seo = %+v, %v", st, err)
	}
	yes := true
	got, err := s.SaveSEO(
		context.Background(),
		site.ID,
		SEOEdit{Seen: st.Key, Change: SEOChange{Sitemap: &yes, Robots: true}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.Sitemap.State != "on" || got.Robots.State != "own" {
		t.Fatalf("after = %+v", got)
	}
	pushHeld(t, s, site.ID)
	if onServer(t, srv, "main", "robots.txt") == "" {
		t.Fatal("robots.txt not committed")
	}
	if _, err := s.SaveSEO(context.Background(), site.ID, SEOEdit{Seen: st.Key, Change: SEOChange{Robots: true}}); !errors.Is(
		err,
		ErrConflict,
	) {
		t.Fatalf("stale: %v", err)
	}
}
