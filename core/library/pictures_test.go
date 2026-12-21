package library

import (
	"bytes"
	"context"
	"testing"

	"github.com/Omasiv/app/core/repo"
)

var pngBytes = []byte("\x89PNG\r\n\x1a\n-a-small-picture")

func TestAddAndReadAPicture(t *testing.T) {
	_, r := newLibrary(t)
	ctx := context.Background()
	link, err := AddPicture(r, pngBytes, t0)
	if err != nil {
		t.Fatal(err)
	}
	if !pictureLink.MatchString(link) || link[len(link)-4:] != ".png" {
		t.Fatalf("link %q", link)
	}
	tip, _ := r.Refs(ref)
	again, err := AddPicture(r, pngBytes, t0)
	if err != nil || again != link {
		t.Fatalf("again %q, %v", again, err)
	}
	if tip[ref].IsZero() {
		t.Fatal("no tip to compare")
	}
	if now, _ := r.Refs(ref); now[ref] != tip[ref] {
		t.Error("the same picture twice made a second commit")
	}
	got, err := ReadPicture(ctx, r, link)
	if err != nil || !bytes.Equal(got, pngBytes) {
		t.Fatalf("read %q, %v", got, err)
	}
	list, err := ListNotes(ctx, r)
	if err != nil || len(list.Diagnostics) != 0 {
		t.Errorf("the pictures folder is not a note: %+v, %v", list.Diagnostics, err)
	}
}

func TestPicturesThatAreRefused(t *testing.T) {
	_, r := newLibrary(t)
	for name, data := range map[string][]byte{
		"text": []byte("hello"),
		"svg":  []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script/></svg>`),
		"big":  append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 20<<20)...),
	} {
		if _, err := AddPicture(r, data, t0); repo.CodeOf(err) != repo.CodeInvalid {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, link := range []string{
		"../README.md", "pictures/../../README.md", "pictures/abc.png", "notes/pictures/0123456789abcdef0123456789abcdef.png",
		"pictures/0123456789abcdef0123456789abcdef.png",
	} {
		if _, err := ReadPicture(context.Background(), r, link); repo.CodeOf(err) != repo.CodeNotFound {
			t.Errorf("%s: %v", link, err)
		}
	}
}
