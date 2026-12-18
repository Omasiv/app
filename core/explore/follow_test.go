package explore

import (
	"testing"

	"github.com/Omasiv/app/core/reader"
)

func TestFollowAddsOnceAndSkipsWhatIsFollowed(t *testing.T) {
	feeds := []reader.Source{
		reader.NewSource(reader.KindFeed, "https://a.example/feed", "A"),
		reader.NewSource(reader.KindFeed, "https://b.example/rss", "B"),
	}
	next, n, err := Follow(nil, feeds, "Photo")
	if err != nil || n != 2 || len(next) != 2 || next[0].Folder != "Photo" {
		t.Fatalf("first follow: %+v, %d, %v", next, n, err)
	}
	again, n, err := Follow(next, feeds, "Photo")
	if err != nil || n != 0 || len(again) != 2 {
		t.Fatalf("second follow: %+v, %d, %v", again, n, err)
	}
}

func TestFollowRefusesABadAddress(t *testing.T) {
	feeds := []reader.Source{
		reader.NewSource(reader.KindFeed, "https://a.example/feed", "A"),
		reader.NewSource(reader.KindFeed, "not a url", "Bad"),
	}
	if _, _, err := Follow(nil, feeds, ""); err == nil {
		t.Fatal("a bad address was accepted")
	}
}
