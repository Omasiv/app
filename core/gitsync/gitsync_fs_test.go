package gitsync_test

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/webxsid/pressroom/core/gitsync"
)

// viewOfMain returns a device clone and the view of its publish branch.
func viewOfMain(t *testing.T, url string) (*gitsync.Repo, fs.FS) {
	t.Helper()
	r := device(t, url)
	fsys, err := r.FS(mustRev(t)(r.MainRev()))
	if err != nil {
		t.Fatalf("FS: %v", err)
	}
	return r, fsys
}

// pushWith clones the remote, lets change edit the working copy, commits
// everything and pushes to main.
func pushWith(t *testing.T, url string, change func(dir string)) {
	t.Helper()
	w := t.TempDir()
	cli(t, w, "clone", url, ".")
	change(w)
	cli(t, w, "add", "-A")
	cli(t, w, "commit", "-m", "change")
	cli(t, w, "push", "origin", "HEAD:main")
}

func names(entries []fs.DirEntry) []string {
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.Name()
	}
	return out
}

func TestFSPassesFstest(t *testing.T) {
	_, url := seed(t)
	_, fsys := viewOfMain(t, url)
	// Only content/: fstest opens every file, and static/images/big.jpg is not local.
	sub, err := fs.Sub(fsys, "content")
	if err != nil {
		t.Fatal(err)
	}
	if err := fstest.TestFS(sub, "posts/post-1.md", "posts/post-2.md", "posts/post-3.md"); err != nil {
		t.Fatal(err)
	}
}

func TestFSReadsFilesAndFolders(t *testing.T) {
	_, url := seed(t)
	pushWith(t, url, func(dir string) {
		os.MkdirAll(filepath.Join(dir, "b"), 0o755)
		for _, f := range []string{"b/x.md", "b.md", "b-a.md"} {
			os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644)
		}
	})
	_, fsys := viewOfMain(t, url)

	const post2 = "---\ntitle: Post 2\n---\n\nBody 2\n"
	if got, err := fs.ReadFile(fsys, "content/posts/post-2.md"); err != nil ||
		string(got) != post2 {
		t.Errorf("ReadFile = %q, %v", got, err)
	}
	root, err := fs.ReadDir(fsys, ".")
	// Name order, not git's tree order (which sorts the folder b as "b/").
	if want := []string{"b", "b-a.md", "b.md", "content", "static"}; err != nil ||
		!reflect.DeepEqual(names(root), want) {
		t.Fatalf("ReadDir(.) = %q, %v", names(root), err)
	}
	if !root[0].IsDir() || root[1].IsDir() || !root[1].Type().IsRegular() || !root[3].IsDir() {
		t.Errorf("root entry types are wrong: %v", root)
	}
	posts, err := fs.ReadDir(fsys, "content/posts")
	if want := []string{"post-1.md", "post-2.md", "post-3.md"}; err != nil ||
		!reflect.DeepEqual(names(posts), want) {
		t.Errorf("ReadDir(content/posts) = %q, %v", names(posts), err)
	}
	for _, e := range posts {
		if info, err := e.Info(); err != nil || !info.Mode().IsRegular() ||
			info.Size() != int64(len(post2)) {
			t.Errorf("%s: info %v, %v", e.Name(), info, err)
		}
	}
	info, err := fs.Stat(fsys, "content/posts/post-2.md")
	if err != nil || !info.Mode().IsRegular() || info.Size() != 30 || info.Name() != "post-2.md" ||
		info.IsDir() {
		t.Errorf("Stat(post-2.md) = %v, %v", info, err)
	}
	if info, err = fs.Stat(fsys, "content"); err != nil || !info.IsDir() ||
		info.Name() != "content" {
		t.Errorf("Stat(content) = %v, %v", info, err)
	}
	if info, err = fs.Stat(fsys, "."); err != nil || !info.IsDir() || info.Name() != "." {
		t.Errorf("Stat(.) = %v, %v", info, err)
	}
	if _, err := fs.ReadFile(fsys, "content"); err == nil {
		t.Error("reading a folder as a file: want an error")
	}
	if _, err := fs.ReadDir(fsys, "b.md"); err == nil {
		t.Error("listing a file: want an error")
	}
}

func TestFSMissingAndInvalidPaths(t *testing.T) { // Review Focus 5
	_, url := seed(t)
	_, fsys := viewOfMain(t, url)
	tests := []struct {
		name string
		want error
	}{
		{"nope.md", fs.ErrNotExist},
		{"content/nope/x.md", fs.ErrNotExist},
		{"content/posts/post-1.md/x", fs.ErrNotExist},
		{"/content", fs.ErrInvalid},
		{"../x", fs.ErrInvalid},
		{"content//posts", fs.ErrInvalid},
		{"content/", fs.ErrInvalid},
		{"content/../content", fs.ErrInvalid},
		{"", fs.ErrInvalid},
	}
	for _, tt := range tests {
		_, openErr := fsys.Open(tt.name)
		_, statErr := fs.Stat(fsys, tt.name)
		_, dirErr := fs.ReadDir(fsys, tt.name)
		for op, err := range map[string]error{"open": openErr, "stat": statErr, "readdir": dirErr} {
			var pe *fs.PathError
			if !errors.Is(err, tt.want) || !errors.As(err, &pe) {
				t.Errorf("%s %q: err = %v, want a PathError that is %v", op, tt.name, err, tt.want)
			}
		}
	}
}

func TestFSBlobNotLocal(t *testing.T) { // Review Focus 1
	_, url := seed(t)
	r, fsys := viewOfMain(t, url)
	const big = "static/images/big.jpg"

	info, err := fs.Stat(fsys, big)
	if err != nil || !info.Mode().IsRegular() || info.Size() != 0 {
		t.Errorf(
			"Stat of a blob that is not local = %v, %v; want a regular file of size 0",
			info,
			err,
		)
	}
	if entries, err := fs.ReadDir(fsys, "static/images"); err != nil ||
		!reflect.DeepEqual(names(entries), []string{"big.jpg"}) {
		t.Errorf("ReadDir = %q, %v", names(entries), err)
	}
	if _, err := fsys.Open(big); !errors.Is(err, gitsync.ErrBlobNotLocal) {
		t.Errorf("Open err = %v, want ErrBlobNotLocal", err)
	}

	if _, err := r.FetchFile(context.Background(), mustRev(t)(r.MainRev()), big); err != nil {
		t.Fatal(err)
	}
	if got, err := fs.ReadFile(fsys, big); err != nil || string(got) != bigImage {
		t.Errorf("after FetchFile: %d bytes, %v", len(got), err)
	}
	if info, err = fs.Stat(fsys, big); err != nil || info.Size() != int64(len(bigImage)) {
		t.Errorf("after FetchFile: Stat = %v, %v", info, err)
	}
}

func TestFSUnknownRevision(t *testing.T) { // Review Focus 2
	_, url := seed(t)
	r := device(t, url)
	for _, rev := range []string{"", "not-a-hash", strings.Repeat("0", 40), strings.Repeat("a", 40)} {
		if fsys, err := r.FS(rev); !errors.Is(err, gitsync.ErrNotFound) || fsys != nil {
			t.Errorf("FS(%q) = %v, %v; want ErrNotFound", rev, fsys, err)
		}
	}
}

func TestFSDoesNotFollowLinks(t *testing.T) { // Review Focus 3
	_, url := seed(t)
	w := t.TempDir()
	cli(t, w, "clone", url, ".")
	if err := os.Symlink("content/posts/post-1.md", filepath.Join(w, "link.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../..", filepath.Join(w, "out")); err != nil {
		t.Fatal(err)
	}
	cli(t, w, "add", "-A")
	// A submodule entry (gitlink), added to the index directly: nothing to check out.
	cli(
		t,
		w,
		"update-index",
		"--add",
		"--cacheinfo",
		"160000,"+cli(t, w, "rev-parse", "HEAD")+",sub",
	)
	cli(t, w, "commit", "-m", "links")
	cli(t, w, "push", "origin", "HEAD:main")
	_, fsys := viewOfMain(t, url)

	info, err := fs.Stat(fsys, "link.md")
	if err != nil || info.Mode()&fs.ModeSymlink == 0 || info.Mode().IsRegular() || info.IsDir() {
		t.Errorf("Stat(link.md) = %v, %v; want a symlink", info, err)
	}
	if info, err = fs.Stat(fsys, "sub"); err != nil || info.Mode()&fs.ModeIrregular == 0 ||
		info.IsDir() ||
		info.Mode().IsRegular() {
		t.Errorf("Stat(sub) = %v, %v; want an irregular entry", info, err)
	}
	root, err := fs.ReadDir(fsys, ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range root {
		switch e.Name() {
		case "link.md", "out":
			if e.Type() != fs.ModeSymlink {
				t.Errorf("%s: type %v", e.Name(), e.Type())
			}
		case "sub":
			if e.Type() != fs.ModeIrregular {
				t.Errorf("sub: type %v", e.Type())
			}
		}
	}
	for _, name := range []string{"link.md", "out", "sub"} {
		if f, err := fsys.Open(name); !errors.Is(err, fs.ErrInvalid) {
			t.Errorf("Open(%s) = %v, %v; want fs.ErrInvalid", name, f, err)
		}
	}
	if _, err := fs.ReadDir(fsys, "out"); err == nil {
		t.Error("ReadDir(out): a symlink was listed")
	}
	if _, err := fs.Stat(fsys, "out/x"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Stat(out/x) err = %v", err)
	}
	if _, err := fs.Stat(fsys, "sub/content"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Stat(sub/content) err = %v", err)
	}
}

func TestFSIsASnapshot(t *testing.T) {
	_, url := seed(t)
	r, old := viewOfMain(t, url)
	pushWith(t, url, func(dir string) {
		os.WriteFile(filepath.Join(dir, "content/posts/post-1.md"), []byte("new\n"), 0o644)
	})
	if err := r.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got, err := fs.ReadFile(old, "content/posts/post-1.md"); err != nil ||
		!strings.Contains(string(got), "Post 1") {
		t.Errorf("old view = %q, %v", got, err)
	}
	now, err := r.FS(mustRev(t)(r.MainRev()))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := fs.ReadFile(now, "content/posts/post-1.md"); err != nil ||
		string(got) != "new\n" {
		t.Errorf("new view = %q, %v", got, err)
	}
}

// The whole tree passes fstest once the large blob has been fetched.
func TestFSPassesFstestOnTheWholeTree(t *testing.T) {
	_, url := seed(t)
	r, fsys := viewOfMain(t, url)
	if _, err := r.FetchFile(context.Background(), mustRev(t)(r.MainRev()), "static/images/big.jpg"); err != nil {
		t.Fatal(err)
	}
	err := fstest.TestFS(
		fsys,
		"content/posts/post-1.md",
		"content/posts/post-2.md",
		"content/posts/post-3.md",
		"static/images/big.jpg",
	)
	if err != nil {
		t.Fatal(err)
	}
}

func TestFSOddNames(t *testing.T) {
	_, url := seed(t)
	odd := []string{
		"a b.md",
		".hidden/x.md",
		"ünï/çé.md",
		"deep/1/2/3/4/5/6/x.md",
		"-dash.md",
		"run.sh",
	}
	pushWith(t, url, func(dir string) {
		for _, f := range odd {
			p := filepath.Join(dir, f)
			os.MkdirAll(filepath.Dir(p), 0o755)
			os.WriteFile(p, []byte(f), 0o644)
		}
		os.Chmod(filepath.Join(dir, "run.sh"), 0o755)
	})
	r, fsys := viewOfMain(t, url)
	if _, err := r.FetchFile(context.Background(), mustRev(t)(r.MainRev()), "static/images/big.jpg"); err != nil {
		t.Fatal(err)
	}
	if err := fstest.TestFS(fsys, odd...); err != nil {
		t.Fatal(err)
	}
	for _, f := range odd {
		if got, err := fs.ReadFile(fsys, f); err != nil || string(got) != f {
			t.Errorf("%s: %q, %v", f, got, err)
		}
	}
	if info, err := fs.Stat(fsys, "run.sh"); err != nil || !info.Mode().IsRegular() ||
		info.Mode().Perm()&0o111 == 0 {
		t.Errorf("run.sh: %v, %v; want an executable regular file", info, err)
	}
}

func TestFSClosedFiles(t *testing.T) {
	_, url := seed(t)
	_, fsys := viewOfMain(t, url)

	f, err := fsys.Open("content/posts/post-1.md")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if n, err := f.Read(make([]byte, 10)); n != 0 || !errors.Is(err, fs.ErrClosed) {
		t.Errorf("Read after Close = %d, %v; want fs.ErrClosed", n, err)
	}
	if err := f.Close(); !errors.Is(err, fs.ErrClosed) {
		t.Errorf("second Close = %v; want fs.ErrClosed", err)
	}

	d, err := fsys.Open("content/posts")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if entries, err := d.(fs.ReadDirFile).ReadDir(-1); len(entries) != 0 ||
		!errors.Is(err, fs.ErrClosed) {
		t.Errorf("ReadDir after Close = %d entries, %v; want fs.ErrClosed", len(entries), err)
	}
	if err := d.Close(); !errors.Is(err, fs.ErrClosed) {
		t.Errorf("second Close of a folder = %v; want fs.ErrClosed", err)
	}
}

// Only a full, lower-case hash names a revision.
func TestFSMalformedRevision(t *testing.T) {
	_, url := seed(t)
	r := device(t, url)
	main := mustRev(t)(r.MainRev())
	if _, err := r.FS(main); err != nil {
		t.Fatal(err)
	}
	for _, rev := range []string{main + "00", strings.ToUpper(main), main[:39], main[:7], " " + main, main + "\n", "HEAD", "main"} {
		if fsys, err := r.FS(rev); !errors.Is(err, gitsync.ErrNotFound) || fsys != nil {
			t.Errorf("FS(%q) = %v, %v; want ErrNotFound", rev, fsys, err)
		}
	}
}
