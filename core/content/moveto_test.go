package content

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

const twoCollectionsYAML = `version: 1
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    url: /blog/{slug}/
    fields:
      - {name: title, type: string}
      - {name: body, type: markdown}
  - name: notes
    path: content/notes
    filename: "{year}-{fields.title}.md"
    fields:
      - {name: title, type: string}
      - {name: body, type: markdown}
`

func twoCollectionSite(t *testing.T) (*testgit.Server, string) {
	t.Helper()
	srv := testgit.New(t)
	url, _ := seedCommits(t, srv, withFiles(fstest.MapFS{"omasiv.yml": {Data: []byte(twoCollectionsYAML)}}))
	return srv, url
}

func TestMoveToPutsAnEntryInAnotherCollection(t *testing.T) {
	_, url := twoCollectionSite(t)
	s := openSite(t, url)
	posts := mustCollection(t, blog())
	sc, err := schema.Load(snapFor(t, s).Main)
	if err != nil {
		t.Fatal(err)
	}
	notes, err := CollectionNamed(sc.Collections, "notes")
	if err != nil {
		t.Fatal(err)
	}
	snap := snapFor(t, s)
	if _, err := MoveTo(s, snap, posts, notes, "content/posts/hello.md", "Hello Again", snap.Rev, nowT, author); err != nil {
		t.Fatalf("MoveTo: %v", err)
	}
	after := snapFor(t, s)
	moved, err := Open(after, notes, "content/notes/2026-hello.md")
	if err != nil {
		t.Fatalf("the moved entry: %v", err)
	}
	if moved.Source != "draft" || moved.Ref.Collection != "notes" || !strings.Contains(moved.Body, "Old body") {
		t.Fatalf("moved = %+v", moved)
	}
	old, err := Open(after, posts, "content/posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	if old.Pending != "delete" {
		t.Fatalf("the old path should show as deleted, pending %q", old.Pending)
	}
}

func TestMoveToRefusesADifferentFrontMatterFormat(t *testing.T) {
	_, url := twoCollectionSite(t)
	s := openSite(t, url)
	posts := mustCollection(t, blog())
	other := posts
	other.Name = "elsewhere"
	other.Path = "content/elsewhere"
	other.Format = schema.JSONFrontmatter
	snap := snapFor(t, s)
	_, err := MoveTo(s, snap, posts, other, "content/posts/hello.md", "x", snap.Rev, nowT, author)
	if !errors.Is(err, repo.ErrInvalid) {
		t.Fatalf("a different format = %v", err)
	}
}

func TestNewEntryNameUsesFieldsAndDate(t *testing.T) {
	_, url := twoCollectionSite(t)
	s := openSite(t, url)
	sc, err := schema.Load(snapFor(t, s).Main)
	if err != nil {
		t.Fatal(err)
	}
	notes, err := CollectionNamed(sc.Collections, "notes")
	if err != nil {
		t.Fatal(err)
	}
	snap := snapFor(t, s)
	if _, err := New(s, snap, notes, "ignored", map[string]any{"title": "Fresh Post"}, "Body", nowT, author); err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := Open(snapFor(t, s), notes, "content/notes/2026-fresh-post.md"); err != nil {
		t.Fatalf("the new file is not where the pattern says: %v", err)
	}
	if _, err := New(s, snapFor(t, s), notes, "x", map[string]any{}, "", nowT, author); !errors.Is(err, repo.ErrInvalid) {
		t.Fatalf("a missing field = %v", err)
	}
}

// In its own collection an entry is renamed: it keeps its folder, date and extension, or its folder's index file
// (ADR 0222).
func TestMoveToTheSameCollectionRenames(t *testing.T) {
	const post = "---\ntitle: A\n---\nText\n"
	for from, want := range map[string]string{
		"content/posts/hello.md":                 "content/posts/hello-again.md",
		"content/posts/2024-01-02-old.md":        "content/posts/2024-01-02-hello-again.md",
		"content/posts/trip/index.md":            "content/posts/hello-again/index.md",
		"content/posts/2024-01-03-long.markdown": "content/posts/2024-01-03-hello-again.markdown",
	} {
		t.Run(from, func(t *testing.T) {
			srv := testgit.New(t)
			files := withFiles(bundleSet("Pictures.", "PNG"))
			if _, ok := files[from]; !ok {
				files[from] = &fstest.MapFile{Data: []byte(post)}
			}
			url, _ := seedCommits(t, srv, files)
			s := openSite(t, url)
			c := mustCollection(t, blog())
			snap := snapFor(t, s)
			saved, err := MoveTo(s, snap, c, c, from, "Hello Again", snap.Rev, nowT, author)
			if err != nil || saved.Path != want {
				t.Fatalf("path = %q, %v; want %q", saved.Path, err, want)
			}
			if _, err := Open(snapFor(t, s), c, want); err != nil {
				t.Fatal(err)
			}
			if _, err := MoveTo(s, snap, c, c, from, " ", snap.Rev, nowT, author); !errors.Is(err, repo.ErrInvalid) {
				t.Fatalf("a blank name = %v", err)
			}
		})
	}
}
