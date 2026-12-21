package bridge

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/Omasiv/app/core/wire"
)

func TestNotePicturesOverTheBridge(t *testing.T) {
	dir, uploads, cache := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "pictures")
	mustValue(t, LibraryCreate(dir), &wire.LibraryStatus{})
	picture := []byte("\x89PNG\r\n\x1a\n-picture")
	file := filepath.Join(uploads, "a.png")
	if err := os.WriteFile(file, picture, 0o600); err != nil {
		t.Fatal(err)
	}

	added := NotePictureAdd(dir, uploads, file)
	if added.Code != "" || len(added.Value) != len("pictures/")+32+len(".png") {
		t.Fatalf("add = %+v", added)
	}
	got := NotePictureFile(dir, added.Value, cache)
	if got.Code != "" || filepath.Dir(got.Path) != cache {
		t.Fatalf("file = %+v", got)
	}
	if data, err := os.ReadFile(got.Path); err != nil || !bytes.Equal(data, picture) {
		t.Fatalf("cached %q, %v", data, err)
	}
	if again := NotePictureFile(dir, added.Value, cache); again.Path != got.Path {
		t.Fatalf("again = %+v", again)
	}

	if r := NotePictureAdd(dir, uploads, filepath.Join(t.TempDir(), "outside.png")); r.Code != "invalid" {
		t.Errorf("outside the upload folder: %q", r.Code)
	}
	text := filepath.Join(uploads, "b.txt")
	_ = os.WriteFile(text, []byte("hello"), 0o600)
	if r := NotePictureAdd(dir, uploads, text); r.Code != "invalid" {
		t.Errorf("not a picture: %q", r.Code)
	}
	if r := NotePictureFile(dir, "../README.md", cache); r.Code != "notFound" {
		t.Errorf("not a picture link: %q", r.Code)
	}
}

func TestLibraryPicturesOverTheBridge(t *testing.T) {
	dir, uploads := t.TempDir(), t.TempDir()
	mustValue(t, LibraryCreate(dir), &wire.LibraryStatus{})
	file := filepath.Join(uploads, "a.png")
	if err := os.WriteFile(file, []byte("\x89PNG\r\n\x1a\n-picture"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := NotePictureAdd(dir, uploads, file).Value
	var n wire.Note
	mustValue(t, NoteCreate(dir, "Trip", "![]("+link+")\n", `[]`), &n)

	var list []wire.LibraryPicture
	mustValue(t, LibraryPictures(dir), &list)
	if len(list) != 1 || list[0].Link != link || list[0].Added == "" || len(list[0].UsedBy) != 1 || list[0].UsedBy[0].ID != n.ID {
		t.Fatalf("list = %+v", list)
	}
	links := `["` + link + `"]`
	if r := NotePicturesDelete(dir, links, false); r.Code != wire.CodeInUse {
		t.Fatalf("in use: %+v", r)
	}
	if r := NotePicturesDelete(dir, links, true); r.Code != "" {
		t.Fatalf("unlinked: %+v", r)
	}
	var after wire.Note
	mustValue(t, NoteGet(dir, n.ID), &after)
	if after.Body != "" {
		t.Fatalf("body after unlink = %q", after.Body)
	}
	if r := NotePicturesDelete(dir, links, true); r.Code != "notFound" {
		t.Fatalf("gone: %+v", r)
	}
	if r := NotePicturesDelete(dir, `not json`, false); r.Code != "invalid" {
		t.Fatalf("bad links: %+v", r)
	}
}
