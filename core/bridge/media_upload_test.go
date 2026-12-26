package bridge

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

// jpegBytes is a small JPEG.
func jpegBytes(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// uploadFolder is the shell's upload folder, with one image in it.
func uploadFolder(t *testing.T) (root, file string) {
	t.Helper()
	root = t.TempDir()
	file = filepath.Join(root, "Holiday Photo.jpg")
	if err := os.WriteFile(file, jpegBytes(t), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, file
}

func TestMediaUploadStoresAFileFromTheUploadFolder(t *testing.T) {
	dir := mediaSite(t)
	root, file := uploadFolder(t)
	var ref wire.MediaRef
	mustValue(t, MediaUploadFile(dir, "main", "omasiv", "", "", "", root, file, "", "", false, writeName, writeEmail), &ref)
	if ref.Path != "static/images/holiday-photo.jpg" || ref.URL != "/images/holiday-photo.jpg" {
		t.Fatalf("ref = %+v", ref)
	}
	var page wire.MediaLibraryPage
	mustValue(t, MediaLibrary(dir, "main", "omasiv", "", "", "", "", "", "", 0), &page)
	found := false
	for _, a := range page.Assets {
		found = found || a.Path == ref.Path
	}
	if !found {
		t.Fatalf("the library does not list %s after the upload", ref.Path)
	}
}

func TestMediaUploadRefusesAFileOutsideTheUploadFolder(t *testing.T) {
	dir := mediaSite(t)
	root, _ := uploadFolder(t)
	outside := filepath.Join(t.TempDir(), "secret.jpg")
	if err := os.WriteFile(outside, jpegBytes(t), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := MediaUploadFile(dir, "main", "omasiv", "", "", "", root, outside, "", "", false, writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("a file outside the folder: code = %q (%s), want invalid", r.Code, r.Message)
	}
	link := filepath.Join(root, "link.jpg")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	if r := MediaUploadFile(dir, "main", "omasiv", "", "", "", root, link, "", "", false, writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("a link out of the folder: code = %q (%s), want invalid", r.Code, r.Message)
	}
	if r := MediaUploadFile(dir, "main", "omasiv", "", "", "", "", outside, "", "", false, writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("no upload folder: code = %q (%s), want invalid", r.Code, r.Message)
	}
}

func TestMediaReplaceKeepsTheFormat(t *testing.T) {
	dir := mediaSite(t)
	root, file := uploadFolder(t)
	var ref wire.MediaRef
	mustValue(t, MediaReplaceFile(dir, "main", "omasiv", "", "", root, file, "static/images/cover.jpg", writeName, writeEmail), &ref)
	if ref.Path != "static/images/cover.jpg" {
		t.Fatalf("ref = %+v", ref)
	}
	png := filepath.Join(root, "other.png")
	if err := os.WriteFile(png, []byte("\x89PNG\r\n\x1a\n"+"x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := MediaReplaceFile(dir, "main", "omasiv", "", "", root, png, "static/images/cover.jpg", writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("a PNG over a JPEG: code = %q (%s), want invalid", r.Code, r.Message)
	}
}

func TestMediaConvertDraftsTheEntriesThatUseTheImage(t *testing.T) {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 6, 6))); err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{
		"omasiv.yml":             {Data: []byte(mediaConfig)},
		"static/images/logo.png": {Data: b.Bytes()},
		"content/posts/hello.md": {Data: []byte("---\ntitle: Hello\ncover: /images/logo.png\n---\nText.\n")},
	}
	dir := cloneFor(t, readSite(t, testgit.New(t), files))
	var res wire.MediaConvertResult
	mustValue(t, MediaConvert(dir, "main", "omasiv", "", "", "static/images/logo.png", ".jpg", writeName, writeEmail), &res)
	if res.Ref.Path != "static/images/logo.jpg" || len(res.Entries) != 1 || res.Entries[0].Draft == "" || res.Skipped == nil {
		t.Fatalf("result = %+v", res)
	}
	if r := MediaConvert(dir, "main", "omasiv", "", "", "static/images/logo.jpg", ".jpg", writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("same format: code = %q (%s), want invalid", r.Code, r.Message)
	}
}
