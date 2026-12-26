package site

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
)

// A choice counts only for the versions it was made about (ADR 0220).
func TestPublishAsksAgainWhenTheOtherVersionChanged(t *testing.T) {
	srv := testgit.New(t)
	url := seedSite(t, srv)
	s := device(t, url)
	if _, err := s.Save(draft, []repo.Change{put("posts/hello.md", "mine")}, who); err != nil {
		t.Fatal(err)
	}
	upstream(t, url, "posts/hello.md", "seen")
	var c *Conflict
	if _, err := s.Publish(context.Background(), draft, PublishOptions{Author: who}); !errors.As(err, &c) {
		t.Fatalf("Publish = %v, want a conflict", err)
	}
	choice := PublishOptions{Author: who, Resolve: map[string]Choice{"posts/hello.md": {Side: Mine, Token: c.Paths[0].Token}}}

	upstream(t, url, "posts/hello.md", "unseen")
	c = nil
	if _, err := s.Publish(context.Background(), draft, choice); !errors.As(err, &c) {
		t.Fatalf("a choice about another version: %v, want a conflict", err)
	}
	if string(c.Paths[0].Theirs) != "unseen" || originShow(t, srv, "posts/hello.md") != "unseen" {
		t.Fatalf("conflict = %+v", c.Paths[0])
	}

	choice.Resolve["posts/hello.md"] = Choice{Side: Mine, Token: c.Paths[0].Token}
	if _, err := s.Publish(context.Background(), draft, choice); err != nil {
		t.Fatalf("a choice about the version shown: %v", err)
	}
	if got := originShow(t, srv, "posts/hello.md"); got != "mine" {
		t.Fatalf("published = %q", got)
	}
}

func TestSyncAsksAgainWhenEitherVersionChanged(t *testing.T) {
	srv := testgit.New(t)
	url := seedSite(t, srv)
	a, b := device(t, url), device(t, url)
	save := func(s *Site, text string) {
		t.Helper()
		if _, err := s.Save(draft, []repo.Change{put("posts/hello.md", text)}, who); err != nil {
			t.Fatal(err)
		}
	}
	clash := func(token string) PathConflict {
		t.Helper()
		opts := SyncOptions{Author: who}
		if token != "" {
			opts.Resolve = map[string]map[string]Choice{draft: {"posts/hello.md": {Side: Mine, Token: token}}}
		}
		var sc *SyncConflict
		if err := b.Sync(context.Background(), opts); !errors.As(err, &sc) {
			t.Fatalf("Sync = %v, want a conflict", err)
		}
		return sc.Drafts[0].Paths[0]
	}
	send := func() {
		t.Helper()
		if err := a.Sync(context.Background(), SyncOptions{Author: who}); err != nil {
			t.Fatal(err)
		}
	}
	save(a, "A1")
	send()
	save(b, "B1")
	first := clash("")
	save(a, "A2")
	send()
	second := clash(first.Token)
	if string(second.Theirs) != "A2" {
		t.Fatalf("theirs = %q", second.Theirs)
	}
	save(b, "B2")
	third := clash(second.Token)
	if string(third.Mine) != "B2" {
		t.Fatalf("mine = %q", third.Mine)
	}
	err := b.Sync(context.Background(), SyncOptions{Author: who,
		Resolve: map[string]map[string]Choice{draft: {"posts/hello.md": {Side: Mine, Token: third.Token}}}})
	if err != nil {
		t.Fatal(err)
	}
}

// onEvent is an event sink.
type onEvent func(repo.Event)

func (f onEvent) OnEvent(e repo.Event) { f(e) }

// typing returns a device where text is saved to the draft as its first push starts.
func typing(t *testing.T, url, text string) *Site {
	t.Helper()
	var s *Site
	typed := false
	r, err := repo.Clone(context.Background(), url, filepath.Join(t.TempDir(), "clone.git"), repo.Options{
		Events: onEvent(func(e repo.Event) {
			if e.Operation != "push" || e.Phase != "started" || typed {
				return
			}
			typed = true
			if _, err := s.Save(draft, []repo.Change{put("posts/hello.md", text)}, who); err != nil {
				t.Errorf("save during the push: %v", err)
			}
		})})
	if err != nil {
		t.Fatal(err)
	}
	if s, err = New(r, cfg); err != nil {
		t.Fatal(err)
	}
	return s
}

// A save made while a draft is being published stays (ADR 0221).
func TestASaveDuringAPublishIsKept(t *testing.T) {
	for name, publish := range map[string]func(*Site) error{
		"one": func(s *Site) error {
			_, err := s.Publish(context.Background(), draft, PublishOptions{Author: who})
			return err
		},
		"batch": func(s *Site) error {
			_, err := s.PublishBatch(context.Background(), []string{draft}, []PublishOptions{{Author: who}})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			srv := testgit.New(t)
			s := typing(t, seedSite(t, srv), "two")
			if _, err := s.Save(draft, []repo.Change{put("posts/hello.md", "one")}, who); err != nil {
				t.Fatal(err)
			}
			if err := publish(s); err != nil {
				t.Fatal(err)
			}
			if got := originShow(t, srv, "posts/hello.md"); got != "one" {
				t.Fatalf("published = %q", got)
			}
			if got, err := s.ReadDraft(context.Background(), draft, "posts/hello.md"); err != nil || string(got) != "two" {
				t.Fatalf("draft = %q, %v", got, err)
			}
		})
	}
}

// A save made while the drafts are being pushed is kept for the next sync (ADR 0220).
func TestASaveDuringASyncIsKept(t *testing.T) {
	srv := testgit.New(t)
	url := seedSite(t, srv)
	s := typing(t, url, "two")
	if _, err := s.Save(draft, []repo.Change{put("posts/hello.md", "one")}, who); err != nil {
		t.Fatal(err)
	}
	sync := func(want string) {
		t.Helper()
		if err := s.Sync(context.Background(), SyncOptions{Author: who}); err != nil {
			t.Fatal(err)
		}
		if got := gitCLI(t, srv.Dir("site"), "show", originDraft(t, srv, draft)+":posts/hello.md"); got != want {
			t.Fatalf("origin draft = %q, want %q", got, want)
		}
	}
	sync("one")
	if got, err := s.ReadDraft(context.Background(), draft, "posts/hello.md"); err != nil || string(got) != "two" {
		t.Fatalf("draft = %q, %v", got, err)
	}
	sync("two")
	if ds, _ := s.ListDrafts(); len(ds) != 1 || ds[0].Local {
		t.Fatalf("after the second sync: %+v", ds)
	}
}
