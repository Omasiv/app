package gitsync

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/webxsid/pressroom/core/internal/testgit"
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
	cmd.Env = append(cmd.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=s", "GIT_AUTHOR_EMAIL=s@x", "GIT_COMMITTER_NAME=s", "GIT_COMMITTER_EMAIL=s@x")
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
	// Known gap (go-git v6.0.0-beta.1): a push takes each command's old hash
	// from the server advertisement and no PushOptions field can require a ref
	// to be absent; its fast-forward walk also passes at a shallow boundary,
	// and bare repos accept non-fast-forward updates. So a draft branch created
	// by another device between our fetch and push gets overwritten. The
	// overwritten device's next SaveDraft fails its lease (ErrConflict). Fix:
	// send the update with old=zero via the transport layer. Remove this skip
	// then.
	t.Skip("known gap: new-ref push cannot require absence in go-git v6 beta.1")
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
