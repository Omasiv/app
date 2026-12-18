package reader

import (
	"errors"
	"testing"
)

func TestMergeAddsNewSourcesAndSkipsDuplicates(t *testing.T) {
	existing := []Source{NewSource(KindFeed, "https://a.example/feed.xml", "A")}
	existing[0].Paused = true
	incoming := []Source{
		NewSource(KindFeed, "https://a.example/feed.xml", "A from the file"),
		NewSource(KindFeed, "https://b.example/feed.xml", "B"),
		NewSource(KindFeed, "https://b.example/feed.xml", "B again"),
	}
	out, added, err := Merge(existing, incoming)
	if err != nil || added != 1 || len(out) != 2 {
		t.Fatalf("merge = %d sources, %d added, %v; want 2, 1, nil", len(out), added, err)
	}
	if out[0].Title != "A" || !out[0].Paused {
		t.Fatalf("the existing subscription changed: %+v", out[0])
	}
	if len(existing) != 1 {
		t.Fatal("merge changed the sources it was given")
	}
}

func TestMergeRefusesAnInvalidAddressAndChangesNothing(t *testing.T) {
	existing := []Source{NewSource(KindFeed, "https://a.example/feed.xml", "A")}
	incoming := []Source{
		NewSource(KindFeed, "https://b.example/feed.xml", "B"),
		NewSource(KindFeed, "ftp://c.example/feed.xml", "C"),
	}
	out, added, err := Merge(existing, incoming)
	if !errors.Is(err, ErrAddress) || out != nil || added != 0 {
		t.Fatalf("merge = %v, %d, %v; want ErrAddress and nothing", out, added, err)
	}
}
