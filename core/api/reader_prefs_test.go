package api

import (
	"context"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/reader"
)

func subscribed(t *testing.T) (*Service, FeedSource) {
	t.Helper()
	s, web := feedService(t)
	src, err := s.Subscribe(
		context.Background(),
		SubscribeInput{Kind: "feed", URL: web + "/feed.xml"},
	)
	if err != nil {
		t.Fatal(err)
	}
	return s, src
}

func TestFeedOptionsAndRefreshSkipping(t *testing.T) {
	s, src := subscribed(t)
	ctx := context.Background()
	if err := s.SetFeedOptions(ctx, src.ID, FeedOptions{Readable: true, EveryMinutes: 90}); err != nil {
		t.Fatal(err)
	}
	got, _ := s.ListFeedSources()
	if got[0].Options != (FeedOptions{Readable: true, EveryMinutes: 90}) {
		t.Fatalf("options = %+v", got[0].Options)
	}
	if got[0].LastPost.IsZero() {
		t.Fatal("no last post")
	}
	// Just fetched, every 90 minutes: refreshing everything skips it; naming it fetches.
	if out, _ := s.RefreshFeeds(ctx, nil); len(out) != 0 {
		t.Fatalf("a feed that isn't due was fetched: %+v", out)
	}
	if out, _ := s.RefreshFeeds(ctx, []string{src.ID}); len(out) != 1 {
		t.Fatalf("a named feed wasn't fetched: %+v", out)
	}
	if err := s.SetFeedOptions(ctx, src.ID, FeedOptions{Paused: true}); err != nil {
		t.Fatal(err)
	}
	if out, _ := s.RefreshFeeds(ctx, nil); len(out) != 0 {
		t.Fatalf("a paused feed was fetched: %+v", out)
	}
	if err := s.SetFeedOptions(ctx, "nope", FeedOptions{}); err == nil {
		t.Fatal("options for an unknown feed")
	}
}

func TestReaderFiltersHidePosts(t *testing.T) {
	s, src := subscribed(t)
	ctx := context.Background()
	if err := s.SaveReaderFilters(ctx, ReaderFilters{Words: []string{" WeekNotes ", "weeknotes"}}); err != nil {
		t.Fatal(err)
	}
	f, _ := s.GetReaderFilters()
	if len(f.Words) != 1 || f.Words[0] != "weeknotes" {
		t.Fatalf("filters = %+v", f)
	}
	items, _ := s.ListFeedItems(FeedItemQuery{})
	if len(items) != 1 || items[0].Title != "Owning your words" {
		t.Fatalf("items = %+v", items)
	}
	if got, _ := s.ListFeedSources(); got[0].Unread != 1 || got[0].ID != src.ID {
		t.Fatalf("a muted post counted as unread: %+v", got)
	}
	if err := s.SaveReaderFilters(ctx, ReaderFilters{Domains: []string{"https://www.fn.example/"}}); err != nil {
		t.Fatal(err)
	}
	if items, _ := s.ListFeedItems(FeedItemQuery{}); len(items) != 0 {
		t.Fatalf("a muted domain still shows: %+v", items)
	}
}

func TestMuterHNPointsAndWords(t *testing.T) {
	m := newMuter(ReaderFilters{Words: []string{"ai"}, MinHNPoints: 50})
	hn := func(p string) reader.Item {
		return reader.Item{
			Title:   "x",
			Summary: "Comments URL: https://news.ycombinator.com/item?id=1 Points: " + p,
		}
	}
	if !m.muted(hn("12")) || m.muted(hn("80")) {
		t.Fatal("HN points")
	}
	if m.muted(reader.Item{Title: "Maintaining a fork"}) ||
		!m.muted(reader.Item{Title: "On AI, again"}) {
		t.Fatal("words should match whole words only")
	}
	if p, ok := hnPoints(hn("80")); !ok || p != 80 {
		t.Fatal("points")
	}
}

func TestMarkFeedsReadBefore(t *testing.T) {
	s, src := subscribed(t)
	// The feed's posts are on Nov 18 and Nov 19: mark the older one.
	if err := s.MarkFeedsReadBefore(src.ID, "", time.Date(2026, 11, 19, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	items, _ := s.ListFeedItems(FeedItemQuery{UnreadOnly: true})
	if len(items) != 1 || items[0].Title != "Owning your words" {
		t.Fatalf("unread = %+v", items)
	}
	if items[0].Words == 0 {
		t.Fatal("no word count")
	}
}
