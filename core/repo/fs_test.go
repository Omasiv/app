package repo

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
)

// seedWithLink is seedRemote plus a symlink that points outside the repository.
func seedWithLink(t *testing.T, srv *testgit.Server, name string, files map[string]string) string {
	t.Helper()
	url := srv.InitBare(name)
	src := t.TempDir()
	gitCLI(t, src, "init", "-q", "-b", "main")
	for p, c := range files {
		writeSeed(t, src, p, c)
	}
	if err := os.Symlink("/etc", filepath.Join(src, "escape")); err != nil {
		t.Fatal(err)
	}
	gitCLI(t, src, "add", "-A")
	gitCLI(t, src, "commit", "-q", "-m", "seed")
	gitCLI(t, src, "push", "-q", url, "main")
	return url
}

func cloneForFS(t *testing.T, url string) (*Repo, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "clone.git")
	r, err := Clone(context.Background(), url, dir, Options{})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}
	return r, dir
}

func TestFSListsWithoutBlobsAndReadsOnceFetched(t *testing.T) {
	srv := testgit.New(t)
	url := seedWithLink(t, srv, "site", map[string]string{
		"omasiv.yml":               siteYAML,
		"content/posts/b.md":       "---\ntitle: B\n---\n",
		"content/posts/a.md":       "---\ntitle: A\n---\n",
		"content/posts/x/index.md": "x",
	})
	r, _ := cloneForFS(t, url)
	view, err := r.FS("main")
	if err != nil {
		t.Fatalf("FS: %v", err)
	}

	// Trees are local in a blob:none clone, so listing works before any file is fetched.
	des, err := fs.ReadDir(view, "content/posts")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	var names []string
	for _, d := range des {
		names = append(names, d.Name())
	}
	if len(names) != 3 || names[0] != "a.md" || names[1] != "b.md" || names[2] != "x" {
		t.Fatalf("listing = %v, want sorted a.md b.md x", names)
	}
	if info, err := fs.Stat(view, "content/posts/a.md"); err != nil || info.Size() != 0 {
		t.Fatalf("Stat before fetch = %v, %v; want size 0", info, err)
	}

	// Opening a file whose blob is missing says so, with the code the callers check.
	if _, err := fs.ReadFile(view, "omasiv.yml"); !errors.Is(err, ErrBlobNotLocal) {
		t.Fatalf("open before fetch: %v, want ErrBlobNotLocal", err)
	}
	if _, err := r.FetchFile(context.Background(), "main", "omasiv.yml"); err != nil {
		t.Fatalf("FetchFile: %v", err)
	}
	view, err = r.FS("main")
	if err != nil {
		t.Fatal(err)
	}
	got, err := fs.ReadFile(view, "omasiv.yml")
	if err != nil || string(got) != siteYAML {
		t.Fatalf("after fetch: %q, %v", got, err)
	}
}

func TestFSRefusesSymlinksAndMissingPaths(t *testing.T) {
	srv := testgit.New(t)
	url := seedWithLink(t, srv, "site", map[string]string{"omasiv.yml": siteYAML})
	r, _ := cloneForFS(t, url)
	view, err := r.FS("main")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fs.ReadFile(view, "escape"); err == nil {
		t.Fatal("a symlink was opened")
	}
	info, err := fs.Stat(view, "escape")
	if err != nil || info.Mode()&fs.ModeSymlink == 0 {
		t.Fatalf("the symlink should be listed as one: %v, %v", info, err)
	}
	if _, err := fs.Stat(view, "missing.md"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing path: %v, want ErrNotExist", err)
	}
	if _, err := fs.Stat(view, "../omasiv.yml"); err == nil {
		t.Fatal("a path outside the view was accepted")
	}
}

func TestFSIsReadOnlyAndTestsTheFSContract(t *testing.T) {
	// No symlink here: fstest opens every entry it lists, and a symlink is listed but refused by design.
	srv := testgit.New(t)
	url := seedRemote(t, srv, "site", map[string]string{"a/b.md": "---\n---\n", "c.md": "c"})
	r, _ := cloneForFS(t, url)
	for _, p := range []string{"a/b.md", "c.md"} {
		if _, err := r.FetchFile(context.Background(), "main", p); err != nil {
			t.Fatal(err)
		}
	}
	view, err := r.FS("main")
	if err != nil {
		t.Fatal(err)
	}
	// The standard library's own checker walks the view and reads every file.
	if err := fstest.TestFS(view, "a/b.md", "c.md"); err != nil {
		t.Fatalf("fstest: %v", err)
	}
	f, err := view.Open("c.md")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if b, _ := io.ReadAll(f); string(b) != "c" {
		t.Fatalf("content %q", b)
	}
}

func TestFSUnknownRevisionIsNotFound(t *testing.T) {
	srv := testgit.New(t)
	url := seedWithLink(t, srv, "site", map[string]string{"omasiv.yml": siteYAML})
	r, _ := cloneForFS(t, url)
	if _, err := r.FS("nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("FS(nope) = %v, want ErrNotFound", err)
	}
}
