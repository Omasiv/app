package gitsync_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/internal/testgit"
)

func deviceOnly(t *testing.T) *gitsync.Repo {
	t.Helper()
	r, err := gitsync.Init(t.TempDir(), gitsync.Options{Branch: "main", DraftPrefix: prefix},
		map[string][]byte{"README.md": []byte("library\n")}, "Start", who("me"))
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	return r
}

func addLocal(t *testing.T, r *gitsync.Repo, path, body string) {
	t.Helper()
	if _, err := r.CommitToMain(context.Background(), gitsync.Change{
		Base: mustRev(t)(r.MainRev()), Files: map[string][]byte{path: []byte(body)}, Message: "add " + path, Author: who("me"),
	}); err != nil {
		t.Fatalf("CommitToMain: %v", err)
	}
}

func TestDeviceOnlyReadsAndWritesWithoutANetwork(t *testing.T) {
	r := deviceOnly(t)
	addLocal(t, r, "saved/a/item.yml", "url: x\n")
	if err := r.Fetch(context.Background()); err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	got, err := r.ReadFile(mustRev(t)(r.MainRev()), "saved/a/item.yml")
	if err != nil || string(got) != "url: x\n" {
		t.Fatalf("ReadFile = %q, %v", got, err)
	}
	if r.HasRemote() {
		t.Fatal("HasRemote = true")
	}
	// A stale base is still a conflict, as it is with a remote.
	_, err = r.CommitToMain(
		context.Background(),
		gitsync.Change{
			Base:    "0000000000000000000000000000000000000000",
			Files:   map[string][]byte{"saved/a/item.yml": []byte("y")},
			Message: "m",
			Author:  who("me"),
		},
	)
	if err == nil {
		t.Fatal("a write on an unknown base succeeded")
	}
}

func TestDeviceOnlyOpensAgain(t *testing.T) {
	dir := t.TempDir()
	o := gitsync.Options{Branch: "main", DraftPrefix: prefix}
	if _, err := gitsync.Init(dir, o, map[string][]byte{"README.md": []byte("x")}, "Start", who("me")); err != nil {
		t.Fatal(err)
	}
	r, err := gitsync.Open(dir, o)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if _, err := r.MainRev(); err != nil {
		t.Fatalf("MainRev: %v", err)
	}
}

func TestAttachRemoteToAnEmptyRepositorySendsTheHistory(t *testing.T) {
	s := testgit.New(t)
	url := s.InitBare("library")
	r := deviceOnly(t)
	addLocal(t, r, "saved/a/item.yml", "url: x\n")
	if err := r.AttachRemote(context.Background(), url, "", nil, "Add the library", who("me")); err != nil {
		t.Fatalf("AttachRemote: %v", err)
	}
	if !r.HasRemote() {
		t.Fatal("HasRemote = false after attach")
	}
	rev := mustRev(t)(r.MainRev())
	if got := cli(t, s.Dir("library"), "show", rev+":saved/a/item.yml"); got != "url: x" {
		t.Fatalf("remote file = %q", got)
	}
	if n := len(strings.Fields(cli(t, s.Dir("library"), "log", "--format=%H", "main"))); n != 2 {
		t.Fatalf("remote history has %d commits, want 2 (history kept)", n)
	}
	// Writes now reach the host.
	addLocal(t, r, "saved/b/item.yml", "url: y\n")
	if got := cli(t, s.Dir("library"), "show", "main:saved/b/item.yml"); got != "url: y" {
		t.Fatalf("a write after attach did not reach the host: %q", got)
	}
}

func TestAttachRemoteToARepositoryWithAREADMEAddsOneCommit(t *testing.T) {
	s, url := seed(t) // has content/posts/*, not saved/
	r := deviceOnly(t)
	addLocal(t, r, "saved/a/item.yml", "url: x\n")
	if err := r.AttachRemote(context.Background(), url, "", nil, "Add the library", who("me")); err != nil {
		t.Fatalf("AttachRemote: %v", err)
	}
	if got := serverFile(t, s, "main", "saved/a/item.yml"); got != "url: x" {
		t.Fatalf("remote file = %q", got)
	}
	if got := serverFile(t, s, "main", "content/posts/post-1.md"); !strings.Contains(
		got,
		"Body 1",
	) {
		t.Fatalf("the host's own files were lost: %q", got)
	}
}

func TestAttachRemoteRefusesDifferentContentAtTheSamePath(t *testing.T) {
	s, url := seed(t)
	r, err := gitsync.Init(t.TempDir(), gitsync.Options{Branch: "main", DraftPrefix: prefix},
		map[string][]byte{"content/posts/post-1.md": []byte("mine\n")}, "Start", who("me"))
	if err != nil {
		t.Fatal(err)
	}
	err = r.AttachRemote(context.Background(), url, "", nil, "Add", who("me"))
	if !errors.Is(err, gitsync.ErrRemoteNotEmpty) {
		t.Fatalf("err = %v, want ErrRemoteNotEmpty", err)
	}
	if r.HasRemote() {
		t.Fatal("a failed attach left a remote behind")
	}
	if _, err := r.MainRev(); err != nil {
		t.Fatalf("local history lost: %v", err)
	}
	_ = s
}

func TestDetachRemoteKeepsEverythingReadable(t *testing.T) {
	s, url := seed(t) // big.jpg is over the blob limit, so a clone leaves it on the server
	r := device(t, url)
	if _, err := r.ReadFile(mustRev(t)(r.MainRev()), "static/images/big.jpg"); !errors.Is(
		err,
		gitsync.ErrBlobNotLocal,
	) {
		t.Fatalf("setup: big.jpg is local (%v); the test needs a partial clone", err)
	}
	if err := r.DetachRemote(context.Background()); err != nil {
		t.Fatalf("DetachRemote: %v", err)
	}
	if r.HasRemote() {
		t.Fatal("still has a remote")
	}
	rev := mustRev(t)(r.MainRev())
	if got, err := r.ReadFile(rev, "static/images/big.jpg"); err != nil || len(got) == 0 {
		t.Fatalf("a file that was on the server is unreadable after unlinking: %v", err)
	}
	// It works offline from now on, and can be attached again.
	addLocal(t, r, "saved/a/item.yml", "url: x\n")
	if err := r.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := r.AttachRemote(context.Background(), url, "", nil, "Add", who("me")); err != nil {
		t.Fatalf("re-attach: %v", err)
	}
	if got := serverFile(t, s, "main", "saved/a/item.yml"); got != "url: x" {
		t.Fatalf("remote file = %q", got)
	}
}

func TestDetachRemoteFailsOfflineAndChangesNothing(t *testing.T) {
	s, url := seed(t)
	r := device(t, url)
	s.Stop()
	if err := r.DetachRemote(context.Background()); err == nil {
		t.Fatal("unlinking offline succeeded though a file was still on the server")
	}
	if !r.HasRemote() {
		t.Fatal("a failed unlink dropped the remote")
	}
}
