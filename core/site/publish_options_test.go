package site

import (
	"context"
	"errors"
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
	"github.com/go-git/go-git/v5/plumbing"
)

func TestPublishOverrideGoesIntoThePublishCommit(t *testing.T) {
	srv := testgit.New(t)
	s := device(t, seedSite(t, srv))
	if _, err := s.Save(draft, []repo.Change{put("posts/hello.md", "from the draft")}, who); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Publish(context.Background(), draft, PublishOptions{
		Author:   who,
		Override: map[string][]byte{"posts/hello.md": []byte("linked by the app")},
	}); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if got := originShow(t, srv, "posts/hello.md"); got != "linked by the app" {
		t.Fatalf("publish branch has %q; the override must replace the draft's content", got)
	}
}

func TestPublishRefusesAMovedDraft(t *testing.T) {
	srv := testgit.New(t)
	s := device(t, seedSite(t, srv))
	tip, err := s.Save(draft, []repo.Change{put("posts/hello.md", "v2")}, who)
	if err != nil {
		t.Fatal(err)
	}
	stale := plumbing.NewHash("5555555555555555555555555555555555555555")
	if _, err := s.Publish(context.Background(), draft, PublishOptions{Author: who, ExpectTip: stale}); !errors.Is(err, ErrDraftMoved) {
		t.Fatalf("Publish with a moved tip = %v, want ErrDraftMoved", err)
	}
	if got := originShow(t, srv, "posts/hello.md"); got != "hello" {
		t.Fatalf("a refused publish changed the publish branch to %q", got)
	}
	if _, err := s.Publish(context.Background(), draft, PublishOptions{Author: who, ExpectTip: tip}); err != nil {
		t.Fatalf("Publish with the planned tip: %v", err)
	}
}

func TestPublishRefusesAnOverrideForAnUntouchedPath(t *testing.T) {
	srv := testgit.New(t)
	s := device(t, seedSite(t, srv))
	if _, err := s.Save(draft, []repo.Change{put("posts/hello.md", "v2")}, who); err != nil {
		t.Fatal(err)
	}
	_, err := s.Publish(context.Background(), draft, PublishOptions{
		Author:   who,
		Override: map[string][]byte{"about.md": []byte("not this draft's")},
	})
	if err == nil {
		t.Fatal("an override for a path the draft does not touch was accepted")
	}
	if got := originShow(t, srv, "about.md"); got != "about" {
		t.Fatalf("publish branch changed about.md to %q", got)
	}
}
