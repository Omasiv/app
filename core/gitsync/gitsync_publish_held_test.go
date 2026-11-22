package gitsync_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
)

const draftPath = "content/posts/hello.md"

// newDraft starts draft posts/hello from what a sees now (held work included).
func newDraft(t *testing.T, a *gitsync.Repo, path string) string {
	t.Helper()
	from, _ := a.MainRev()
	rev, err := a.SaveDraft(context.Background(), "posts/hello", gitsync.Change{
		From: from, Message: "draft", Author: who("desktop"),
		Files: map[string][]byte{path: []byte("draft\n")},
	})
	if err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}
	return rev
}

func publishHeld(t *testing.T, a *gitsync.Repo, rev, upto string) gitsync.PublishInfo {
	t.Helper()
	_, info, err := a.PublishWithExtra(
		context.Background(), "posts/hello", rev, "Publish hello", who("desktop"), nil, nil, upto,
	)
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	return info
}

func TestPublishCarriesHeld(t *testing.T) {
	s, url := seed(t)
	a := heldDevice(t, url, "")
	commitMain(t, a, heldPath, "1\n", "held one")
	commitMain(t, a, "content/posts/post-2.md", "2\n", "held two")
	rev := newDraft(t, a, draftPath)
	before := s.Pushes()
	info := publishHeld(t, a, rev, "")
	if s.Pushes() != before+1 {
		t.Fatalf("pushes = %d, want 1", s.Pushes()-before)
	}
	if info.PushedHeld != 2 {
		t.Fatalf("PushedHeld = %d", info.PushedHeld)
	}
	log := serverLog(t, s.Dir("site"))
	for _, m := range []string{"held one", "held two", "Publish hello"} {
		if !strings.Contains(log, m) {
			t.Fatalf("host log %q lacks %q", log, m)
		}
	}
	if held, _ := a.HeldMain(); len(held) != 0 {
		t.Fatalf("still held: %+v", held)
	}
}

func TestPublishReplaysHeldOntoMovedHost(t *testing.T) {
	s, url := seed(t)
	a := heldDevice(t, url, "")
	b := device(t, url)
	commitMain(t, a, heldPath, "mine\n", "held one")
	rev := newDraft(t, a, draftPath)
	commitMain(t, b, "content/posts/post-3.md", "theirs\n", "b edit")
	before := s.Pushes()
	publishHeld(t, a, rev, "")
	if s.Pushes() != before+1 {
		t.Fatalf("pushes = %d, want 1", s.Pushes()-before)
	}
	tip := serverMain(t, s.Dir("site"))
	for p, want := range map[string]string{heldPath: "mine", "content/posts/post-3.md": "theirs", draftPath: "draft"} {
		if got := serverFile(t, s, tip, p); got != want {
			t.Fatalf("%s = %q, want %q", p, got, want)
		}
	}
}

func TestPublishBlockedByHeldConflict(t *testing.T) {
	s, url := seed(t)
	a := heldDevice(t, url, "")
	b := device(t, url)
	commitMain(t, a, heldPath, "mine\n", "held one")
	rev := newDraft(t, a, draftPath)
	commitMain(t, b, heldPath, "theirs\n", "b edit")
	tip := serverMain(t, s.Dir("site"))
	_, _, err := a.PublishWithExtra(
		context.Background(), "posts/hello", rev, "Publish hello", who("desktop"), nil, nil, "",
	)
	var ce *gitsync.ConflictError
	if !errors.As(err, &ce) || ce.Kind != gitsync.ConflictHeld {
		t.Fatalf("err = %v, want a held-change ConflictError", err)
	}
	if serverMain(t, s.Dir("site")) != tip {
		t.Fatal("host changed")
	}
	if got, _ := a.DraftRev("posts/hello"); got != rev {
		t.Fatal("draft was not kept")
	}
	if held, _ := a.HeldMain(); len(held) != 1 || len(held[0].Blocked) == 0 {
		t.Fatalf("HeldMain = %+v", held)
	}
}

func TestDraftOnReplayedHeldBasePublishes(t *testing.T) {
	s, url := seed(t)
	a := heldDevice(t, url, "")
	b := device(t, url)
	commitMain(t, a, heldPath, "mine\n", "held X")
	rev := newDraft(t, a, draftPath)
	commitMain(t, b, "content/posts/post-3.md", "z\n", "b Z")
	pushMain(t, a) // replays "held X": the draft's base hash is gone from the host's history
	publishHeld(t, a, rev, "")
	if got := serverFile(t, s, serverMain(t, s.Dir("site")), draftPath); got != "draft" {
		t.Fatalf("draft file = %q", got)
	}
}

func TestDraftOnDiscardedHeldBasePublishes(t *testing.T) {
	s, url := seed(t)
	a := heldDevice(t, url, "")
	held := commitMain(t, a, heldPath, "mine\n", "held X")
	rev := newDraft(t, a, draftPath)
	if err := a.DiscardHeld(held); err != nil {
		t.Fatal(err)
	}
	publishHeld(t, a, rev, "")
	tip := serverMain(t, s.Dir("site"))
	if got := serverFile(t, s, tip, draftPath); got != "draft" {
		t.Fatalf("draft file = %q", got)
	}
	if got := serverFile(t, s, tip, heldPath); got == "mine" {
		t.Fatal("the discarded change reached the host")
	}
}

func TestPublishHeldUpto(t *testing.T) {
	s, url := seed(t)
	a := heldDevice(t, url, "")
	first := commitMain(t, a, heldPath, "1\n", "held one")
	rev := newDraft(t, a, draftPath)
	commitMain(t, a, "content/posts/post-2.md", "2\n", "held two")
	info := publishHeld(t, a, rev, first)
	if info.PushedHeld != 1 {
		t.Fatalf("PushedHeld = %d", info.PushedHeld)
	}
	log := serverLog(t, s.Dir("site"))
	if !strings.Contains(log, "held one") || strings.Contains(log, "held two") {
		t.Fatalf("host log = %q", log)
	}
	held, _ := a.HeldMain()
	if len(held) != 1 || held[0].Message != "held two" {
		t.Fatalf("HeldMain = %+v", held)
	}
	eff, _ := a.MainRev()
	if b, _ := a.ReadFile(eff, draftPath); string(b) != "draft\n" {
		t.Fatal("the published entry is missing from what readers see")
	}
}
