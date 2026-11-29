package housekeeping

import (
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/reader"
)

func TestFeedsFrom(t *testing.T) {
	store := reader.NewStore(t.TempDir())
	a := reader.NewSource(reader.KindFeed, "https://a.example/feed", "A")
	b := reader.NewSource(reader.KindFeed, "https://b.example/feed", "B")
	old := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	newest := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	items := []reader.Item{
		{ID: "1", SourceID: a.ID, Published: old},
		{ID: "2", SourceID: a.ID, Published: newest},
	}
	if _, err := store.Merge(a.ID, items); err != nil {
		t.Fatal(err)
	}
	if err := store.MarkRead(items[0]); err != nil {
		t.Fatal(err)
	}

	feeds, err := FeedsFrom(store, []reader.Source{a, b})
	if err != nil {
		t.Fatal(err)
	}
	if len(feeds) != 2 {
		t.Fatalf("feeds = %d, want 2", len(feeds))
	}
	if feeds[0].Source.ID != a.ID || !feeds[0].Newest.Equal(newest) || feeds[0].Unread != 1 {
		t.Errorf("feed a = %+v; want newest %v and 1 unread", feeds[0], newest)
	}
	if feeds[1].Source.ID != b.ID || !feeds[1].Newest.IsZero() || feeds[1].Unread != 0 ||
		feeds[1].State.MovedTo != "" {
		t.Errorf("feed b = %+v; want zero values", feeds[1])
	}
}
