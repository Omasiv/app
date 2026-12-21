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
