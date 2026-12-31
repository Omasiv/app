package content

import (
	"errors"
	"io/fs"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/site"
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

// A picture that went on the site after the draft was begun is there when the draft is published, as the draft goes on top
// of the site as it is then.
func TestAsPublishedHasWhatTheSiteGotAfterTheDraftBegan(t *testing.T) {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	snap := Snapshot{
		Main: fstest.MapFS{
			"omasiv.yml":             file("version: 1\n"),
			"content/posts/old.md":   file("newer"),
			"content/posts/gone.md":  file("still here"),
			"content/posts/later.md": file("added later"),
			"public/images/shot.png": file("png"),
		},
		Drafts: []site.View{{
			Name:    "notes/one",
			Touched: []string{"content/notes/one.md", "content/posts/gone.md"},
			FS: fstest.MapFS{
				"omasiv.yml":             file("version: 1\n"),
				"content/posts/old.md":   file("older"),
				"content/posts/taken.md": file("removed from the site since"),
				"content/notes/one.md":   file("draft"),
			},
		}},
	}
	as, ok := snap.AsPublished("notes/one")
	if !ok {
		t.Fatal("the draft was not found")
	}
	for p, want := range map[string]string{
		"public/images/shot.png": "png", "content/posts/old.md": "newer", "content/notes/one.md": "draft",
	} {
		if b, err := fs.ReadFile(as.Main, p); err != nil || string(b) != want {
			t.Errorf("%s = %q, %v; want %q", p, b, err, want)
		}
		if st, err := fs.Stat(as.Main, p); err != nil || st.Size() != int64(len(want)) {
			t.Errorf("stat %s: %v", p, err)
		}
	}
	for _, p := range []string{"content/posts/gone.md", "content/posts/taken.md"} {
		if _, err := fs.Stat(as.Main, p); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: %v, want it to be missing", p, err)
		}
	}
	for dir, want := range map[string][]string{
		"content": {"notes", "posts"}, "content/posts": {"later.md", "old.md"}, "content/notes": {"one.md"},
	} {
		des, err := fs.ReadDir(as.Main, dir)
		var got []string
		for _, d := range des {
			got = append(got, d.Name())
		}
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("%s lists %v, %v; want %v", dir, got, err, want)
		}
	}
	if _, err := fs.ReadDir(as.Main, "nowhere"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a folder that is nowhere: %v", err)
	}
}
