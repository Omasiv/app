package repo

import (
	"context"
	"errors"
	"github.com/Omasiv/app/core/platform"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/go-git/go-git/v6/plumbing"
)

// moveDraft makes another device push a new draft commit with content, so the server's draft
// tip moves under whatever this device believed.
func moveDraft(t *testing.T, url, content string) {
	t.Helper()
	other := t.TempDir()
	gitCLI(t, other, "clone", "-q", url, ".")
	gitCLI(t, other, "switch", "-q", "omasiv/drafts/posts/hello")
	writeSeed(t, other, "posts/hello.md", content)
	gitCLI(t, other, "commit", "-q", "-am", content)
	gitCLI(t, other, "push", "-q", url, "omasiv/drafts/posts/hello")
}

// draftBuild builds one draft commit on the tip it is given, with content.
func draftBuild(r *Repo, content string, calls *int, beforePush func(attempt int)) Build {
	return func(tips map[string]plumbing.Hash) ([]Update, error) {
		*calls++
		if beforePush != nil {
			beforePush(*calls)
		}
		old, ok := tips[draftRef]
		if !ok {
			return nil, errors.New("no draft tip in the fetch")
		}
		n, err := r.Commit(old, []Change{{Path: "posts/hello.md", Content: []byte(content)}}, content, testSig)
		if err != nil {
			return nil, err
		}
		return []Update{{Ref: draftRef, Old: old, New: n}}, nil
	}
}

func TestPushWithRetryRebuildsOnTheNewTip(t *testing.T) {
	srv := testgit.New(t)
	r, url := cloneSite(t, srv, "site")

	calls := 0
	rec := &platform.MemoryEvents{}
	r.opts.Events = rec
	// The first attempt loses a race: another device moves the draft after this device fetched.
	build := draftBuild(r, "mine", &calls, func(attempt int) {
		if attempt == 1 {
			moveDraft(t, url, "other device")
		}
	})
	if err := r.PushWithRetry(context.Background(), build); err != nil {
		t.Fatalf("PushWithRetry: %v", err)
	}
	if calls != 2 {
		t.Fatalf("build ran %d times, want 2 (one stale attempt, one retry)", calls)
	}
	// The pushed commit is built on the other device's commit, not on the stale tip.
	tip := draftTip(t, srv)
	parent := gitCLI(t, srv.Dir("site"), "rev-parse", tip+"^")
	if got := gitCLI(t, srv.Dir("site"), "log", "-1", "--format=%s", tip); got != "mine" {
		t.Fatalf("draft tip subject = %q, want %q", got, "mine")
	}
	if got := gitCLI(t, srv.Dir("site"), "log", "-1", "--format=%s", parent); got != "other device" {
		t.Fatalf("parent subject = %q, want the other device's commit", got)
	}
	sawRetry := false
	for _, ev := range rec.Events() {
		if ev.Phase == "retrying" {
			sawRetry = true
		}
	}
	if !sawRetry {
		t.Fatalf("no retrying event in %+v", rec.Events())
	}
}

func TestPushWithRetryGivesUpAfterThreeAttempts(t *testing.T) {
	srv := testgit.New(t)
	r, url := cloneSite(t, srv, "site")

	calls := 0
	build := draftBuild(r, "mine", &calls, func(attempt int) {
		moveDraft(t, url, "moved again "+strings.Repeat("x", attempt))
	})
	err := r.PushWithRetry(context.Background(), build)
	if calls != MaxPushAttempts {
		t.Fatalf("build ran %d times, want %d", calls, MaxPushAttempts)
	}
	if CodeOf(err) != CodeStale || !strings.Contains(err.Error(), "gave up after 3 attempts") {
		t.Fatalf("want CodeStale after 3 attempts, got %v", err)
	}
}

func TestPushWithRetryStopsAtAnErrorThatIsNotAStaleRef(t *testing.T) {
	srv := testgit.New(t)
	r, _ := cloneSite(t, srv, "site")

	calls := 0
	build := func(tips map[string]plumbing.Hash) ([]Update, error) {
		calls++
		// A ref outside refs/ is refused before anything is sent.
		return []Update{{Ref: "bad", Old: tips[draftRef], New: tips[draftRef]}}, nil
	}
	err := r.PushWithRetry(context.Background(), build)
	if CodeOf(err) != CodeInvalid {
		t.Fatalf("want CodeInvalid, got %v", err)
	}
	if calls != 1 {
		t.Fatalf("build ran %d times; a non-retryable error must not retry", calls)
	}
}

func TestPushWithRetryReturnsBuildErrorAtOnce(t *testing.T) {
	srv := testgit.New(t)
	r, _ := cloneSite(t, srv, "site")
	calls := 0
	boom := errors.New("cannot build")
	err := r.PushWithRetry(context.Background(), func(map[string]plumbing.Hash) ([]Update, error) {
		calls++
		return nil, boom
	})
	if !errors.Is(err, boom) || calls != 1 {
		t.Fatalf("build error: got %v after %d calls", err, calls)
	}
}

func TestPushWithRetryWithNothingToDoPushesNothing(t *testing.T) {
	srv := testgit.New(t)
	r, _ := cloneSite(t, srv, "site")
	before := draftTip(t, srv)
	if err := r.PushWithRetry(context.Background(), func(map[string]plumbing.Hash) ([]Update, error) {
		return nil, nil
	}); err != nil {
		t.Fatalf("PushWithRetry with no updates: %v", err)
	}
	if got := draftTip(t, srv); got != before {
		t.Fatalf("draft moved with no updates: %s -> %s", before, got)
	}
}
