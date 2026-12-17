package bridge

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

// deleteSite is editSite with a post that uses the logo.
func deleteSite(t *testing.T) string {
	t.Helper()
	files := fstest.MapFS{
		"omasiv.yml":              {Data: []byte(mediaConfig)},
		"static/images/logo.png":  {Data: pngBytes(t)},
		"content/posts/hello.md":  {Data: []byte("---\ntitle: Hello\ncover: /images/logo.png\n---\nText.\n")},
		"static/images/loose.png": {Data: pngBytes(t)},
	}
	return cloneFor(t, readSite(t, testgit.New(t), files))
}

func TestMediaExportReturnsTheFile(t *testing.T) {
	dir := deleteSite(t)
	var ex wire.MediaExport
	mustValue(t, MediaExport(dir, "main", "omasiv", "", "", "", "static/images/logo.png", "", ""), &ex)
	data, err := base64.StdEncoding.DecodeString(ex.DataBase64)
	if err != nil || ex.Name != "logo.png" || ex.MIME != "image/png" || !strings.HasPrefix(string(data), "\x89PNG") {
		t.Fatalf("export = %+v, decode err %v", ex, err)
	}
}

func TestMediaDeleteRefusesAUsedFileWithItsUses(t *testing.T) {
	dir := deleteSite(t)
	r := MediaDelete(dir, "main", "omasiv", "", "", "", `["static/images/logo.png"]`, "", "", false, writeName, writeEmail)
	if r.Code != "inUse" {
		t.Fatalf("code = %q (%s), want inUse", r.Code, r.Message)
	}
	var d wire.MediaInUseDetail
	if err := json.Unmarshal([]byte(r.DetailJSON), &d); err != nil {
		t.Fatal(err)
	}
	if len(d.Files) != 1 || d.Files[0].Path != "static/images/logo.png" || len(d.Files[0].Uses) == 0 {
		t.Fatalf("detail = %+v", d)
	}
}

func TestMediaDeleteRemovesAnUnusedFile(t *testing.T) {
	dir := deleteSite(t)
	if r := MediaDelete(dir, "main", "omasiv", "", "", "", `["static/images/loose.png"]`, "", "", false, writeName, writeEmail); r.Code != "" {
		t.Fatalf("delete of an unused file: %s %s", r.Code, r.Message)
	}
	var page wire.MediaLibraryPage
	mustValue(t, MediaLibrary(dir, "main", "omasiv", "", "", "", "", "", "", 0), &page)
	for _, a := range page.Assets {
		if a.Path == "static/images/loose.png" {
			t.Fatal("the deleted file is still in the library")
		}
	}
}

// pngBytes is a small valid PNG.
func pngBytes(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
