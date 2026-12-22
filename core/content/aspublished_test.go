package content

import (
	"io/fs"
	"testing"
)

func TestAsPublishedReadsTheDraftsFiles(t *testing.T) {
	_, snap, _ := publishFixture(t)
	if _, err := fs.ReadFile(snap.Main, "content/posts/new.md"); err == nil {
		t.Fatal("the publish branch should not have the draft's entry")
	}
	as, ok := snap.AsPublished("posts/new")
	if !ok {
		t.Fatal("the draft was not found")
	}
	if b, err := fs.ReadFile(as.Main, "content/posts/new.md"); err != nil || len(b) == 0 {
		t.Fatalf("the draft's entry: %v", err)
	}
	if _, err := fs.ReadFile(as.Main, "content/posts/hello.md"); err != nil {
		t.Fatalf("a file the draft did not change: %v", err)
	}
	if as.Touched("content/posts/new.md") {
		t.Fatal("the draft read as published should not count as changing its own entry")
	}
	if _, ok := snap.AsPublished("nope"); ok {
		t.Fatal("an unknown draft was found")
	}
}
