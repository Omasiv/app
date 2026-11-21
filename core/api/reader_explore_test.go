package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/webxsid/pressroom/core/explore"
	"github.com/webxsid/pressroom/core/secrets"
)

func exploreService(t *testing.T) *Service {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/photo.opml", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(
			w,
			`<opml version="1.0"><body><outline text="Film"><outline type="rss" text="A" xmlUrl="https://a.example/feed"/></outline><outline type="rss" text="B" xmlUrl="https://b.example/rss"/></body></opml>`,
		)
	})
	mux.HandleFunc(
		"/xrpc/com.atproto.sync.listReposByCollection",
		func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"repos":[]}`)
		},
	)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	s, err := New(t.TempDir(), secrets.NewMemory(), Options{
		HTTPClient: srv.Client(), ExploreRelay: srv.URL,
		ExploreSources: []explore.Source{
			{ID: "photo", Title: "Photo", URL: srv.URL + "/photo.opml"},
			{ID: "dead", Title: "Dead", URL: srv.URL + "/missing.opml"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestExploreListsAndFollowing(t *testing.T) {
	s := exploreService(t)
	ctx := context.Background()
	if got := s.ListExploreSources(); len(got) != 2 || got[0].ID != "photo" {
		t.Fatalf("sources = %+v", got)
	}
	l, err := s.GetExploreSource(ctx, "photo", false)
	if err != nil || len(l.Feeds) != 2 || l.Feeds[0].Category != "Film" || l.Feeds[0].Followed ||
		l.Stale {
		t.Fatalf("list = %+v, %v", l, err)
	}
	items := []SubscribeInput{
		{Kind: l.Feeds[0].Kind, URL: l.Feeds[0].URL, Title: l.Feeds[0].Title},
		{Kind: "feed", URL: "https://b.example/rss", Title: "B"},
	}
	if n, err := s.FollowFeeds(ctx, items, "Photography"); err != nil || n != 2 {
		t.Fatalf("FollowFeeds = %d, %v", n, err)
	}
	if n, _ := s.FollowFeeds(ctx, items, "Photography"); n != 0 {
		t.Fatalf("following again added %d", n)
	}
	l, _ = s.GetExploreSource(ctx, "photo", false)
	if !l.Feeds[0].Followed || !l.Feeds[1].Followed {
		t.Fatalf("followed flags = %+v", l.Feeds)
	}
	subs, _ := s.ListFeedSources()
	if len(subs) != 2 || subs[0].Folder != "Photography" {
		t.Fatalf("subscriptions = %+v", subs)
	}
}

func TestExploreErrors(t *testing.T) {
	s := exploreService(t)
	ctx := context.Background()
	if _, err := s.GetExploreSource(ctx, "nope", false); err == nil {
		t.Fatal("unknown list must fail")
	}
	if _, err := s.GetExploreSource(ctx, "dead", false); err == nil {
		t.Fatal("a missing list must fail")
	}
	if _, err := s.FollowFeeds(ctx, []SubscribeInput{{Kind: "rss", URL: "x"}}, ""); err == nil {
		t.Fatal("unknown kind must fail")
	}
	if p, err := s.ExploreDirectory(ctx, ""); err != nil || len(p.Publications) != 0 ||
		p.Next != "" {
		t.Fatalf("directory = %+v, %v", p, err)
	}
}
