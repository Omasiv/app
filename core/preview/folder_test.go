package preview

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Omasiv/app/core/site"
)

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

func syncTo(t *testing.T, dir string, main fs.FS, draft *site.View) Lacks {
	t.Helper()
	l, err := Sync(dir, main, draft)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestSyncWritesTheSiteAndSaysWhatItLeavesOut(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "preview", "one")
	got := syncTo(t, dir, fstest.MapFS{
		"hugo.toml":          {Data: []byte("title='x'")},
		"content/posts/a.md": {Data: []byte("A")},
		"bin/build":          {Data: []byte("#!/bin/sh"), Mode: 0o755},
		"themes/t":           {Mode: fs.ModeIrregular},
		"link":               {Mode: fs.ModeSymlink, Data: []byte("../etc/passwd")},
		".git/config":        {Data: []byte("never")},
		manifestName:         {Data: []byte("the site's own")},
	}, nil)
	if read(t, dir, "hugo.toml") != "title='x'" || read(t, dir, "content/posts/a.md") != "A" {
		t.Fatal("the files were not written")
	}
	for _, p := range []string{"themes/t", "link", ".git/config"} {
		if exists(dir, p) {
			t.Errorf("%s was written", p)
		}
	}
	if read(t, dir, manifestName) == "the site's own" {
		t.Error("the site's file took the place of the manifest")
	}
	if info, err := os.Stat(filepath.Join(dir, "bin/build")); err != nil || info.Mode()&0o100 == 0 {
		t.Errorf("a program can't be run: %v, %v", info, err)
	}
	if want := (Lacks{Submodules: []string{"themes/t"}, Links: []string{"link"}}); !reflect.DeepEqual(got, want) {
		t.Errorf("lacks %+v, want %+v", got, want)
	}
}

func TestSyncWritesOnlyWhatChangedAndRemovesOnlyItsOwn(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "mine.txt", "mine")
	syncTo(t, dir, siteOf(map[string]string{"a.md": "one", "docs/b.md": "two", "keep.md": "same", "package-lock.json": "{}"}), nil)
	put(t, dir, "node_modules/x/index.js", "dep")
	put(t, dir, "docs2/built.html", "built")
	put(t, dir, "package-lock.json", "written by the install")
	old := time.Unix(1700000000, 0)
	if err := os.Chtimes(filepath.Join(dir, "keep.md"), old, old); err != nil {
		t.Fatal(err)
	}

	syncTo(t, dir, siteOf(map[string]string{"a.md": "ONE", "keep.md": "same", "package-lock.json": "{}"}), nil)
	if read(t, dir, "a.md") != "ONE" || exists(dir, "docs") {
		t.Errorf("a.md %q, docs is there: %v", read(t, dir, "a.md"), exists(dir, "docs"))
	}
	for p, want := range map[string]string{
		"mine.txt": "mine", "node_modules/x/index.js": "dep", "docs2/built.html": "built",
		"package-lock.json": "written by the install",
	} {
		if got := read(t, dir, p); got != want {
			t.Errorf("%s = %q, want %q", p, got, want)
		}
	}
	if info, _ := os.Stat(filepath.Join(dir, "keep.md")); !info.ModTime().Equal(old) {
		t.Error("an unchanged file was written again, which wakes the generator's watcher")
	}
}

func TestSyncPutsBackAFileThatIsGone(t *testing.T) {
	dir := t.TempDir()
	main := siteOf(map[string]string{"a.md": "A"})
	syncTo(t, dir, main, nil)
	if err := os.Remove(filepath.Join(dir, "a.md")); err != nil {
		t.Fatal(err)
	}
	syncTo(t, dir, main, nil)
	if read(t, dir, "a.md") != "A" {
		t.Error("the file was not written again")
	}
}

func TestSyncTurnsAFileIntoAFolder(t *testing.T) {
	dir := t.TempDir()
	syncTo(t, dir, siteOf(map[string]string{"post": "x"}), nil)
	syncTo(t, dir, siteOf(map[string]string{"post/index.md": "y"}), nil)
	if read(t, dir, "post/index.md") != "y" {
		t.Error(read(t, dir, "post/index.md"))
	}
	syncTo(t, dir, siteOf(map[string]string{"post": "x"}), nil)
	if read(t, dir, "post") != "x" {
		t.Error(read(t, dir, "post"))
	}
}

func TestSyncPutsTheDraftOverTheSite(t *testing.T) {
	dir := t.TempDir()
	main := siteOf(map[string]string{"a.md": "published", "gone.md": "g", "new-on-main.md": "n"})
	// The draft was started before new-on-main.md was published, so only the files it touched count.
	draft := &site.View{
		Touched: []string{"a.md", "gone.md", "pic.jpg"},
		FS:      siteOf(map[string]string{"a.md": "draft", "pic.jpg": "jpg"}),
	}
	syncTo(t, dir, main, draft)
	if read(t, dir, "a.md") != "draft" || read(t, dir, "pic.jpg") != "jpg" || exists(dir, "gone.md") || !exists(dir, "new-on-main.md") {
		t.Fatalf("a.md %q, pic.jpg %q, gone.md %v, new-on-main.md %v",
			read(t, dir, "a.md"), read(t, dir, "pic.jpg"), exists(dir, "gone.md"), exists(dir, "new-on-main.md"))
	}
	syncTo(t, dir, main, nil) // another post is opened
	if read(t, dir, "a.md") != "published" || exists(dir, "pic.jpg") || read(t, dir, "gone.md") != "g" {
		t.Error("the draft was left in the folder")
	}
}

func TestSyncNeverWritesOutsideTheFolder(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, "content")); err != nil {
		t.Fatal(err)
	}
	if _, err := Sync(dir, siteOf(map[string]string{"content/a.md": "x"}), nil); err == nil || exists(outside, "a.md") {
		t.Errorf("err %v, written outside: %v", err, exists(outside, "a.md"))
	}
}
