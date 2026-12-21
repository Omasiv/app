package repo

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/go-git/go-git/v5/plumbing"
)

var testSig = Signature{Name: "Test", Email: "test@example.invalid", When: time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)}

const draftRef = "refs/heads/omasiv/drafts/posts/hello"

// cloneSite seeds a site with main and one draft branch, and clones it.
func cloneSite(t *testing.T, srv *testgit.Server, name string) (*Repo, string) {
	t.Helper()
	url := seedRemote(t, srv, name, map[string]string{
		"omasiv.yml":     siteYAML,
		"posts/hello.md": "hello",
		"about.md":       "about",
	})
	// The draft branch, as ADR 0008 describes it: the trailers are the caller's to write.
	src := t.TempDir()
	gitCLI(t, src, "clone", "-q", url, ".")
	gitCLI(t, src, "switch", "-q", "-c", "omasiv/drafts/posts/hello")
	writeSeed(t, src, "posts/hello.md", "hello, drafted")
	gitCLI(t, src, "commit", "-q", "-am", "Save draft\n\nDraft-Base: main\nDraft-Touched: posts/hello.md")
	gitCLI(t, src, "push", "-q", url, "omasiv/drafts/posts/hello")

	r, err := Clone(context.Background(), url, filepath.Join(t.TempDir(), "clone.git"), Options{})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}
	return r, url
}

func TestCommitNestedChangesAndDeletes(t *testing.T) {
	srv := testgit.New(t)
	r, _ := cloneSite(t, srv, "site")
	base := plumbing.NewHash(gitCLI(t, r.dir, "rev-parse", "refs/heads/main"))

	h, err := r.Commit(base, []Change{
		{Path: "posts/new/deep.md", Content: []byte("deep")},
		{Path: "about.md", Delete: true},
		{Path: "omasiv.yml", Content: []byte("name: Changed\n")},
	}, "edit", testSig)
	if err != nil {
		t.Fatalf("Commit: %v", err)
	}

	// Read back through the commit, not the branch: the content must be in the new tree.
	if b, err := r.ReadFile(h.String(), "posts/new/deep.md"); err != nil || string(b) != "deep" {
		// The new blob is local (we wrote it), so this must not be ErrBlobNotLocal.
		t.Fatalf("nested file: %q, %v", b, err)
	}
	if _, err := r.ReadFile(h.String(), "about.md"); CodeOf(err) != CodeNotFound {
		t.Fatalf("deleted file still present: %v", err)
	}
	if b, err := r.ReadFile(h.String(), "omasiv.yml"); err != nil || string(b) != "name: Changed\n" {
		t.Fatalf("changed file: %q, %v", b, err)
	}
	// Parent is kept and no ref moved.
	if got := gitCLI(t, r.dir, "rev-parse", h.String()+"^"); got != base.String() {
		t.Fatalf("parent = %s, want %s", got, base)
	}
	if got := gitCLI(t, r.dir, "rev-parse", "refs/heads/main"); got != base.String() {
		t.Fatalf("Commit moved main to %s", got)
	}
}

func TestCommitTreeIsGitValid(t *testing.T) {
	srv := testgit.New(t)
	r, _ := cloneSite(t, srv, "site")
	base := plumbing.NewHash(gitCLI(t, r.dir, "rev-parse", "refs/heads/main"))

	// "about.md" and a directory "about" sort differently in git than in plain byte order. The
	// tree must be in git's order or git fsck rejects it.
	h, err := r.Commit(base, []Change{
		{Path: "about/x.md", Content: []byte("x")},
		{Path: "about.txt", Content: []byte("y")},
	}, "order", testSig)
	if err != nil {
		t.Fatalf("Commit: %v", err)
	}
	// A partial clone: the blobs left out are promised by origin, as git expects.
	gitCLI(t, r.dir, "config", "core.repositoryformatversion", "1")
	gitCLI(t, r.dir, "config", "extensions.partialclone", "origin")
	gitCLI(t, r.dir, "config", "remote.origin.promisor", "true")
	gitCLI(t, r.dir, "update-ref", "refs/omasiv/check", h.String())
	gitCLI(t, r.dir, "fsck", "--strict")
}

func TestCommitRejectsFileAndDirectoryAtOnePath(t *testing.T) {
	srv := testgit.New(t)
	r, _ := cloneSite(t, srv, "site")
	base := plumbing.NewHash(gitCLI(t, r.dir, "rev-parse", "refs/heads/main"))

	_, err := r.Commit(base, []Change{
		{Path: "x", Content: []byte("file")},
		{Path: "x/y", Content: []byte("dir")},
	}, "bad", testSig)
	if CodeOf(err) != CodeInvalid {
		t.Fatalf("want CodeInvalid, got %v", err)
	}
}

func TestCommitRejectsBadPaths(t *testing.T) {
	srv := testgit.New(t)
	r, _ := cloneSite(t, srv, "site")
	base := plumbing.NewHash(gitCLI(t, r.dir, "rev-parse", "refs/heads/main"))
	for _, p := range []string{"", "/abs", "a/../b", "a//b", "trail/", ".git/config"} {
		if _, err := r.Commit(base, []Change{{Path: p, Content: []byte("x")}}, "bad", testSig); CodeOf(err) != CodeInvalid {
			t.Fatalf("path %q: want CodeInvalid, got %v", p, err)
		}
	}
}

// draftTip returns the hash of the draft branch on the server.
func draftTip(t *testing.T, srv *testgit.Server) string {
	t.Helper()
	return serverRef(t, srv, "site", draftRef)
}

func TestPushLeaseAcceptedWhenRemoteIsWhereWeBelieveIt(t *testing.T) {
	srv := testgit.New(t)
	r, _ := cloneSite(t, srv, "site")
	old := plumbing.NewHash(draftTip(t, srv))

	n, err := r.Commit(old, []Change{{Path: "posts/hello.md", Content: []byte("v2")}}, "v2", testSig)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Push(context.Background(), []Update{{Ref: draftRef, Old: old, New: n}}); err != nil {
		t.Fatalf("Push: %v", err)
	}
	if got := draftTip(t, srv); got != n.String() {
		t.Fatalf("remote draft = %s, want %s", got, n)
	}
}

func TestPushStaleExpectationIsRejectedAndNothingMoves(t *testing.T) {
	srv := testgit.New(t)
	r, url := cloneSite(t, srv, "site")
	believed := plumbing.NewHash(draftTip(t, srv))

	// Another device pushes to the draft first.
	other := t.TempDir()
	gitCLI(t, other, "clone", "-q", url, ".")
	gitCLI(t, other, "switch", "-q", "omasiv/drafts/posts/hello")
	writeSeed(t, other, "posts/hello.md", "other device")
	gitCLI(t, other, "commit", "-q", "-am", "other")
	gitCLI(t, other, "push", "-q", url, "omasiv/drafts/posts/hello")
	moved := draftTip(t, srv)

	n, err := r.Commit(believed, []Change{{Path: "posts/hello.md", Content: []byte("mine")}}, "mine", testSig)
	if err != nil {
		t.Fatal(err)
	}
	err = r.Push(context.Background(), []Update{{Ref: draftRef, Old: believed, New: n}})
	if CodeOf(err) != CodeStale {
		t.Fatalf("want CodeStale, got %v", err)
	}
	if got := draftTip(t, srv); got != moved {
		t.Fatalf("remote moved to %s; want the other device's %s", got, moved)
	}
}

func TestPushRaceAfterAdvertisementIsRejectedByServer(t *testing.T) {
	srv := testgit.New(t)
	r, url := cloneSite(t, srv, "site")
	old := plumbing.NewHash(draftTip(t, srv))

	// The other device's commit, pushed to a side branch so the server has the object.
	other := t.TempDir()
	gitCLI(t, other, "clone", "-q", url, ".")
	gitCLI(t, other, "switch", "-q", "omasiv/drafts/posts/hello")
	writeSeed(t, other, "posts/hello.md", "raced")
	gitCLI(t, other, "commit", "-q", "-am", "raced")
	gitCLI(t, other, "push", "-q", url, "HEAD:refs/heads/race-side")
	raced := gitCLI(t, other, "rev-parse", "HEAD")

	// A pre-receive hook moves the draft after the push has read the ref and before the server
	// applies it, so the server's old-value check fails as it would for a real concurrent push.
	// git runs hooks in a quarantine that refuses update-ref, so the loose ref file is written
	// directly; the test server has only loose refs, so that is the ref the check reads. The hook
	// exits 0, so a failure can only come from the old-value check.
	hook := filepath.Join(srv.Dir("site"), "hooks", "pre-receive")
	script := "#!/bin/sh\n" +
		"if [ ! -f raced.flag ]; then\n" +
		"  touch raced.flag\n" +
		"  mkdir -p refs/heads/omasiv/drafts/posts\n" +
		"  printf '%s\\n' " + raced + " > refs/heads/omasiv/drafts/posts/hello\n" +
		"fi\n" +
		"exit 0\n"
	if err := os.WriteFile(hook, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	n, err := r.Commit(old, []Change{{Path: "posts/hello.md", Content: []byte("mine")}}, "mine", testSig)
	if err != nil {
		t.Fatal(err)
	}
	err = r.Push(context.Background(), []Update{{Ref: draftRef, Old: old, New: n}})
	// Atomic pushes report the failure as a whole; the server's log names the ref whose old value
	// did not match ("cannot lock ref ... but expected ...").
	if CodeOf(err) != CodeRejected || !strings.Contains(err.Error(), "atomic transaction failed") {
		t.Fatalf("want CodeRejected from the server's old-value check, got %v", err)
	}
	if got := draftTip(t, srv); got != raced {
		t.Fatalf("server draft = %s, want the racing device's %s", got, raced)
	}
}

func TestPushAtomicNothingMovesWhenOneLeaseIsStale(t *testing.T) {
	srv := testgit.New(t)
	r, url := cloneSite(t, srv, "site")
	mainOld := plumbing.NewHash(serverRef(t, srv, "site", "refs/heads/main"))
	draftOld := plumbing.NewHash(draftTip(t, srv))

	mainNew, err := r.Commit(mainOld, []Change{{Path: "about.md", Content: []byte("new about")}}, "publish", testSig)
	if err != nil {
		t.Fatal(err)
	}
	draftNew, err := r.Commit(draftOld, []Change{{Path: "posts/hello.md", Content: []byte("draft")}}, "draft", testSig)
	if err != nil {
		t.Fatal(err)
	}

	// Move only the draft, so its lease is stale and the publish lease is still good.
	other := t.TempDir()
	gitCLI(t, other, "clone", "-q", url, ".")
	gitCLI(t, other, "switch", "-q", "omasiv/drafts/posts/hello")
	writeSeed(t, other, "posts/hello.md", "moved")
	gitCLI(t, other, "commit", "-q", "-am", "moved")
	gitCLI(t, other, "push", "-q", url, "omasiv/drafts/posts/hello")
	moved := draftTip(t, srv)

	err = r.Push(context.Background(), []Update{
		{Ref: "refs/heads/main", Old: mainOld, New: mainNew},
		{Ref: draftRef, Old: draftOld, New: draftNew},
	})
	if CodeOf(err) != CodeStale {
		t.Fatalf("want CodeStale, got %v", err)
	}
	if got := serverRef(t, srv, "site", "refs/heads/main"); got != mainOld.String() {
		t.Fatalf("main moved to %s in a failed atomic push", got)
	}
	if got := draftTip(t, srv); got != moved {
		t.Fatalf("draft moved to %s in a failed atomic push", got)
	}
}

func TestPushCreateMustNotExist(t *testing.T) {
	srv := testgit.New(t)
	r, _ := cloneSite(t, srv, "site")
	n, err := r.Commit(plumbing.ZeroHash, []Change{{Path: "new.md", Content: []byte("n")}}, "root", testSig)
	if err != nil {
		t.Fatal(err)
	}
	// The draft already exists: a create (Old zero) must fail, and nothing moves.
	err = r.Push(context.Background(), []Update{{Ref: draftRef, Old: plumbing.ZeroHash, New: n}})
	if CodeOf(err) != CodeStale {
		t.Fatalf("create over existing ref: want CodeStale, got %v", err)
	}
	if got := draftTip(t, srv); got == n.String() {
		t.Fatalf("create overwrote the existing draft")
	}
}

func TestPushCreateNewRef(t *testing.T) {
	srv := testgit.New(t)
	r, _ := cloneSite(t, srv, "site")
	base := plumbing.NewHash(serverRef(t, srv, "site", "refs/heads/main"))
	n, err := r.Commit(base, []Change{{Path: "posts/new.md", Content: []byte("new")}}, "new draft", testSig)
	if err != nil {
		t.Fatal(err)
	}
	const newRef = "refs/heads/omasiv/drafts/posts/new"
	if err := r.Push(context.Background(), []Update{{Ref: newRef, Old: plumbing.ZeroHash, New: n}}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if got := serverRef(t, srv, "site", newRef); got != n.String() {
		t.Fatalf("created ref = %s, want %s", got, n)
	}
}

func TestFetchUpdatesRemoteTrackingRefs(t *testing.T) {
	srv := testgit.New(t)
	r, url := cloneSite(t, srv, "site")

	other := t.TempDir()
	gitCLI(t, other, "clone", "-q", url, ".")
	gitCLI(t, other, "switch", "-q", "omasiv/drafts/posts/hello")
	writeSeed(t, other, "posts/hello.md", "fetched")
	gitCLI(t, other, "commit", "-q", "-am", "fetched")
	gitCLI(t, other, "push", "-q", url, "omasiv/drafts/posts/hello")
	want := draftTip(t, srv)

	if err := r.Fetch(context.Background()); err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if got := gitCLI(t, r.dir, "rev-parse", "refs/remotes/origin/omasiv/drafts/posts/hello"); got != want {
		t.Fatalf("tracking ref = %s, want %s", got, want)
	}
	// The local branch name is untouched by Fetch (the product layer owns local refs).
	if got := gitCLI(t, r.dir, "rev-parse", "--verify", "-q", "refs/heads/main"); got == "" {
		t.Fatalf("local main missing after fetch")
	}
}

// trackingHash reads the local remote-tracking ref for the draft branch, without fetching.
func trackingHash(t *testing.T, r *Repo) (plumbing.Hash, bool) {
	t.Helper()
	ref, err := r.git.Storer.Reference("refs/remotes/origin/omasiv/drafts/posts/hello")
	if err != nil {
		return plumbing.ZeroHash, false
	}
	return ref.Hash(), true
}

func TestPushMovesTrackingRefWithoutFetch(t *testing.T) {
	srv := testgit.New(t)
	r, _ := cloneSite(t, srv, "site")
	old := plumbing.NewHash(draftTip(t, srv))

	n, err := r.Commit(old, []Change{{Path: "posts/hello.md", Content: []byte("v2")}}, "v2", testSig)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Push(context.Background(), []Update{{Ref: draftRef, Old: old, New: n}}); err != nil {
		t.Fatalf("Push: %v", err)
	}
	// No Fetch here: the push itself must have moved the tracking ref.
	if got, ok := trackingHash(t, r); !ok || got != n {
		t.Fatalf("tracking ref = %s (present %v), want %s", got, ok, n)
	}
}

func TestPushDeleteRemovesTrackingRef(t *testing.T) {
	srv := testgit.New(t)
	r, _ := cloneSite(t, srv, "site")
	old := plumbing.NewHash(draftTip(t, srv))

	if err := r.Push(context.Background(), []Update{{Ref: draftRef, Old: old}}); err != nil {
		t.Fatalf("Push delete: %v", err)
	}
	if _, ok := trackingHash(t, r); ok {
		t.Fatal("tracking ref still present after delete")
	}
	if got := draftTip(t, srv); got != "" {
		t.Fatalf("remote draft still at %s after delete", got)
	}
}

func TestBehindSaysWhenTheRemoteHasSomethingToFetch(t *testing.T) {
	srv := testgit.New(t)
	r, url := cloneSite(t, srv, "site")
	ctx := context.Background()
	behind := func(want bool, when string) {
		t.Helper()
		got, err := r.Behind(ctx)
		if err != nil || got != want {
			t.Fatalf("%s: behind = %v (%v), want %v", when, got, err, want)
		}
	}
	behind(false, "just cloned")

	other := t.TempDir()
	gitCLI(t, other, "clone", "-q", url, ".")
	gitCLI(t, other, "switch", "-q", "omasiv/drafts/posts/hello")
	writeSeed(t, other, "posts/hello.md", "changed elsewhere")
	gitCLI(t, other, "commit", "-q", "-am", "changed elsewhere")
	gitCLI(t, other, "push", "-q", url, "omasiv/drafts/posts/hello")
	behind(true, "a new commit")

	if err := r.Fetch(ctx); err != nil {
		t.Fatal(err)
	}
	behind(false, "after fetch")

	gitCLI(t, other, "push", "-q", url, "--delete", "omasiv/drafts/posts/hello")
	behind(true, "a deleted branch")
	if err := r.Fetch(ctx); err != nil {
		t.Fatal(err)
	}
	behind(false, "after fetching the deletion")
}
