package gitsync_test

import (
	"context"
	"errors"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
)

const heldPath = "content/posts/post-1.md"

func heldOpts(url string) gitsync.Options {
	return gitsync.Options{
		URL: url, Branch: "main", DraftPrefix: prefix, BlobLimit: 1 << 10, HoldMain: true,
	}
}

// heldDevice clones url with HoldMain on, into dir (t.TempDir() if "").
func heldDevice(t *testing.T, url, dir string) *gitsync.Repo {
	t.Helper()
	if dir == "" {
		dir = t.TempDir()
	}
	r, err := gitsync.Clone(context.Background(), dir, heldOpts(url))
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}
	return r
}

func commitMain(t *testing.T, r *gitsync.Repo, path, content, msg string) string {
	t.Helper()
	base, err := r.MainRev()
	if err != nil {
		t.Fatal(err)
	}
	rev, err := r.CommitToMain(context.Background(), gitsync.Change{
		Base: base, Message: msg, Author: who("desktop"),
		Files: map[string][]byte{path: []byte(content)},
	})
	if err != nil {
		t.Fatalf("CommitToMain %q: %v", msg, err)
	}
	return rev
}

func serverMain(t *testing.T, dir string) string {
	t.Helper()
	return cli(t, dir, "rev-parse", "main")
}

func TestHeldCommitIsLocalOnly(t *testing.T) {
	s, url := seed(t)
	a := heldDevice(t, url, "")
	tipBefore := serverMain(t, s.Dir("site"))
	before := s.Requests()
	commitMain(t, a, heldPath, "held\n", "fix typo")
	if got := s.Requests(); got != before {
		t.Fatalf("a held commit made %d requests to the host", got-before)
	}
	if serverMain(t, s.Dir("site")) != tipBefore {
		t.Fatal("the held commit reached the host")
	}
	eff, _ := a.MainRev()
	remote, _ := a.RemoteMainRev()
	if eff == remote {
		t.Fatal("MainRev should be the local tip while work is held")
	}
	b, err := a.ReadFile(eff, heldPath)
	if err != nil || string(b) != "held\n" {
		t.Fatalf("ReadFile at MainRev = %q, %v", b, err)
	}
}

func TestHeldCommitsSurviveReopen(t *testing.T) {
	_, url := seed(t)
	dir := t.TempDir()
	a := heldDevice(t, url, dir)
	commitMain(t, a, heldPath, "one\n", "first")
	commitMain(t, a, "content/posts/post-2.md", "two\n", "second")
	again, err := gitsync.Open(dir, heldOpts(url))
	if err != nil {
		t.Fatal(err)
	}
	held, err := again.HeldMain()
	if err != nil {
		t.Fatal(err)
	}
	if len(held) != 2 || held[0].Message != "first" || held[1].Message != "second" {
		t.Fatalf("HeldMain = %+v", held)
	}
	if len(held[0].Paths) != 1 || held[0].Paths[0] != heldPath {
		t.Fatalf("paths = %v", held[0].Paths)
	}
}

func TestHeldCommitChecksBase(t *testing.T) {
	_, url := seed(t)
	a := heldDevice(t, url, "")
	stale, _ := a.MainRev()
	commitMain(t, a, heldPath, "one\n", "first")
	_, err := a.CommitToMain(context.Background(), gitsync.Change{
		Base: stale, Message: "stale", Author: who("desktop"),
		Files: map[string][]byte{heldPath: []byte("two\n")},
	})
	if !errors.Is(err, gitsync.ErrConflict) {
		t.Fatalf("err = %v, want ErrConflict", err)
	}
}

func TestQuietIsReported(t *testing.T) {
	_, url := seed(t)
	a := heldDevice(t, url, "")
	base, _ := a.MainRev()
	if _, err := a.CommitToMain(context.Background(), gitsync.Change{
		Base: base, Message: "Link post", Author: who("desktop"), Quiet: true,
		Files: map[string][]byte{heldPath: []byte("uri\n")},
	}); err != nil {
		t.Fatal(err)
	}
	held, _ := a.HeldMain()
	if len(held) != 1 || !held[0].Quiet || held[0].Message != "Link post" {
		t.Fatalf("HeldMain = %+v", held)
	}
}

func TestHoldMainOffPushesAtOnce(t *testing.T) {
	s, url := seed(t)
	a := device(t, url)
	before := s.Pushes()
	rev := commitMain(t, a, heldPath, "now\n", "direct")
	if s.Pushes() != before+1 {
		t.Fatalf("pushes = %d, want 1", s.Pushes()-before)
	}
	if serverMain(t, s.Dir("site")) != rev {
		t.Fatal("host is not at the new commit")
	}
	if held, _ := a.HeldMain(); len(held) != 0 {
		t.Fatalf("HeldMain = %+v", held)
	}
}

func TestPushDraftsIgnoresHeldMain(t *testing.T) {
	s, url := seed(t)
	a := heldDevice(t, url, "")
	tip := serverMain(t, s.Dir("site"))
	commitMain(t, a, "content/posts/post-2.md", "held\n", "held")
	saveLocal(t, a, "posts/hello", "", "v1\n", "draft 1")
	res, err := a.PushDrafts(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Pushed) != 1 {
		t.Fatalf("pushed = %v", res.Pushed)
	}
	if serverMain(t, s.Dir("site")) != tip {
		t.Fatal("Sync pushed the publish branch")
	}
	if held, _ := a.HeldMain(); len(held) != 1 {
		t.Fatalf("held after sync = %d", len(held))
	}
}
