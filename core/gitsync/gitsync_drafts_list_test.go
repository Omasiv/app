package gitsync_test

import (
	"context"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
)

func saveDraft(t *testing.T, r *gitsync.Repo, name string, files map[string]string) string {
	t.Helper()
	ch := gitsync.Change{
		Message: "draft: " + name,
		Author:  who("desktop"),
		Files:   map[string][]byte{},
	}
	for p, c := range files {
		ch.Files[p] = []byte(c)
	}
	rev, err := r.SaveDraft(context.Background(), name, ch)
	if err != nil {
		t.Fatalf("SaveDraft %s: %v", name, err)
	}
	mustPush(t, r) // saved and synced: most tests want the draft on the host
	return rev
}

// mustPush sends the repo's unsynced drafts and fails on any block.
func mustPush(t *testing.T, r *gitsync.Repo) {
	t.Helper()
	res, err := r.PushDrafts(context.Background())
	if err != nil || len(res.Blocked) != 0 {
		t.Fatalf("PushDrafts: %+v, %v", res, err)
	}
}

func TestListDraftsEmpty(t *testing.T) {
	_, url := seed(t)
	got, err := device(t, url).ListDrafts()
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("ListDrafts = %#v, %v; want an empty, non-nil list", got, err)
	}
}

func TestListDraftsAfterSaves(t *testing.T) {
	_, url := seed(t)
	r := device(t, url)
	main := mustRev(t)(r.MainRev())
	revA := saveDraft(
		t,
		r,
		"posts/a",
		map[string]string{"content/posts/a.md": "---\ntitle: A\n---\n", "static/a.jpg": "x"},
	)
	saveDraft(t, r, "pages/b", map[string]string{"content/pages/b.md": "---\ntitle: B\n---\n"})
	got, err := r.ListDrafts()
	if err != nil || len(got) != 2 {
		t.Fatalf("ListDrafts = %+v, %v", got, err)
	}
	if got[0].Name != "pages/b" || got[1].Name != "posts/a" {
		t.Fatalf("names = %s, %s; want sorted", got[0].Name, got[1].Name)
	}
	a := got[1]
	if a.Rev != revA || a.Rev != mustRev(t)(r.DraftRev("posts/a")) || a.Base != main ||
		strings.Join(a.Touched, ",") != "content/posts/a.md,static/a.jpg" || a.When.IsZero() {
		t.Fatalf("posts/a = %+v (main %s)", a, main)
	}
}

func TestListDraftsSeesOtherDevice(t *testing.T) {
	_, url := seed(t)
	a, b := device(t, url), device(t, url)
	saveDraft(t, b, "posts/from-b", map[string]string{"content/posts/from-b.md": "x"})
	if got, _ := a.ListDrafts(); len(got) != 0 {
		t.Fatalf("listed before fetching: %+v", got)
	}
	if err := a.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got, err := a.ListDrafts(); err != nil || len(got) != 1 || got[0].Name != "posts/from-b" {
		t.Fatalf("after Fetch = %+v, %v", got, err)
	}
}

func TestListDraftsDropsPublished(t *testing.T) {
	_, url := seed(t)
	r := device(t, url)
	saveDraft(t, r, "posts/a", map[string]string{"content/posts/a.md": "x"})
	saveDraft(t, r, "posts/b", map[string]string{"content/posts/b.md": "y"})
	if _, err := r.Publish(context.Background(), "posts/a", draftRev(t, r, "posts/a"), "Publish a", who("desktop")); err != nil {
		t.Fatal(err)
	}
	if err := r.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got, err := r.ListDrafts(); err != nil || len(got) != 1 || got[0].Name != "posts/b" {
		t.Fatalf("after publishing posts/a = %+v, %v", got, err)
	}
}

func TestListDraftsIgnoresOtherBranches(t *testing.T) {
	s, url := seed(t)
	w := t.TempDir()
	cli(t, w, "clone", url, ".")
	cli(t, w, "push", "origin", "HEAD:refs/heads/feature/x")
	cli(t, w, "push", "origin", "HEAD:refs/heads/"+prefix+"/other")
	_ = s
	r := device(t, url)
	if got, err := r.ListDrafts(); err != nil || len(got) != 0 {
		t.Fatalf("ListDrafts with only non-draft branches = %+v, %v", got, err)
	}
}
