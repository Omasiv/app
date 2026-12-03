package gitsync

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/omasiv/app/core/internal/testgit"
)

// These call push directly with a stale view, the race the public API's
// fetch-first loop can't produce on demand.

func leaseSetup(t *testing.T) (*testgit.Server, *Repo, *Repo) {
	t.Helper()
	s := testgit.New(t)
	url := s.InitBare("site")
	ctx := context.Background()
	opts := Options{URL: url, Branch: "main", DraftPrefix: "cms", BlobLimit: 1 << 10}
	// Seed main with an empty-tree-plus-file commit via a throwaway clone.
	w := t.TempDir()
	run(t, w, "clone", url, ".")
	run(t, w, "commit", "--allow-empty", "-m", "seed")
	run(t, w, "push", "origin", "HEAD:main")
	a, err := Clone(ctx, t.TempDir(), opts)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Clone(ctx, t.TempDir(), opts)
	if err != nil {
		t.Fatal(err)
	}
	return s, a, b
}

func run(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(
		cmd.Environ(),
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=s",
		"GIT_AUTHOR_EMAIL=s@x",
		"GIT_COMMITTER_NAME=s",
		"GIT_COMMITTER_EMAIL=s@x",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func commitFile(t *testing.T, r *Repo, parent plumbing.Hash, path, body string) plumbing.Hash {
	t.Helper()
	blobs, err := r.writeBlobs(map[string][]byte{path: []byte(body)})
	if err != nil {
		t.Fatal(err)
	}
	c, err := r.commitOn(parent, blobs, "m", Author{Name: "x", Email: "x@x", When: time.Unix(1, 0)})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestPushLeaseRejectsMovedRef(t *testing.T) {
	s, a, b := leaseSetup(t)
	ctx := context.Background()
	base, _ := a.tracking("main")

	ca := commitFile(t, a, base, "a.md", "a")
	if err := a.push(ctx, []pushRef{{"main", base, ca}}); err != nil {
		t.Fatal(err)
	}
	// b still believes main is at base: its forced update must be refused.
	cb := commitFile(t, b, base, "b.md", "b")
	if err := b.push(ctx, []pushRef{{"main", base, cb}}); err == nil {
		t.Fatal("stale forced push accepted")
	}
	if got := run(t, s.Dir("site"), "rev-parse", "main"); got != ca.String() {
		t.Fatalf("main = %s, want %s (a's commit kept)", got, ca)
	}
}

func TestPushNewRefRejectedWhenItAppeared(t *testing.T) {
	// Device b never fetched a's new draft, so it pushes with old = zero.
	// The server must refuse: the branch has to be absent for a create.
	s, a, b := leaseSetup(t)
	ctx := context.Background()
	base, _ := a.tracking("main")
	draft := "cms/drafts/posts/x"

	ca := commitFile(t, a, base, "x.md", "a")
	if err := a.push(ctx, []pushRef{{draft, plumbing.ZeroHash, ca}}); err != nil {
		t.Fatal(err)
	}
	cb := commitFile(t, b, base, "x.md", "b")
	if err := b.push(ctx, []pushRef{{draft, plumbing.ZeroHash, cb}}); err == nil {
		t.Fatal("new-ref push overwrote a branch that appeared meanwhile")
	}
	if got := run(t, s.Dir("site"), "rev-parse", draft); got != ca.String() {
		t.Fatalf("draft = %s, want %s", got, ca)
	}
}

func TestPublishPushIsAtomic(t *testing.T) {
	s, a, b := leaseSetup(t)
	ctx := context.Background()
	base, _ := a.tracking("main")
	draft := "cms/drafts/posts/x"

	d := commitFile(t, a, base, "x.md", "draft")
	if err := a.push(ctx, []pushRef{{draft, plumbing.ZeroHash, d}}); err != nil {
		t.Fatal(err)
	}
	if err := b.Fetch(ctx); err != nil {
		t.Fatal(err)
	}
	// a moves main; b then publishes with a stale main lease.
	ca := commitFile(t, a, base, "a.md", "a")
	if err := a.push(ctx, []pushRef{{"main", base, ca}}); err != nil {
		t.Fatal(err)
	}
	pub := commitFile(t, b, base, "x.md", "draft")
	if err := b.push(ctx, []pushRef{{"main", base, pub}, {draft, d, plumbing.ZeroHash}}); err == nil {
		t.Fatal("stale publish accepted")
	}
	if got := run(t, s.Dir("site"), "rev-parse", draft); got != d.String() {
		t.Fatal("draft deleted although the publish was rejected")
	}
}

func TestPushLoopRetriesOnlyLeaseRejections(t *testing.T) {
	_, a, b := leaseSetup(t)
	ctx := context.Background()
	base, _ := a.tracking("main")
	ca := commitFile(t, a, base, "a.md", "a")
	if err := a.push(ctx, []pushRef{{"main", base, ca}}); err != nil {
		t.Fatal(err)
	}

	// A stale lease is rejected by the server every time: worth retrying.
	cb := commitFile(t, b, base, "b.md", "b")
	builds := 0
	_, err := b.pushLoop(ctx, func() (plumbing.Hash, []pushRef, error) {
		builds++
		return cb, []pushRef{{"main", base, cb}}, nil
	})
	if err == nil || builds != maxAttempts {
		t.Fatalf(
			"rejected lease: err = %v after %d builds, want an error after %d",
			err,
			builds,
			maxAttempts,
		)
	}

	// A push that fails before the server judges it would fail again the same way.
	missing := plumbing.NewHash("1111111111111111111111111111111111111111")
	builds = 0
	_, err = b.pushLoop(ctx, func() (plumbing.Hash, []pushRef, error) {
		builds++
		return missing, []pushRef{{"main", ca, missing}}, nil
	})
	if err == nil || builds != 1 {
		t.Fatalf("unpushable commit: err = %v after %d builds, want an error after 1", err, builds)
	}
	if errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v, must not look like a conflict", err)
	}
}

func TestPushNewRefWhoseObjectsAreOnTheHost(t *testing.T) {
	// The host already has every object of ca (it sits on draft), so the push
	// to a second new branch sends no objects. It must still carry an empty
	// packfile: go-git refuses a create without one.
	s, a, _ := leaseSetup(t)
	ctx := context.Background()
	base, _ := a.tracking("main")

	ca := commitFile(t, a, base, "x.md", "a")
	if err := a.push(ctx, []pushRef{{"cms/drafts/posts/x", plumbing.ZeroHash, ca}}); err != nil {
		t.Fatal(err)
	}
	if err := a.push(ctx, []pushRef{{"cms/drafts/posts/y", plumbing.ZeroHash, ca}}); err != nil {
		t.Fatalf("push of objects the host already has: %v", err)
	}
	if got := run(t, s.Dir("site"), "rev-parse", "cms/drafts/posts/y"); got != ca.String() {
		t.Fatalf("y = %s, want %s", got, ca)
	}
}
