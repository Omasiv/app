package bridge

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/buildmarker"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

// publishedToken is the build marker's token on the publish branch, "" when it is off.
func publishedToken(t *testing.T, dir string) string {
	t.Helper()
	st, err := loadState(dir, "main", "omasiv", "", "")
	if err != nil {
		t.Fatal(err)
	}
	gen, p, err := markerFor(st)
	if err != nil || p == "" {
		t.Fatalf("marker path: %q, %v", p, err)
	}
	token, owned, err := buildmarker.Owned(st.snap.Main, gen, p)
	if err != nil || !owned {
		return ""
	}
	return token
}

func markerStatus(t *testing.T, dir, address string) wire.BuildMarkerStatus {
	t.Helper()
	var st wire.BuildMarkerStatus
	mustValue(t, BuildMarkerStatus(dir, "main", "omasiv", "", "", address), &st)
	return st
}

func TestBuildMarkerTokenChangesOnEachPublish(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, astroFiles())
	dir := cloneFor(t, url)

	if st := markerStatus(t, dir, ""); st.Enabled || st.Supported != true {
		t.Fatalf("before: %+v", st)
	}

	on := BuildMarkerSet(dir, "main", "omasiv", "", "", true, writeName, writeEmail)
	if on.Code != "" || on.Draft != BuildMarkerDraft {
		t.Fatalf("enable: code %q draft %q (%s)", on.Code, on.Draft, on.Message)
	}
	if p := Publish(dir, "main", "omasiv", "", "", "", "", BuildMarkerDraft, "Turn the build marker on", "", "", writeName, writeEmail); p.Code != "" {
		t.Fatalf("publish marker draft: %s (%s)", p.Code, p.Message)
	}
	first := publishedToken(t, cloneFor(t, url))
	if len(first) != 32 {
		t.Fatalf("token after enable = %q", first)
	}

	// A publish of another draft carries a new token, with no change by the draft to the marker.
	if r := SiteFeedSave(dir, "main", "omasiv", "", "", feedSettings, writeName, writeEmail); r.Code != "" {
		t.Fatalf("feed save: %s (%s)", r.Code, r.Message)
	}
	if p := Publish(dir, "main", "omasiv", "", "", "", "", SiteFeedDraft, "Add the site feed", "", "", writeName, writeEmail); p.Code != "" {
		t.Fatalf("publish feed: %s (%s)", p.Code, p.Message)
	}
	second := publishedToken(t, cloneFor(t, url))
	if second == "" || second == first {
		t.Fatalf("token did not change on publish: %q then %q", first, second)
	}
}

func TestBuildMarkerLiveCheckMatchesThePublishedToken(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, astroFiles())
	dir := cloneFor(t, url)
	if r := BuildMarkerSet(dir, "main", "omasiv", "", "", true, writeName, writeEmail); r.Code != "" {
		t.Fatalf("enable: %s", r.Code)
	}
	if p := Publish(dir, "main", "omasiv", "", "", "", "", BuildMarkerDraft, "Turn the build marker on", "", "", writeName, writeEmail); p.Code != "" {
		t.Fatalf("publish: %s", p.Code)
	}
	token := publishedToken(t, cloneFor(t, url))

	live := token
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != buildmarker.Served {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"build":"` + live + `"}`))
	}))
	t.Cleanup(site.Close)

	if st := markerStatus(t, dir, site.URL); st.State != buildmarker.Success || !st.Enabled {
		t.Fatalf("live matches: %+v", st)
	}
	live = strings.Repeat("f", 32)
	if st := markerStatus(t, dir, site.URL); st.State != buildmarker.Pending {
		t.Fatalf("live differs: %+v", st)
	}
	if st := markerStatus(t, dir, ""); st.State != buildmarker.Neutral || st.Message == "" {
		t.Fatalf("no address: %+v", st)
	}
}

func TestBuildMarkerOffRemovesTheFileAndIsNotRewritten(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, astroFiles())
	dir := cloneFor(t, url)
	BuildMarkerSet(dir, "main", "omasiv", "", "", true, writeName, writeEmail)
	Publish(dir, "main", "omasiv", "", "", "", "", BuildMarkerDraft, "on", "", "", writeName, writeEmail)

	off := BuildMarkerSet(dir, "main", "omasiv", "", "", false, writeName, writeEmail)
	if off.Code != "" || off.Draft != BuildMarkerDraft {
		t.Fatalf("disable: code %q draft %q (%s)", off.Code, off.Draft, off.Message)
	}
	if p := Publish(dir, "main", "omasiv", "", "", "", "", BuildMarkerDraft, "off", "", "", writeName, writeEmail); p.Code != "" {
		t.Fatalf("publish off: %s (%s)", p.Code, p.Message)
	}
	if tok := publishedToken(t, cloneFor(t, url)); tok != "" {
		t.Fatalf("marker still on the publish branch: %q", tok)
	}
	if st := markerStatus(t, cloneFor(t, url), ""); st.Enabled {
		t.Fatalf("status after off: %+v", st)
	}
}

func TestBuildMarkerRefusesASiteFileInTheWay(t *testing.T) {
	files := astroFiles()
	files["public/omasiv-build.json"] = &fstest.MapFile{Data: []byte(`{"build":"mine"}` + "\n")}
	srv := testgit.New(t)
	url := readSite(t, srv, files)
	dir := cloneFor(t, url)

	r := BuildMarkerSet(dir, "main", "omasiv", "", "", true, writeName, writeEmail)
	if r.Code == "" {
		t.Fatal("enable over the site's own file succeeded")
	}
	if off := BuildMarkerSet(dir, "main", "omasiv", "", "", false, writeName, writeEmail); off.Code == "" {
		t.Fatal("disable removed the site's own file")
	}
}
