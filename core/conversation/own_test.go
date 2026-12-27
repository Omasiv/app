package conversation

import (
	"errors"
	"testing"

	"github.com/Omasiv/app/core/internal/fakepds"
)

func TestBlueskyOwnReplies(t *testing.T) {
	b, f := signIn(t, scopes)
	mineTo := func(rkey, at string) string {
		return thread(view("at://"+fakepds.DID+"/app.bsky.feed.post/"+rkey, "Thanks", at, ""))
	}
	f.Threads[mine] = answer(thread(view(mine, "Hi", "2026-12-20T07:00:00Z", ""),
		mineTo("old", "2026-12-20T08:00:00Z"),
		thread(view(boPost("b"), "Nice", "2026-12-20T09:00:00Z", "")),
		mineTo("new", "2026-12-20T10:00:00Z"),
		`{"$type":"app.bsky.feed.defs#blockedPost"}`))
	for fresh, want := range map[int]int{-1: 0, 0: 0, 1: 1, 2: 1, 3: 2, 9: 2} {
		got, err := BlueskyOwn(t.Context(), b.Public, fakepds.DID, mine, fresh)
		if err != nil || got != want {
			t.Errorf("of the %d newest = %d, %v; want %d", fresh, got, err, want)
		}
	}
	if _, err := BlueskyOwn(t.Context(), b.Public, fakepds.DID, boPost("gone"), 1); !errors.Is(err, ErrGone) {
		t.Errorf("a post that is gone = %v", err)
	}
}

func TestFediverseOwnReplies(t *testing.T) {
	m := &masto{replies: status("2", "1", "ana@x.test", "2026-12-20T08:00:00Z", "Hi", "") + "," +
		status("3", "2", "sid", "2026-12-20T09:00:00Z", "To Ana, so it is not counted", "") + "," +
		status("4", "1", "sid", "2026-12-20T10:00:00Z", "One more thing", "")}
	f := m.sign(t)
	for fresh, want := range map[int]int{1: 1, 2: 1} {
		if got, err := f.Own(t.Context(), "1", fresh); err != nil || got != want {
			t.Errorf("of the %d newest = %d, %v; want %d", fresh, got, err, want)
		}
	}
	if _, err := (&Fediverse{}).Own(t.Context(), "1", 1); !errors.Is(err, ErrSignedOut) {
		t.Errorf("without a sign-in = %v", err)
	}
	if _, err := f.Own(t.Context(), "", 1); !errors.Is(err, ErrInvalid) {
		t.Errorf("without a post = %v", err)
	}
}
