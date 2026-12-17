package bridge

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

// editSite is a site with one PNG in the media folder.
func editSite(t *testing.T) string {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 8, 4))); err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{
		"omasiv.yml":             {Data: []byte(mediaConfig)},
		"static/images/logo.png": {Data: b.Bytes()},
		"content/posts/hello.md": {Data: []byte("---\ntitle: Hello\n---\nText.\n")},
	}
	return cloneFor(t, readSite(t, testgit.New(t), files))
}

func TestMediaEditPreviewReturnsTheResultAndSavesNothing(t *testing.T) {
	dir := editSite(t)
	var pv wire.MediaPreview
	mustValue(t, MediaEditPreview(dir, "main", "omasiv", "", "", "static/images/logo.png", `{"width":4,"format":"png"}`), &pv)
	data, err := base64.StdEncoding.DecodeString(pv.DataBase64)
	if err != nil || pv.Width != 4 || pv.Ext != ".png" || len(data) == 0 {
		t.Fatalf("preview = %+v, decode err %v", pv, err)
	}
	var page wire.MediaLibraryPage
	mustValue(t, MediaLibrary(dir, "main", "omasiv", "", "", "", "", "", "", 0), &page)
	for _, a := range page.Assets {
		if a.Path == "static/images/logo-edited.png" {
			t.Fatal("a preview saved a file")
		}
	}
}

func TestMediaSaveEditAndMetadataOverTheBridge(t *testing.T) {
	dir := editSite(t)
	var ref wire.MediaRef
	mustValue(t, MediaSaveEdit(dir, "main", "omasiv", "", "", "", "static/images/logo.png", "", "", `{"width":4,"format":"png"}`, writeName, writeEmail), &ref)
	if ref.Path != "static/images/logo-edited.png" {
		t.Fatalf("ref = %+v", ref)
	}
	var saved wire.MediaMetadataSaved
	mustValue(t, MediaSaveMetadata(dir, "main", "omasiv", "", "", "repo:static/images/logo.png", "",
		`{"altSet":true,"alt":"The logo","focalSet":true,"focalX":0.5,"focalY":0.5}`, writeName, writeEmail), &saved)
	if !saved.Changed || saved.Draft == "" {
		t.Fatalf("saved = %+v", saved)
	}
	var page wire.MediaLibraryPage
	mustValue(t, MediaLibrary(dir, "main", "omasiv", "", "", "", "", "", "", 0), &page)
	var logo wire.MediaAsset
	for _, a := range page.Assets {
		if a.Path == "static/images/logo.png" {
			logo = a
		}
	}
	if !logo.AltSet || logo.Alt != "The logo" || logo.MetaOwner != saved.Draft || logo.MetaBase == "" {
		t.Fatalf("logo = %+v", logo)
	}
	// A save from the empty base is stale now the record exists.
	if r := MediaSaveMetadata(dir, "main", "omasiv", "", "", "repo:static/images/logo.png", "",
		`{"altSet":true,"alt":"Again"}`, writeName, writeEmail); r.Code != "stale" {
		t.Fatalf("code = %q (%s), want stale", r.Code, r.Message)
	}
}
