package gitsync

import (
	"fmt"
	"io/fs"
	"reflect"
	"testing"
	"time"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/filemode"
	"github.com/go-git/go-git/v6/plumbing/object"
)

// Walking a big site must read each folder's tree once, not once per path
// that passes through it (review finding: lookups were quadratic).
func TestFSReadsEachTreeOnce(t *testing.T) {
	_, r, _ := leaseSetup(t)
	const bundles = 300
	files := map[string][]byte{"content/about.md": []byte("about\n")}
	for i := range bundles {
		files[fmt.Sprintf("content/posts/post-%04d/index.md", i)] = []byte("---\ntitle: T\n---\n")
	}
	blobs, err := r.writeBlobs(files)
	if err != nil {
		t.Fatal(err)
	}
	tip, err := r.tracking("main")
	if err != nil {
		t.Fatal(err)
	}
	c, err := r.commitOn(tip, blobs, "big", Author{Name: "x", Email: "x@x", When: time.Unix(1, 0)})
	if err != nil {
		t.Fatal(err)
	}
	fsys, err := r.FS(c.String())
	if err != nil {
		t.Fatal(err)
	}

	seen := 0
	for range 2 { // the second walk must cost nothing new
		err = fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			seen++
			if d.IsDir() {
				return nil
			}
			if _, err := fs.Stat(fsys, name); err != nil {
				return err
			}
			_, err = fs.ReadFile(fsys, name)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if want := 2 * (1 + 2 + 1 + 2*bundles); seen != want { // ., content, about.md, posts, bundles and their index.md
		t.Fatalf("walked %d entries, want %d", seen, want)
	}
	trees := 2 + bundles // content, content/posts and each bundle; the root comes with the commit
	if got := fsys.(*revFS).decodes; got > trees {
		t.Errorf("%d tree reads for %d trees: lookups are not cached", got, trees)
	}
}

// A tree written by hand can hold names no checkout could create. The view
// leaves them out, so nothing downstream sees a name that is not one path part.
func TestFSLeavesOutBadEntryNames(t *testing.T) {
	file := func(name string, h byte) object.TreeEntry {
		return object.TreeEntry{
			Name: name,
			Mode: filemode.Regular,
			Hash: plumbing.NewHash(fmt.Sprintf("%040x", h)),
		}
	}
	folder := func(name string, h byte) object.TreeEntry {
		return object.TreeEntry{
			Name: name,
			Mode: filemode.Dir,
			Hash: plumbing.NewHash(fmt.Sprintf("%040x", h)),
		}
	}
	tree := &object.Tree{Entries: []object.TreeEntry{
		file(
			"ok.md",
			1,
		), folder("x/y", 2), folder("a/../../secret", 3), file("..", 4), file(".", 5),
		file(
			"",
			6,
		), file("nul\x00byte", 7), file("dup.md", 8), folder("dup.md", 9), file("dup.md", 10),
		file("back\\slash.md", 11), file(".git", 12), folder("posts", 13),
	}}
	d := (&revFS{}).newDir(tree)

	var got []string
	for _, e := range d.list {
		got = append(got, e.Name())
	}
	want := []string{".git", "back\\slash.md", "dup.md", "ok.md", "posts"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("listing = %q, want %q", got, want)
	}
	if len(d.byName) != len(want) {
		t.Errorf("%d names indexed, want %d", len(d.byName), len(want))
	}
	// The first of several entries with one name wins, in the listing and in lookups.
	if e := d.byName["dup.md"]; e.Hash != plumbing.NewHash(fmt.Sprintf("%040x", 8)) ||
		e.Mode != filemode.Regular {
		t.Errorf("dup.md resolves to %+v", e)
	}
	for _, e := range d.list {
		if e.Name() == "dup.md" && e.IsDir() {
			t.Error("dup.md is listed as the later folder")
		}
	}
}
