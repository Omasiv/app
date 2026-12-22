package bridge

import (
	"slices"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

func TestPublicSettingsGuessChooseAndFollowTheGuessAgain(t *testing.T) {
	srv := testgit.New(t)
	files := astroFiles()
	files["public/favicon.ico"] = &fstest.MapFile{Data: []byte("i")}
	files["static/x.txt"] = &fstest.MapFile{Data: []byte("x")}
	url := readSite(t, srv, files)
	dir := cloneFor(t, url)
	var got wire.PublicSettings
	mustValue(t, PublicSettings(dir, "main", "omasiv", "", ""), &got)
	if got.Folder != "static" || !got.Inferred || got.Guess != "static" || !slices.Contains(got.Folders, "public") {
		t.Fatalf("guessed = %+v", got)
	}
	// The guess, chosen as it is: nothing is written.
	if r := SavePublicSettings(dir, "main", "omasiv", "", "", "", "", writeName, writeEmail); r.Code != "" || r.Draft != "" {
		t.Fatalf("unchanged: code %q draft %q (%s)", r.Code, r.Draft, r.Message)
	}
	r := SavePublicSettings(dir, "main", "omasiv", "", "", "", "public", writeName, writeEmail)
	if r.Code != "" || r.Draft != GeneralDraft {
		t.Fatalf("save: code %q draft %q (%s)", r.Code, r.Draft, r.Message)
	}
	if p := Publish(dir, "main", "omasiv", "", "", "", "", GeneralDraft, "General", "", "", writeName, writeEmail); p.Code != "" {
		t.Fatalf("publish: %s (%s)", p.Code, p.Message)
	}
	mustValue(t, PublicSettings(dir, "main", "omasiv", "", ""), &got)
	if got.Folder != "public" || got.Inferred {
		t.Fatalf("chosen = %+v", got)
	}
	// The page opened before the save is stale now.
	if r := SavePublicSettings(dir, "main", "omasiv", "", "", "", "static", writeName, writeEmail); r.Code != "stale" {
		t.Fatalf("stale: code %q", r.Code)
	}
	if r := SavePublicSettings(dir, "main", "omasiv", "", "", "public", "../out", writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("outside the site: code %q", r.Code)
	}
	// Following the guess again removes the key.
	if r := SavePublicSettings(dir, "main", "omasiv", "", "", "public", "", writeName, writeEmail); r.Code != "" || r.Draft != GeneralDraft {
		t.Fatalf("follow the guess: code %q draft %q (%s)", r.Code, r.Draft, r.Message)
	}
}
