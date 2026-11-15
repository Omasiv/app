package gitsync

import (
	"fmt"
	"io/fs"
	"testing"
	"time"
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
