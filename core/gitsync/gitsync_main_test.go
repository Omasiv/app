package gitsync_test

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/internal/testgit"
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

func pushMain(t *testing.T, r *gitsync.Repo) string {
	t.Helper()
	rev, err := r.PushMain(context.Background(), nil)
	if err != nil {
		t.Fatalf("PushMain: %v", err)
	}
	return rev
}

func serverLog(t *testing.T, dir string) string {
	t.Helper()
	return cli(t, dir, "log", "--format=%s", "main")
}

func TestPushMainIsOnePush(t *testing.T) {
	s, url := seed(t)
	a := heldDevice(t, url, "")
	commitMain(t, a, heldPath, "1\n", "one")
	commitMain(t, a, "content/posts/post-2.md", "2\n", "two")
	commitMain(t, a, "content/posts/post-3.md", "3\n", "three")
	local, _ := a.MainRev()
	before := s.Pushes()
	rev := pushMain(t, a)
	if s.Pushes() != before+1 {
		t.Fatalf("pushes = %d, want 1", s.Pushes()-before)
	}
	if rev != local || serverMain(t, s.Dir("site")) != local {
		t.Fatalf("host at %s, want %s", serverMain(t, s.Dir("site")), local)
	}
	if held, _ := a.HeldMain(); len(held) != 0 {
		t.Fatalf("still held: %+v", held)
	}
	log := serverLog(t, s.Dir("site"))
	for _, m := range []string{"one", "two", "three"} {
		if !strings.Contains(log, m) {
			t.Fatalf("host log %q lacks %q", log, m)
		}
	}
}

func TestPushMainNothingHeld(t *testing.T) {
	s, url := seed(t)
	a := heldDevice(t, url, "")
	before := s.Requests()
	if rev := pushMain(t, a); rev != "" {
		t.Fatalf("rev = %q", rev)
	}
	if s.Requests() != before {
		t.Fatal("PushMain with nothing held used the network")
	}
}

func TestPushMainReplaysOntoMovedHost(t *testing.T) {
	s, url := seed(t)
	a := heldDevice(t, url, "")
	b := device(t, url)
	commitMain(t, a, heldPath, "mine\n", "a edit")
	commitMain(t, b, "content/posts/post-2.md", "theirs\n", "b edit")
	pushMain(t, a)
	tip := serverMain(t, s.Dir("site"))
	if got := serverFile(t, s, tip, heldPath); got != "mine" {
		t.Fatalf("a's file = %q", got)
	}
	if got := serverFile(t, s, tip, "content/posts/post-2.md"); got != "theirs" {
		t.Fatalf("b's file = %q", got)
	}
	if !strings.Contains(serverLog(t, s.Dir("site")), "a edit") {
		t.Fatal("a's commit message is missing")
	}
}

// blockedSetup leaves a with a held edit of heldPath that b also changed on the host.
func blockedSetup(t *testing.T) (s *testgit.Server, a *gitsync.Repo, tip string) {
	t.Helper()
	s, url := seed(t)
	a = heldDevice(t, url, "")
	b := device(t, url)
	commitMain(t, a, heldPath, "mine\n", "a edit")
	commitMain(t, b, heldPath, "theirs\n", "b edit")
	tip = serverMain(t, s.Dir("site"))
	_, err := a.PushMain(context.Background(), nil)
	if !errors.Is(err, gitsync.ErrConflict) {
		t.Fatalf("PushMain err = %v, want ErrConflict", err)
	}
	return s, a, tip
}

func TestPushMainOverlapBlocks(t *testing.T) {
	s, a, tip := blockedSetup(t)
	if serverMain(t, s.Dir("site")) != tip {
		t.Fatal("a blocked push changed the host")
	}
	held, _ := a.HeldMain()
	if len(held) != 1 || len(held[0].Blocked) != 1 || held[0].Blocked[0] != heldPath {
		t.Fatalf("HeldMain = %+v", held)
	}
}

func TestResolveHeldMine(t *testing.T) {
	s, a, _ := blockedSetup(t)
	held, _ := a.HeldMain()
	if err := a.ResolveHeld(held[0].Rev, "mine"); err != nil {
		t.Fatal(err)
	}
	pushMain(t, a)
	if got := serverFile(t, s, serverMain(t, s.Dir("site")), heldPath); got != "mine" {
		t.Fatalf("host has %q", got)
	}
}

func TestResolveHeldTheirs(t *testing.T) {
	s, a, tip := blockedSetup(t)
	held, _ := a.HeldMain()
	if err := a.ResolveHeld(held[0].Rev, "theirs"); err != nil {
		t.Fatal(err)
	}
	if h, _ := a.HeldMain(); len(h) != 0 {
		t.Fatalf("still held: %+v", h)
	}
	pushMain(t, a)
	if serverMain(t, s.Dir("site")) != tip {
		t.Fatal("host moved")
	}
	if got := serverFile(t, s, tip, heldPath); got != "theirs" {
		t.Fatalf("host has %q", got)
	}
}

func TestDiscardHeldOne(t *testing.T) {
	_, url := seed(t)
	a := heldDevice(t, url, "")
	first := commitMain(t, a, heldPath, "1\n", "one")
	commitMain(t, a, "content/posts/post-2.md", "2\n", "two")
	if err := a.DiscardHeld(first); err != nil {
		t.Fatal(err)
	}
	held, _ := a.HeldMain()
	if len(held) != 1 || held[0].Message != "two" {
		t.Fatalf("HeldMain = %+v", held)
	}
	rev, _ := a.MainRev()
	if b, _ := a.ReadFile(rev, heldPath); string(b) == "1\n" {
		t.Fatal("discarded change is still there")
	}
}

func TestDiscardHeldAll(t *testing.T) {
	_, url := seed(t)
	a := heldDevice(t, url, "")
	commitMain(t, a, heldPath, "1\n", "one")
	commitMain(t, a, "content/posts/post-2.md", "2\n", "two")
	if err := a.DiscardHeld(""); err != nil {
		t.Fatal(err)
	}
	if held, _ := a.HeldMain(); len(held) != 0 {
		t.Fatalf("HeldMain = %+v", held)
	}
	eff, _ := a.MainRev()
	remote, _ := a.RemoteMainRev()
	if eff != remote {
		t.Fatal("MainRev is not the host tip after discarding everything")
	}
}

func TestDiscardHeldRefusesWhenLaterTouchesSamePath(t *testing.T) {
	_, url := seed(t)
	a := heldDevice(t, url, "")
	first := commitMain(t, a, heldPath, "1\n", "one")
	commitMain(t, a, heldPath, "2\n", "two")
	if err := a.DiscardHeld(first); err == nil {
		t.Fatal("discarding a change a later one builds on should be refused")
	}
	if held, _ := a.HeldMain(); len(held) != 2 {
		t.Fatalf("HeldMain = %+v", held)
	}
}

func TestPushMainExtraAmendsLast(t *testing.T) {
	s, url := seed(t)
	a := heldDevice(t, url, "")
	commitMain(t, a, heldPath, "1\n", "one")
	commitMain(t, a, "content/posts/post-2.md", "2\n", "two")
	countBefore := cli(t, s.Dir("site"), "rev-list", "--count", "main")
	if _, err := a.PushMain(context.Background(), map[string][]byte{"marker.txt": []byte("tok")}); err != nil {
		t.Fatal(err)
	}
	tip := serverMain(t, s.Dir("site"))
	if got := serverFile(t, s, tip, "marker.txt"); got != "tok" {
		t.Fatalf("marker = %q", got)
	}
	countAfter := cli(t, s.Dir("site"), "rev-list", "--count", "main")
	if n, m := atoi(t, countBefore), atoi(t, countAfter); m != n+2 {
		t.Fatalf("commits %d → %d, want +2", n, m)
	}
	if got := cli(t, s.Dir("site"), "log", "-1", "--format=%s", "main"); got != "two" {
		t.Fatalf("last message = %q", got)
	}
}

func TestPushMainOffline(t *testing.T) {
	s, url := seed(t)
	a := heldDevice(t, url, "")
	commitMain(t, a, heldPath, "1\n", "one")
	s.Stop()
	if _, err := a.PushMain(context.Background(), nil); err == nil {
		t.Fatal("PushMain offline should fail")
	}
	if held, _ := a.HeldMain(); len(held) != 1 {
		t.Fatalf("HeldMain = %+v", held)
	}
}

func atoi(t *testing.T, s string) int {
	t.Helper()
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestFetchRebasesHeldOntoHost(t *testing.T) {
	_, url := seed(t)
	a := heldDevice(t, url, "")
	b := device(t, url)
	commitMain(t, a, heldPath, "mine\n", "a edit")
	commitMain(t, b, "content/posts/post-2.md", "theirs\n", "b edit")
	if err := a.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	rev, _ := a.MainRev()
	if got, _ := a.ReadFile(rev, "content/posts/post-2.md"); string(got) != "theirs\n" {
		t.Fatalf("the host's newer change is hidden while work is held: %q", got)
	}
	if got, _ := a.ReadFile(rev, heldPath); string(got) != "mine\n" {
		t.Fatalf("held change lost: %q", got)
	}
	if held, _ := a.HeldMain(); len(held) != 1 || held[0].Message != "a edit" {
		t.Fatalf("HeldMain = %+v", held)
	}
}

func TestFetchMarksClashingHeld(t *testing.T) {
	_, url := seed(t)
	a := heldDevice(t, url, "")
	b := device(t, url)
	commitMain(t, a, heldPath, "mine\n", "a edit")
	commitMain(t, b, heldPath, "theirs\n", "b edit")
	if err := a.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	held, _ := a.HeldMain()
	if len(held) != 1 || len(held[0].Blocked) != 1 {
		t.Fatalf("HeldMain = %+v", held)
	}
	rev, _ := a.MainRev()
	if got, _ := a.ReadFile(rev, heldPath); string(got) != "mine\n" {
		t.Fatalf("held change lost: %q", got)
	}
}

func TestSameContentOnHostIsNotAClash(t *testing.T) {
	s, url := seed(t)
	a := heldDevice(t, url, "")
	b := device(t, url)
	commitMain(t, a, heldPath, "same\n", "a edit")
	commitMain(t, b, heldPath, "same\n", "b edit")
	if _, err := a.PushMain(context.Background(), nil); err != nil {
		t.Fatalf("PushMain: %v", err)
	}
	if got := serverFile(t, s, serverMain(t, s.Dir("site")), heldPath); got != "same" {
		t.Fatalf("host has %q", got)
	}
}

func TestMainConflictFilesAndResolution(t *testing.T) {
	_, url := seed(t)
	a := heldDevice(t, url, "")
	b := heldDevice(t, url, "")
	base, err := a.MainRev()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.CommitToMain(context.Background(), gitsync.Change{Base: base, Files: map[string][]byte{"notes/one.md": []byte("local"), "notes/two.md": []byte("local two")}, Message: "local", Author: who("desktop")}); err != nil {
		t.Fatal(err)
	}
	bRev, _ := b.MainRev()
	if _, err := b.CommitToMain(context.Background(), gitsync.Change{Base: bRev, Files: map[string][]byte{"notes/one.md": []byte("remote")}, Message: "remote", Author: who("desktop")}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.PushMain(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if err := a.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	conflicts, err := a.MainConflictFiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(conflicts) != 1 || conflicts[0].Path != "notes/one.md" ||
		string(conflicts[0].Local) != "local" ||
		string(conflicts[0].Remote) != "remote" {
		t.Fatalf("conflicts = %#v", conflicts)
	}
	local, _ := a.MainRev()
	remote, _ := a.RemoteMainRev()
	if err := a.ResolveMainFiles(local, remote, map[string]string{"notes/one.md": "remote"}); err != nil {
		t.Fatal(err)
	}
	rev, _ := a.MainRev()
	if got, err := a.ReadFile(rev, "notes/one.md"); err != nil || string(got) != "remote" {
		t.Fatalf("conflict choice = %q, %v", got, err)
	}
	if got, err := a.ReadFile(rev, "notes/two.md"); err != nil || string(got) != "local two" {
		t.Fatalf("unrelated local file = %q, %v", got, err)
	}
}
