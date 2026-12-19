package sitecopy

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
	"github.com/go-git/go-git/v5/plumbing"
)

var author = repo.Signature{Name: "Test", Email: "t@example.com", When: time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)}
var at = time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)

var seeds struct {
	sync.Mutex
	n int
}

const sourceConfig = `version: 1
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    fields:
      - {name: title, type: string}
      - {name: tags, type: list, of: string}
      - {name: description, type: string}
      - {name: body, type: markdown}
`

const destConfig = `version: 1
collections:
  - name: notes
    path: content/notes
    filename: "{slug}.md"
    fields:
      - {name: title, type: string}
      - {name: tags, type: list, of: string}
      - {name: summary, type: string}
      - {name: body, type: markdown}
`

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func openSite(t *testing.T, files map[string][]byte) *site.Site {
	t.Helper()
	seeds.Lock()
	seeds.n++
	name := fmt.Sprintf("sitecopy-%d", seeds.n)
	seeds.Unlock()
	url := testgit.New(t).InitBare(name)
	src := t.TempDir()
	gitIn(t, src, "init", "-q", "-b", "main")
	for p, c := range files {
		full := filepath.Join(src, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, c, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, src, "add", "-A")
	gitIn(t, src, "commit", "-q", "-m", "seed")
	gitIn(t, src, "push", "-q", url, "main")
	r, err := repo.Clone(context.Background(), url, filepath.Join(t.TempDir(), "clone.git"), repo.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s, err := site.New(r, site.Config{Branch: "main", Prefix: "omasiv"})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func snapOf(t *testing.T, s *site.Site) content.Snapshot {
	t.Helper()
	snap, err := content.Current(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

func collection(t *testing.T, snap content.Snapshot, name string) schema.Collection {
	t.Helper()
	c, err := content.FindCollection(snap.Main, name)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

const post = "---\ntitle: Hello\ntags: [go, tools]\ndescription: A greeting\n---\nSome **text**.\n"

// pair is a source site with one post, and a destination site with one note collection.
func pair(t *testing.T, postBody string) (src, dst *site.Site) {
	t.Helper()
	src = openSite(t, map[string][]byte{"omasiv.yml": []byte(sourceConfig), "content/posts/hello.md": []byte(postBody)})
	dst = openSite(t, map[string][]byte{"omasiv.yml": []byte(destConfig)})
	return src, dst
}

func TestPrepareSuggestsMappingsAndWritesNothing(t *testing.T) {
	ctx := context.Background()
	src, dst := pair(t, post)
	srcSnap, dstSnap := snapOf(t, src), snapOf(t, dst)
	before := dstSnap.Rev
	p, err := Prepare(ctx, srcSnap, collection(t, srcSnap, "posts"), "content/posts/hello.md", dstSnap, collection(t, dstSnap, "notes"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Blocked() {
		t.Fatalf("a plain post is blocked: %+v", p.Diagnostics)
	}
	want := map[string]string{"title": "title", "tags": "tags", "body": "body"}
	got := map[string]string{}
	for _, m := range p.Suggested {
		got[m.Destination] = m.Source
	}
	if len(got) != len(want) || got["title"] != "title" || got["tags"] != "tags" || got["body"] != "body" {
		t.Fatalf("suggested = %+v", p.Suggested)
	}
	if _, ok := got["summary"]; ok {
		t.Fatal("summary has no source field of that name and must not be guessed from description")
	}
	if p.Initial["title"] != "Hello" {
		t.Fatalf("initial = %+v", p.Initial)
	}
	if after := snapOf(t, dst).Rev; after != before || len(snapOf(t, dst).Drafts) != 0 {
		t.Fatal("a review wrote to the destination")
	}
}

func TestCreateRecordsADraftWithTheMappedValues(t *testing.T) {
	ctx := context.Background()
	src, dst := pair(t, post)
	srcSnap, dstSnap := snapOf(t, src), snapOf(t, dst)
	srcColl, dstColl := collection(t, srcSnap, "posts"), collection(t, dstSnap, "notes")
	p, err := Prepare(ctx, srcSnap, srcColl, "content/posts/hello.md", dstSnap, dstColl)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := Create(dst, srcSnap, srcColl, "content/posts/hello.md", dstSnap, dstColl, p.Revs, "hello",
		p.Suggested, map[string]any{"summary": "Edited summary"}, author, at)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Draft != "notes/hello" {
		t.Fatalf("draft = %q", saved.Draft)
	}
	after := snapOf(t, dst)
	e, err := content.Open(after, collection(t, after, "notes"), "content/notes/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	if e.Fields["title"] != "Hello" || e.Fields["summary"] != "Edited summary" || !strings.Contains(e.Body, "Some **text**.") {
		t.Fatalf("copied entry = %+v body=%q", e.Fields, e.Body)
	}
	if len(after.Drafts) != 1 {
		t.Fatalf("destination drafts = %d, want 1", len(after.Drafts))
	}
	// The source is not changed by a copy.
	if snapOf(t, src).Rev != srcSnap.Rev || len(snapOf(t, src).Drafts) != 0 {
		t.Fatal("the copy changed the source")
	}
}

func TestBlockedEntriesAreReviewedAndRefused(t *testing.T) {
	ctx := context.Background()
	cases := map[string]string{
		"image":         "---\ntitle: Hello\n---\nA ![cat](cat.png).\n",
		"relative link": "---\ntitle: Hello\n---\nSee [the other](/blog/other/).\n",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			src, dst := pair(t, body)
			srcSnap, dstSnap := snapOf(t, src), snapOf(t, dst)
			srcColl, dstColl := collection(t, srcSnap, "posts"), collection(t, dstSnap, "notes")
			p, err := Prepare(ctx, srcSnap, srcColl, "content/posts/hello.md", dstSnap, dstColl)
			if err != nil {
				t.Fatal(err)
			}
			if !p.Blocked() {
				t.Fatalf("not blocked: %+v", p.Diagnostics)
			}
			_, err = Create(dst, srcSnap, srcColl, "content/posts/hello.md", dstSnap, dstColl, p.Revs, "hello", p.Suggested, nil, author, at)
			if !errors.Is(err, repo.ErrInvalid) {
				t.Fatalf("err = %v, want ErrInvalid", err)
			}
			if len(snapOf(t, dst).Drafts) != 0 {
				t.Fatal("a blocked copy wrote a draft")
			}
		})
	}
}

func TestExternalLinksAreNotBlocked(t *testing.T) {
	ctx := context.Background()
	src, dst := pair(t, "---\ntitle: Hello\n---\nSee [the site](https://example.org/) and [top](#top).\n")
	srcSnap, dstSnap := snapOf(t, src), snapOf(t, dst)
	p, err := Prepare(ctx, srcSnap, collection(t, srcSnap, "posts"), "content/posts/hello.md", dstSnap, collection(t, dstSnap, "notes"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Blocked() {
		t.Fatalf("external links block the copy: %+v", p.Diagnostics)
	}
}

func TestCreateRefusesAMovedSiteAndATakenSlug(t *testing.T) {
	ctx := context.Background()
	src, dst := pair(t, post)
	srcSnap, dstSnap := snapOf(t, src), snapOf(t, dst)
	srcColl, dstColl := collection(t, srcSnap, "posts"), collection(t, dstSnap, "notes")
	p, err := Prepare(ctx, srcSnap, srcColl, "content/posts/hello.md", dstSnap, dstColl)
	if err != nil {
		t.Fatal(err)
	}
	// The destination publishes a change after the review.
	if _, err := dst.CommitPublished(ctx, plumbing.NewHash(dstSnap.Rev), []repo.Change{
		{Path: "content/notes/other.md", Content: []byte("---\ntitle: Other\n---\nX.\n")},
	}, "Publish other", author); err != nil {
		t.Fatal(err)
	}
	_, err = Create(dst, srcSnap, srcColl, "content/posts/hello.md", snapOf(t, dst), dstColl, p.Revs, "hello", p.Suggested, nil, author, at)
	if !errors.Is(err, repo.ErrStale) {
		t.Fatalf("moved destination: err = %v, want ErrStale", err)
	}
	// With the current revisions, a slug the destination already has is refused by the content layer, and writes nothing.
	fresh := snapOf(t, dst)
	p2, err := Prepare(ctx, srcSnap, srcColl, "content/posts/hello.md", fresh, collection(t, fresh, "notes"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dst.CommitPublished(ctx, plumbing.NewHash(fresh.Rev), []repo.Change{
		{Path: "content/notes/hello.md", Content: []byte("---\ntitle: Taken\n---\nX.\n")},
	}, "Publish hello", author); err != nil {
		t.Fatal(err)
	}
	now := snapOf(t, dst)
	_, err = Create(dst, srcSnap, srcColl, "content/posts/hello.md", now, collection(t, now, "notes"), Revs{Source: srcSnap.Rev, Destination: now.Rev, Base: p2.Revs.Base}, "hello", p2.Suggested, nil, author, at)
	var conflict *content.ConflictError
	if err == nil || !errors.As(err, &conflict) {
		t.Fatalf("taken slug: err = %v, want a content conflict", err)
	}
	if len(snapOf(t, dst).Drafts) != 0 {
		t.Fatal("a refused copy wrote a draft")
	}
}
