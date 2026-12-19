package repo

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
)

const siteYAML = "name: Dummy Site\n"

func TestCloneIsBareWithFullHistoryAndBlobs(t *testing.T) {
	srv := testgit.New(t)
	url := seedRemote(t, srv, "site", map[string]string{"omasiv.yml": siteYAML})

	dir := filepath.Join(t.TempDir(), "clone.git")
	r, err := Clone(context.Background(), url, dir, Options{})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}

	// Bare and worktree-less: no checked-out file.
	if _, err := os.Stat(filepath.Join(dir, "omasiv.yml")); !os.IsNotExist(err) {
		t.Fatalf("clone has a checked-out file: stat err=%v", err)
	}
	// Full history: the commit count matches the remote's.
	want := gitCLI(t, srv.Dir("site"), "rev-list", "--count", "main")
	got := gitCLI(t, dir, "rev-list", "--count", "refs/heads/main")
	if want != got {
		t.Fatalf("history: clone has %s commits, remote has %s", got, want)
	}
	// Full clone (ADR 0106): every blob came with the clone, so a read needs no fetch.
	if got, err := r.ReadFile("main", "omasiv.yml"); err != nil || string(got) != siteYAML {
		t.Fatalf("ReadFile after clone: err=%v, want the file's content", err)
	}
}

func TestOpenReadsWithoutNetwork(t *testing.T) {
	srv := testgit.New(t)
	url := seedRemote(t, srv, "site", map[string]string{"omasiv.yml": siteYAML})
	dir := filepath.Join(t.TempDir(), "clone.git")
	if _, err := Clone(context.Background(), url, dir, Options{}); err != nil {
		t.Fatal(err)
	}
	srv.Stop() // Open and local reads must not need the server

	r, err := Open(dir, Options{})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got, err := r.ReadFile("main", "omasiv.yml"); err != nil || string(got) != siteYAML {
		t.Fatalf("offline read after a full clone: err=%v", err)
	}
}

func TestOpenMissingIsNotFound(t *testing.T) {
	_, err := Open(filepath.Join(t.TempDir(), "nothing"), Options{})
	if CodeOf(err) != CodeNotFound {
		t.Fatalf("want CodeNotFound, got %v", err)
	}
}

func TestFetchFileDownloadsMissingBlobAndLeavesNoRef(t *testing.T) {
	srv := testgit.New(t)
	url := seedRemote(t, srv, "site", map[string]string{"omasiv.yml": siteYAML, "posts/a.md": "A"})
	dir := filepath.Join(t.TempDir(), "clone.git")
	r, err := Clone(context.Background(), url, dir, Options{})
	if err != nil {
		t.Fatal(err)
	}

	got, err := r.FetchFile(context.Background(), "main", "posts/a.md")
	if err != nil {
		t.Fatalf("FetchFile: %v", err)
	}
	if string(got) != "A" {
		t.Fatalf("FetchFile: got %q, want %q", got, "A")
	}
	// Now local: ReadFile works offline.
	if b, err := r.ReadFile("main", "posts/a.md"); err != nil || string(b) != "A" {
		t.Fatalf("ReadFile after FetchFile: %q, %v", b, err)
	}
	// The temporary ref used by the fetch is gone.
	if h := gitCLI(t, dir, "for-each-ref", "refs/omasiv/"); h != "" {
		t.Fatalf("temporary ref left behind: %q", h)
	}
}

func TestFetchFileReadsAnOldRevision(t *testing.T) {
	srv := testgit.New(t)
	url := seedRemote(t, srv, "site", map[string]string{"a.md": "v1"})
	// A second commit changes a.md; the first revision's blob is then only in history.
	src := t.TempDir()
	gitCLI(t, src, "clone", "-q", url, ".")
	writeSeed(t, src, "a.md", "v2")
	gitCLI(t, src, "commit", "-q", "-am", "v2")
	gitCLI(t, src, "push", "-q", url, "main")
	v1 := gitCLI(t, srv.Dir("site"), "rev-list", "--max-parents=0", "main")

	dir := filepath.Join(t.TempDir(), "clone.git")
	r, err := Clone(context.Background(), url, dir, Options{})
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.FetchFile(context.Background(), v1, "a.md")
	if err != nil {
		t.Fatalf("FetchFile at old revision: %v", err)
	}
	if string(got) != "v1" {
		t.Fatalf("old revision: got %q, want v1", got)
	}
}

func TestReadFileMissingPathIsNotFound(t *testing.T) {
	srv := testgit.New(t)
	url := seedRemote(t, srv, "site", map[string]string{"a.md": "A"})
	dir := filepath.Join(t.TempDir(), "clone.git")
	r, err := Clone(context.Background(), url, dir, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.ReadFile("main", "nope.md"); CodeOf(err) != CodeNotFound {
		t.Fatalf("want CodeNotFound, got %v", err)
	}
}

func TestCloneNeedsCredentialsWhenHostAsksForThem(t *testing.T) {
	srv := testgit.New(t)
	url := seedRemote(t, srv, "site", map[string]string{"a.md": "A"})
	srv.RequireAuth("user", "s3cret")

	dir := filepath.Join(t.TempDir(), "noauth.git")
	if _, err := Clone(context.Background(), url, dir, Options{}); CodeOf(err) != CodeAuth {
		t.Fatalf("no credentials: want CodeAuth, got %v", err)
	}

	calls := 0
	opts := Options{Credentials: func(ctx context.Context) (Credential, error) {
		calls++
		return Credential{Username: "user", Password: "s3cret"}, nil
	}}
	dir2 := filepath.Join(t.TempDir(), "auth.git")
	if _, err := Clone(context.Background(), url, dir2, opts); err != nil {
		t.Fatalf("with credentials: %v", err)
	}
	if calls < 1 {
		t.Fatalf("Credentials was not called")
	}
}
