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

func TestMediaMeasureEditIsTheSizeOfThePreview(t *testing.T) {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 8, 4))); err != nil {
		t.Fatal(err)
	}
	const edit = `{"width":4,"format":"jpeg","quality":50}`
	var got, pv wire.MediaPreview
	mustValue(t, MediaMeasureEdit(b.Bytes(), edit), &got)
	mustValue(t, MediaEditPreview(editSite(t), "main", "omasiv", "", "", "static/images/logo.png", edit), &pv)
	if got.Width != 4 || got.Height != 2 || got.Size == 0 || got.Size != pv.Size || got.DataBase64 != "" {
		t.Fatalf("measured = %+v, the preview has %d bytes", got, pv.Size)
	}
	if r := MediaMeasureEdit([]byte("no picture"), edit); r.Code == "" {
		t.Fatal("measured what is no picture")
	}
	var applied wire.MediaPreview
	mustValue(t, MediaApplyEdit(b.Bytes(), edit), &applied)
	if applied.DataBase64 == "" || applied.DataBase64 != pv.DataBase64 || applied.Ext != ".jpg" {
		t.Fatalf("applied = %+v, which is not the preview", applied)
	}
}

func TestMediaSaveEditAndMetadataOverTheBridge(t *testing.T) {
	dir := editSite(t)
	var got wire.MediaConvertResult
	mustValue(t, MediaSaveEdit(dir, "main", "omasiv", "", "", "", "static/images/logo.png", "", "", `{"width":4,"format":"png"}`, "copy", writeName, writeEmail), &got)
	ref := got.Ref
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

func TestMediaSaveEditRefusesWhatItCannotDo(t *testing.T) {
	dir := editSite(t)
	for _, c := range []struct{ key, edit, how string }{
		{"", `{"format":"png"}`, "elsewhere"},
		{"", `{"format":"webp"}`, "replace"},
		{"a.png", `{"format":"png"}`, "replace"},
		{"a.png", `{"format":"png"}`, "update"},
	} {
		if r := MediaSaveEdit(dir, "main", "omasiv", "", "", "", "static/images/logo.png", "", c.key, c.edit, c.how, writeName, writeEmail); r.Code != "invalid" {
			t.Errorf("%+v: code %q (%s), want invalid", c, r.Code, r.Message)
		}
	}
}
