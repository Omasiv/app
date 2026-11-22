package api

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/gitsync"
)

func gitChange(p, content string) gitsync.Change {
	return gitsync.Change{
		Message: "other device", Author: gitsync.Author{Name: "other", Email: "o@example.com", When: time.Unix(1_800_000_000, 0)},
		Files: map[string][]byte{p: []byte(content)},
	}
}

func gitChangeOn(t *testing.T, r *gitsync.Repo, p, content string) gitsync.Change {
	t.Helper()
	rev, err := r.MainRev()
	if err != nil {
		t.Fatal(err)
	}
	ch := gitChange(p, content)
	ch.Base = rev
	return ch
}

const helloPath = "content/posts/2026-01-05-hello.md"

func wantConflict(t *testing.T, err error, kind ConflictKind) {
	t.Helper()
	var ce *ConflictError
	if !errors.Is(err, ErrConflict) || !errors.As(err, &ce) || ce.Kind != kind {
		t.Fatalf("err = %v, want %s ConflictError", err, kind)
	}
	if !strings.Contains(err.Error(), "[conflict:"+string(kind)+":") {
		t.Fatalf("message %q has no conflict tag", err)
	}
}

// editHello saves a title change to hello as a draft and returns the draft.
func editHello(t *testing.T, s *Service, siteID, title string) DraftRef {
	t.Helper()
	e := open(t, s, siteID, "posts", helloPath)
	return save(
		t,
		s,
		siteID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": title}},
	).Draft
}

func TestPublishDraft(t *testing.T) {
	srv, _, s, site := contentSite(t)
	ctx := context.Background()
	d := editHello(t, s, site.ID, "Published")
	r, err := s.Publish(ctx, site.ID, d, PublishOptions{})
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	want := strings.Replace(contentFiles[helloPath], "title: Hello", "title: Published", 1)
	if got := onServer(t, srv, "main", helloPath); got != want || r.Entry != d.Entry ||
		r.MainRev == "" {
		t.Fatalf("main = %q, result %+v", got, r)
	}
	if ds, _ := s.ListDrafts(site.ID); len(ds) != 0 {
		t.Fatalf("drafts = %+v", ds)
	}
	if e := open(t, s, site.ID, "posts", helloPath); e.Source != "main" ||
		e.Fields["title"] != "Published" {
		t.Fatalf("entry after publish = %+v", e)
	}
}

func TestPublishStaleRev(t *testing.T) {
	srv, _, s, site := contentSite(t)
	d := editHello(t, s, site.ID, "One")
	editHello(t, s, site.ID, "Two")
	_, err := s.Publish(context.Background(), site.ID, d, PublishOptions{})
	wantConflict(t, err, ConflictStale)
	if onServer(t, srv, "main", helloPath) != contentFiles[helloPath] {
		t.Fatal("main changed")
	}
}

func TestDiscardDraftAPI(t *testing.T) {
	_, _, s, site := contentSite(t)
	d := editHello(t, s, site.ID, "Gone")
	if err := s.DiscardDraft(context.Background(), site.ID, d); err != nil {
		t.Fatal(err)
	}
	if e := open(t, s, site.ID, "posts", helloPath); e.Source != "main" ||
		e.Fields["title"] != "Hello" {
		t.Fatalf("entry after discard = %+v", e)
	}
	if err := s.DiscardDraft(context.Background(), site.ID, d); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second discard = %v, want ErrNotFound", err)
	}
	_, err := s.Publish(context.Background(), site.ID, d, PublishOptions{})
	wantConflict(t, err, ConflictStale) // vanished: reload
}

func TestSaveDirectOneField(t *testing.T) {
	srv, _, s, site := contentSite(t)
	e := open(t, s, site.ID, "posts", helloPath)
	r, err := s.SaveDirect(
		context.Background(),
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Direct"}},
	)
	if err != nil || !r.Changed {
		t.Fatalf("SaveDirect = %+v, %v", r, err)
	}
	want := "---\ntitle: Direct\ndate: 2026-01-05\n# a comment\ntags: [a, b]\n---\n\nHello body.\n"
	pushHeld(t, s, site.ID)
	if got := onServer(t, srv, "main", helloPath); got != want {
		t.Fatalf("main =\n%q\nwant\n%q", got, want)
	}
	if ds, _ := s.ListDrafts(site.ID); len(ds) != 0 {
		t.Fatalf("SaveDirect made a draft: %+v", ds)
	}
	if e2 := open(t, s, site.ID, "posts", helloPath); e2.Base != r.MainRev {
		t.Fatalf("base after direct save = %s, want %s", e2.Base, r.MainRev)
	}
}

func TestSaveDirectRefusedWithDraft(t *testing.T) {
	_, url, s, site := contentSite(t)
	e := open(t, s, site.ID, "posts", helloPath)
	// Another device's draft, under a different name, touches the same file.
	other := otherDevice(t, url)
	if _, err := savePushed(other, context.Background(), "posts/renamed", gitChange(helloPath, "---\ntitle: X\n---\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Sync(context.Background(), site.ID); err != nil {
		t.Fatal(err)
	}
	_, err := s.SaveDirect(
		context.Background(),
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Direct"}},
	)
	wantConflict(t, err, ConflictHasDraft)
}

func TestSaveDirectUnsyncedMain(t *testing.T) {
	srv, url, s, site := contentSite(t)
	e := open(t, s, site.ID, "posts", "content/posts/nodate.md")
	w := t.TempDir()
	cli(t, w, "clone", url, ".")
	cli(t, w, "config", "core.autocrlf", "false")
	theirs := "---\ntitle: Changed on main\n---\nTheirs.\n"
	writeFile(t, w, "content/posts/nodate.md", theirs)
	cli(t, w, "commit", "-am", "edit on main")
	cli(t, w, "push", "origin", "HEAD:main")
	// The save is held on this device (ADR 0062); the clash shows when it is pushed.
	if _, err := s.SaveDirect(
		context.Background(),
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Mine"}},
	); err != nil {
		t.Fatal(err)
	}
	_, err := s.PushHeld(context.Background(), site.ID)
	wantConflict(t, err, ConflictPath)
	if held, _ := s.ListHeld(site.ID); len(held) != 1 || len(held[0].Blocked) != 1 {
		t.Fatalf("ListHeld = %+v", held)
	}
	if onServer(t, srv, "main", e.Ref.Path) != theirs {
		t.Fatal("main overwritten")
	}
}

func TestSaveDirectNewRefused(t *testing.T) {
	_, _, s, site := contentSite(t)
	if _, err := s.SaveDirect(context.Background(), site.ID, EntryEdit{Ref: EntryRef{Collection: "posts"}, New: true, Slug: "x", Fields: map[string]any{"title": "X"}}); err == nil {
		t.Fatal("new entry saved directly")
	}
}

func TestRestartThenPublish(t *testing.T) {
	srv, url, s, site := contentSite(t)
	ctx := context.Background()
	d := editHello(t, s, site.ID, "Mine")
	other := otherDevice(t, url)
	theirs := "---\ntitle: Theirs\n---\n"
	if _, err := other.CommitToMain(ctx, gitChangeOn(t, other, helloPath, theirs)); err != nil {
		t.Fatal(err)
	}
	_, err := s.Publish(ctx, site.ID, d, PublishOptions{})
	wantConflict(t, err, ConflictPath)
	var ce *ConflictError
	errors.As(err, &ce)
	if ce.Path != helloPath {
		t.Fatalf("conflict path = %q", ce.Path)
	}
	pub, err := s.GetPublished(site.ID, d.Entry)
	if err != nil || pub.Fields["title"] != "Theirs" {
		t.Fatalf("GetPublished = %+v, %v", pub, err)
	}
	d2, err := s.RestartDraft(ctx, site.ID, d, pub.Base)
	if err != nil || d2.Rev == d.Rev || d2.Name != d.Name {
		t.Fatalf("RestartDraft = %+v, %v", d2, err)
	}
	if _, err := s.Publish(ctx, site.ID, d2, PublishOptions{}); err != nil {
		t.Fatalf("Publish after restart: %v", err)
	}
	want := strings.Replace(contentFiles[helloPath], "title: Hello", "title: Mine", 1)
	if got := onServer(t, srv, "main", helloPath); got != want {
		t.Fatalf("main = %q", got)
	}
}

func TestGetPublishedDraftOnly(t *testing.T) {
	_, _, s, site := contentSite(t)
	r := save(
		t,
		s,
		site.ID,
		EntryEdit{
			Ref:    EntryRef{Collection: "posts"},
			New:    true,
			Slug:   "fresh",
			Fields: map[string]any{"title": "Fresh"},
		},
	)
	if _, err := s.GetPublished(site.ID, r.Draft.Entry); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetPublished of a draft-only entry = %v, want ErrNotFound", err)
	}
}

func TestPublishUnknownSite(t *testing.T) {
	_, _, s, _ := contentSite(t)
	ctx := context.Background()
	d := DraftRef{Name: "posts/x", Rev: "abc"}
	for name, err := range map[string]error{
		"Publish":      func() error { _, err := s.Publish(ctx, "nope", d, PublishOptions{}); return err }(),
		"DiscardDraft": s.DiscardDraft(ctx, "nope", d),
		"RestartDraft": func() error { _, err := s.RestartDraft(ctx, "nope", d, "x"); return err }(),
		"SaveDirect":   func() error { _, err := s.SaveDirect(ctx, "nope", EntryEdit{Base: "x"}); return err }(),
		"GetPublished": func() error { _, err := s.GetPublished("nope", d.Entry); return err }(),
	} {
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("%s on an unknown site = %v, want ErrNotFound", name, err)
		}
	}
}
