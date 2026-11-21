package api

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/webxsid/pressroom/core/gitsync"
)

// partialFS is a site as the clone shows it: some files are too large to be
// on the device, some entries are submodules or symlinks.
type partialFS struct {
	fstest.MapFS
	missing map[string]bool
}

func (p partialFS) Open(name string) (fs.File, error) {
	if p.missing[name] {
		return nil, gitsync.ErrBlobNotLocal
	}
	return p.MapFS.Open(name)
}

func (p partialFS) ReadFile(name string) ([]byte, error) {
	if p.missing[name] {
		return nil, gitsync.ErrBlobNotLocal
	}
	return p.MapFS.ReadFile(name)
}

func file(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }

func read(t *testing.T, dir, p string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(p)))
	if err != nil {
		return "<" + err.Error() + ">"
	}
	return string(b)
}

func exists(dir, p string) bool {
	_, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(p)))
	return err == nil
}

func TestSyncWorkspaceWritesTheSite(t *testing.T) {
	dir := t.TempDir()
	site := partialFS{MapFS: fstest.MapFS{
		"hugo.toml":          file("title='x'"),
		"content/posts/a.md": file("A"),
		"static/img/big.jpg": {Data: nil}, // present in the tree, not on the device
		"themes/t":           {Mode: fs.ModeIrregular},
		"link":               {Mode: fs.ModeSymlink, Data: []byte("../etc/passwd")},
		".git/config":        file("never"),
	}, missing: map[string]bool{"static/img/big.jpg": true}}
	res, err := syncWorkspace(site, dir)
	if err != nil {
		t.Fatal(err)
	}
	if read(t, dir, "hugo.toml") != "title='x'" || read(t, dir, "content/posts/a.md") != "A" {
		t.Fatal("files were not written")
	}
	for _, p := range []string{"static/img/big.jpg", "themes/t", "link", ".git/config"} {
		if exists(dir, p) {
			t.Errorf("%s was written", p)
		}
	}
	if !reflect.DeepEqual(res.NotOnDevice, []string{"static/img/big.jpg"}) ||
		!reflect.DeepEqual(res.Submodules, []string{"themes/t"}) {
		t.Errorf("result = %+v", res)
	}
}

func TestSyncWorkspaceKeepsWhatTheGeneratorMade(t *testing.T) {
	dir := t.TempDir()
	site := partialFS{
		MapFS: fstest.MapFS{"a.md": file("one"), "docs/b.md": file("two"), "keep.md": file("same")},
	}
	if _, err := syncWorkspace(site, dir); err != nil {
		t.Fatal(err)
	}
	// The generator and the user add files of their own.
	for p, c := range map[string]string{"node_modules/x/index.js": "dep", "public/index.html": "built", "Gemfile.lock": "locked"} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(filepath.FromSlash(p))), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(p)), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	info, _ := os.Stat(filepath.Join(dir, "keep.md"))
	// The site changes: a.md edited, docs/b.md deleted.
	site2 := partialFS{MapFS: fstest.MapFS{"a.md": file("ONE"), "keep.md": file("same")}}
	res, err := syncWorkspace(site2, dir)
	if err != nil {
		t.Fatal(err)
	}
	if read(t, dir, "a.md") != "ONE" || exists(dir, "docs/b.md") || exists(dir, "docs") {
		t.Errorf("a.md = %q, docs/b.md exists: %v", read(t, dir, "a.md"), exists(dir, "docs/b.md"))
	}
	for _, p := range []string{"node_modules/x/index.js", "public/index.html", "Gemfile.lock"} {
		if !exists(dir, p) {
			t.Errorf("%s was removed", p)
		}
	}
	after, _ := os.Stat(filepath.Join(dir, "keep.md"))
	if !after.ModTime().Equal(info.ModTime()) {
		t.Error("an unchanged file was rewritten (it would wake the generator's watcher)")
	}
	if res.Written != 1 || res.Removed != 1 {
		t.Errorf("written %d removed %d", res.Written, res.Removed)
	}
}

func TestSyncWorkspaceNeverTouchesFilesItDidNotWrite(t *testing.T) {
	dir := t.TempDir()
	// The user made a file of their own where the site has one later.
	if err := os.WriteFile(filepath.Join(dir, "mine.txt"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := syncWorkspace(partialFS{MapFS: fstest.MapFS{"a.md": file("x")}}, dir); err != nil {
		t.Fatal(err)
	}
	if read(t, dir, "mine.txt") != "mine" {
		t.Error("a file the sync did not write was changed")
	}
}

func TestWriteWorkspaceFileStaysInside(t *testing.T) {
	dir := t.TempDir()
	for _, bad := range []string{"../x.md", "/abs.md", "a/../../x.md", ""} {
		if err := writeWorkspaceFile(dir, bad, []byte("x")); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	if err := writeWorkspaceFile(dir, "content/a.md", []byte("x")); err != nil ||
		read(t, dir, "content/a.md") != "x" {
		t.Errorf("good path: %v", err)
	}
}
