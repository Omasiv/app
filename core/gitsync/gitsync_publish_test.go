package gitsync_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
)

func draftRev(t *testing.T, r *gitsync.Repo, name string) string {
	t.Helper()
	rev, err := r.DraftRev(name)
	if err != nil {
		t.Fatalf("DraftRev(%s): %v", name, err)
	}
	return rev
}

func conflictKind(t *testing.T, err error, want gitsync.ConflictKind) *gitsync.ConflictError {
	t.Helper()
	var ce *gitsync.ConflictError
	if !errors.Is(err, gitsync.ErrConflict) || !errors.As(err, &ce) || ce.Kind != want {
		t.Fatalf("err = %v, want ConflictError %q", err, want)
	}
	return ce
}

func serverRef(t *testing.T, url string, s interface{ Dir(string) string }, ref string) string {
	t.Helper()
	out := cli(t, s.Dir("site"), "for-each-ref", "--format=%(objectname)", "refs/heads/"+ref)
	return out
}

func TestPublishStaleDraft(t *testing.T) {
	s, url := seed(t)
	a, b := device(t, url), device(t, url)
	ctx := context.Background()
	saveDraft(t, a, "posts/hello", map[string]string{"content/posts/hello.md": "a\n"})
	seen := draftRev(t, a, "posts/hello")

	if err := b.Fetch(ctx); err != nil {
		t.Fatal(err)
	}
	newer, err := b.SaveDraft(ctx, "posts/hello", gitsync.Change{
		Base: draftRev(t, b, "posts/hello"), Message: "b", Author: who("phone"),
		Files: map[string][]byte{"content/posts/hello.md": []byte("b\n")},
	})
	if err != nil {
		t.Fatal(err)
	}
	mustPush(t, b)
	mainBefore := serverRef(t, url, s, "main")
	_, err = a.Publish(ctx, "posts/hello", seen, "Publish", who("desktop"))
	conflictKind(t, err, gitsync.ConflictStale)
	if !strings.Contains(err.Error(), "changed since it was opened") {
		t.Fatalf("message = %q", err)
	}
	if serverRef(t, url, s, "main") != mainBefore ||
		serverRef(t, url, s, prefix+"/drafts/posts/hello") != newer {
		t.Fatal("refs changed on a stale publish")
	}
}

func TestPublishMainTouchedSamePath(t *testing.T) {
	_, url := seed(t)
	a, b := device(t, url), device(t, url)
	ctx := context.Background()
	saveDraft(t, a, "posts/post-1", map[string]string{"content/posts/post-1.md": "draft\n"})
	if _, err := b.CommitToMain(ctx, gitsync.Change{
		Base: mustRev(t)(b.MainRev()), Message: "e", Author: who("phone"),
		Files: map[string][]byte{"content/posts/post-1.md": []byte("phone\n")},
	}); err != nil {
		t.Fatal(err)
	}
	_, err := a.Publish(
		ctx,
		"posts/post-1",
		draftRev(t, a, "posts/post-1"),
		"Publish",
		who("desktop"),
	)
	ce := conflictKind(t, err, gitsync.ConflictPath)
	if ce.Path != "content/posts/post-1.md" ||
		!strings.Contains(err.Error(), "content/posts/post-1.md") {
		t.Fatalf("conflict = %+v", ce)
	}
}

func TestPublishPushFails(t *testing.T) {
	s, url := seed(t)
	a := device(t, url)
	ctx := context.Background()
	saveDraft(t, a, "posts/hello", map[string]string{"content/posts/hello.md": "a\n"})
	rev := draftRev(t, a, "posts/hello")
	mainBefore := serverRef(t, url, s, "main")

	s.FailNextPush()
	if _, err := a.Publish(ctx, "posts/hello", rev, "Publish", who("desktop")); err == nil {
		t.Fatal("publish succeeded through a failed push")
	}
	if serverRef(t, url, s, "main") != mainBefore ||
		serverRef(t, url, s, prefix+"/drafts/posts/hello") != rev {
		t.Fatal("refs changed by a failed push")
	}
	if _, err := a.Publish(ctx, "posts/hello", rev, "Publish", who("desktop")); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if serverFile(t, s, "main", "content/posts/hello.md") != "a" {
		t.Fatal("retry did not publish")
	}
}

func TestDiscardDraft(t *testing.T) {
	s, url := seed(t)
	a := device(t, url)
	ctx := context.Background()
	saveDraft(t, a, "posts/hello", map[string]string{"content/posts/hello.md": "a\n"})
	if err := a.DiscardDraft(ctx, "posts/hello", draftRev(t, a, "posts/hello")); err != nil {
		t.Fatal(err)
	}
	if serverRef(t, url, s, prefix+"/drafts/posts/hello") != "" {
		t.Fatal("draft branch still on the server")
	}
	if err := a.Fetch(ctx); err != nil {
		t.Fatal(err)
	}
	if got, _ := a.ListDrafts(); len(got) != 0 {
		t.Fatalf("drafts = %+v", got)
	}
}

func TestDiscardStale(t *testing.T) {
	s, url := seed(t)
	a, b := device(t, url), device(t, url)
	ctx := context.Background()
	saveDraft(t, a, "posts/hello", map[string]string{"content/posts/hello.md": "a\n"})
	seen := draftRev(t, a, "posts/hello")
	b.Fetch(ctx)
	newer, err := b.SaveDraft(ctx, "posts/hello", gitsync.Change{
		Base: draftRev(t, b, "posts/hello"), Message: "b", Author: who("phone"),
		Files: map[string][]byte{"content/posts/hello.md": []byte("b\n")},
	})
	if err != nil {
		t.Fatal(err)
	}
	mustPush(t, b)
	conflictKind(t, a.DiscardDraft(ctx, "posts/hello", seen), gitsync.ConflictStale)
	if serverRef(t, url, s, prefix+"/drafts/posts/hello") != newer {
		t.Fatal("draft changed by a stale discard")
	}
}

func TestDiscardMissing(t *testing.T) {
	_, url := seed(t)
	a := device(t, url)
	if err := a.DiscardDraft(context.Background(), "posts/nope", "0123"); !errors.Is(
		err,
		gitsync.ErrNotFound,
	) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestRestartDraft(t *testing.T) {
	s, url := seed(t)
	a, b := device(t, url), device(t, url)
	ctx := context.Background()
	saveDraft(t, a, "posts/post-1", map[string]string{"content/posts/post-1.md": "draft\n"})
	moved, err := b.CommitToMain(ctx, gitsync.Change{
		Base: mustRev(t)(b.MainRev()), Message: "e", Author: who("phone"),
		Files: map[string][]byte{
			"content/posts/post-1.md": []byte("phone\n"),
			"content/posts/post-2.md": []byte("other\n"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	rev, err := a.RestartDraft(
		ctx,
		"posts/post-1",
		draftRev(t, a, "posts/post-1"),
		moved,
		"Keep my draft",
		who("desktop"),
	)
	if err != nil {
		t.Fatalf("RestartDraft: %v", err)
	}
	drafts, _ := a.ListDrafts()
	if len(drafts) != 1 || drafts[0].Rev != rev || drafts[0].Base != moved ||
		strings.Join(drafts[0].Touched, ",") != "content/posts/post-1.md" {
		t.Fatalf("drafts = %+v, want base %s", drafts, moved)
	}
	if serverFile(t, s, rev, "content/posts/post-1.md") != "draft" {
		t.Fatal("restarted draft lost its bytes")
	}
	if _, err := a.Publish(ctx, "posts/post-1", rev, "Publish", who("desktop")); err != nil {
		t.Fatalf("Publish after restart: %v", err)
	}
	if serverFile(t, s, "main", "content/posts/post-1.md") != "draft" ||
		serverFile(t, s, "main", "content/posts/post-2.md") != "other" {
		t.Fatal("main wrong after publish")
	}
}

func TestRestartDraftStale(t *testing.T) {
	_, url := seed(t)
	a, b := device(t, url), device(t, url)
	ctx := context.Background()
	saveDraft(t, a, "posts/hello", map[string]string{"content/posts/hello.md": "a\n"})
	seen := draftRev(t, a, "posts/hello")
	b.Fetch(ctx)
	if _, err := b.SaveDraft(ctx, "posts/hello", gitsync.Change{
		Base: draftRev(t, b, "posts/hello"), Message: "b", Author: who("phone"),
		Files: map[string][]byte{"content/posts/hello.md": []byte("b\n")},
	}); err != nil {
		t.Fatal(err)
	}
	mustPush(t, b)
	_, err := a.RestartDraft(
		ctx,
		"posts/hello",
		seen,
		mustRev(t)(a.MainRev()),
		"Keep",
		who("desktop"),
	)
	conflictKind(t, err, gitsync.ConflictStale)
}

// The user chose "keep mine" over the published version at m1; a third device
// then publishes the same file again (m2). The restart must not hide m2.
func TestRestartDraftMainMovedAgain(t *testing.T) {
	s, url := seed(t)
	a, b := device(t, url), device(t, url)
	ctx := context.Background()
	saveDraft(t, a, "posts/post-1", map[string]string{"content/posts/post-1.md": "draft\n"})
	edit := func(text string) string {
		t.Helper()
		rev, err := b.CommitToMain(ctx, gitsync.Change{
			Base: mustRev(t)(b.MainRev()), Message: "e", Author: who("phone"),
			Files: map[string][]byte{"content/posts/post-1.md": []byte(text)},
		})
		if err != nil {
			t.Fatal(err)
		}
		return rev
	}
	m1 := edit("phone 1\n")
	edit("phone 2\n")
	rev := draftRev(t, a, "posts/post-1")
	_, err := a.RestartDraft(ctx, "posts/post-1", rev, m1, "Keep", who("desktop"))
	conflictKind(t, err, gitsync.ConflictPath)
	if serverRef(t, url, s, prefix+"/drafts/posts/post-1") != rev {
		t.Fatal("draft rewritten despite the conflict")
	}
}

func TestSaveDraftTouch(t *testing.T) {
	s, url := seed(t)
	a := device(t, url)
	ctx := context.Background()
	rev, err := a.SaveDraft(ctx, "posts/post-1", gitsync.Change{
		From: mustRev(t)(a.MainRev()), Message: "Add image", Author: who("desktop"),
		Files: map[string][]byte{"static/images/x.jpg": []byte("img")},
		Touch: []string{"content/posts/post-1.md"},
	})
	if err != nil {
		t.Fatal(err)
	}
	ds, _ := a.ListDrafts()
	if len(ds) != 1 ||
		strings.Join(ds[0].Touched, ",") != "content/posts/post-1.md,static/images/x.jpg" {
		t.Fatalf("drafts = %+v", ds)
	}
	mustPush(t, a)
	if serverFile(t, s, rev, "content/posts/post-1.md") != "---\ntitle: Post 1\n---\n\nBody 1" {
		t.Fatal("touched path changed")
	}
	if _, err := a.Publish(ctx, "posts/post-1", rev, "Publish", who("desktop")); err != nil {
		t.Fatal(err)
	}
	if serverFile(t, s, "main", "static/images/x.jpg") != "img" {
		t.Fatal("image not published")
	}
}
