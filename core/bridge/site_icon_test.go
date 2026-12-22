package bridge

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Omasiv/app/core/wire"
)

func TestSiteUnpushedNamesTheDraftsNotOnTheHost(t *testing.T) {
	dir := mediaSite(t)
	var names []string
	mustValue(t, SiteUnpushed(dir, "main", "omasiv"), &names)
	if len(names) != 0 {
		t.Fatalf("a fresh clone has unpushed drafts: %v", names)
	}
	var saved wire.Saved
	mustValue(t, SaveEntry(dir, "main", "omasiv", "", "", "posts", "content/posts/hello.md", openedBase(t, dir), "{}", "",
		"Changed.\n", true, writeName, writeEmail), &saved)
	mustValue(t, SiteUnpushed(dir, "main", "omasiv"), &names)
	if len(names) != 1 || names[0] != saved.Draft {
		t.Fatalf("unpushed = %v, want the saved draft %q", names, saved.Draft)
	}
}

func TestSiteIconsSendsTheIconsBytes(t *testing.T) {
	icon := []byte("\x89PNG\r\n\x1a\nicon")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/favicon.ico" {
			w.Header().Set("Content-Type", "image/x-icon")
			_, _ = w.Write(icon)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	var got []wire.SiteIcon
	mustValue(t, SiteIcons(srv.URL), &got)
	if len(got) != 1 || got[0].Type != "image/x-icon" || got[0].Size != len(icon) ||
		got[0].Data != base64.StdEncoding.EncodeToString(icon) {
		t.Fatalf("icons = %+v", got)
	}
	if r := SiteIcons("not an address"); r.Code == "" {
		t.Fatal("a bad live address should fail")
	}
}
