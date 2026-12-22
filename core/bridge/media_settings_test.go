package bridge

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

func TestMediaSettingsSaveChangesOnlyTheMediaKey(t *testing.T) {
	srv := testgit.New(t)
	files := astroFiles()
	cfg := string(files["omasiv.yml"].Data)
	files["omasiv.yml"] = &fstest.MapFile{Data: []byte("# kept\n" + cfg)}
	url := readSite(t, srv, files)
	dir := cloneFor(t, url)
	var got wire.MediaSchema
	mustValue(t, MediaSettings(dir, "main", "omasiv", "", ""), &got)
	if got.Source != "omasiv.yml" || got.DefaultMaxWidth == 0 {
		t.Fatalf("media = %+v", got)
	}
	// Unchanged: nothing is written.
	if r := SaveMediaSettings(dir, "main", "omasiv", "", "", got.Media, got.Media, writeName, writeEmail); r.Code != "" || r.Draft != "" {
		t.Fatalf("unchanged: code %q draft %q (%s)", r.Code, r.Draft, r.Message)
	}
	media := `[{"name":"images","input":"public/images","output":"/images","storage":"repo","maxWidth":1600}]`
	r := SaveMediaSettings(dir, "main", "omasiv", "", "", got.Media, media, writeName, writeEmail)
	if r.Code != "" || r.Draft != MediaDraft {
		t.Fatalf("save: code %q draft %q (%s)", r.Code, r.Draft, r.Message)
	}
	if p := Publish(dir, "main", "omasiv", "", "", "", "", MediaDraft, "Media", "", "", writeName, writeEmail); p.Code != "" {
		t.Fatalf("publish: %s (%s)", p.Code, p.Message)
	}
	mustValue(t, MediaSettings(dir, "main", "omasiv", "", ""), &got)
	if !strings.Contains(got.Media, `"maxWidth":1600`) {
		t.Fatalf("after: %s", got.Media)
	}
	// The page opened before the save is stale now.
	if r := SaveMediaSettings(dir, "main", "omasiv", "", "", "[]", media, writeName, writeEmail); r.Code != "stale" {
		t.Fatalf("stale: code %q", r.Code)
	}
	// A target without a bucket is refused.
	bad := `[{"name":"cdn","storage":"s3","s3":{"publicUrl":"https://cdn.example"}}]`
	if r := SaveMediaSettings(dir, "main", "omasiv", "", "", got.Media, bad, writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("no bucket: code %q", r.Code)
	}
}
