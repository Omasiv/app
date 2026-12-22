package bridge

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

const hugoHead = "<html>\n<head>\n  <title>Site</title>\n</head>\n<body></body>\n</html>\n"

func hugoSEOFiles(withConfig bool) fstest.MapFS {
	files := fstest.MapFS{
		"hugo.toml":                    {Data: []byte("baseURL = 'https://example.com/'\n")},
		"content/posts/hello.md":       {Data: []byte("---\ntitle: Hello\nslug: hello\n---\nText.\n")},
		"layouts/_default/baseof.html": {Data: []byte(hugoHead)},
	}
	if withConfig {
		files["omasiv.yml"] = &fstest.MapFile{Data: []byte(validateBridgeConfig)}
	}
	return files
}

func seoStatus(t *testing.T, dir string) wire.SEOStatus {
	t.Helper()
	var st wire.SEOStatus
	mustValue(t, SEOStatus(dir, "main", "omasiv", "", ""), &st)
	return st
}

func TestSEOSetUpWritesTheFieldsAndTheHugoLines(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, hugoSEOFiles(true))
	dir := cloneFor(t, url)

	before := seoStatus(t, dir)
	if before.Generator != "hugo" || before.Sharing.State != "off" || !before.Sharing.Writable || !before.Editable {
		t.Fatalf("before: %+v", before)
	}
	if len(before.Collections) != 1 || len(before.Collections[0].Missing) != 2 {
		t.Fatalf("missing before: %+v", before.Collections)
	}

	r := SEOSetUp(dir, "main", "omasiv", "", "", writeName, writeEmail)
	if r.Code != "" || r.Draft != SEODraft {
		t.Fatalf("set up: code %q draft %q (%s)", r.Code, r.Draft, r.Message)
	}
	if p := Publish(dir, "main", "omasiv", "", "", "", "", SEODraft, "Set up sharing", "", "", writeName, writeEmail); p.Code != "" {
		t.Fatalf("publish: %s (%s)", p.Code, p.Message)
	}

	after := seoStatus(t, cloneFor(t, url))
	if after.Sharing.State != "on" {
		t.Fatalf("sharing after: %+v", after.Sharing)
	}
	if len(after.Collections[0].Missing) != 0 {
		t.Fatalf("still missing after: %+v", after.Collections)
	}

	if again := SEOSetUp(cloneFor(t, url), "main", "omasiv", "", "", writeName, writeEmail); again.Code != "" || again.Draft != "" {
		t.Fatalf("second set up made a draft: %+v", again)
	}
}

func TestSEOSetUpOnAnInferredSiteSkipsTheFields(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, hugoSEOFiles(false))
	dir := cloneFor(t, url)

	st := seoStatus(t, dir)
	if st.Editable {
		t.Fatalf("an inferred site reports itself editable: %+v", st)
	}
	r := SEOSetUp(dir, "main", "omasiv", "", "", writeName, writeEmail)
	if r.Code != "" || r.Draft != SEODraft {
		t.Fatalf("set up: code %q draft %q (%s)", r.Code, r.Draft, r.Message)
	}
	if p := Publish(dir, "main", "omasiv", "", "", "", "", SEODraft, "Set up sharing", "", "", writeName, writeEmail); p.Code != "" {
		t.Fatalf("publish: %s (%s)", p.Code, p.Message)
	}
	if after := seoStatus(t, cloneFor(t, url)); after.Sharing.State != "on" {
		t.Fatalf("sharing after: %+v", after.Sharing)
	}
}

func TestSEOStatusListsAreNeverNull(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, astroFiles()))
	r := SEOStatus(dir, "main", "omasiv", "", "")
	if r.Code != "" {
		t.Fatalf("SEOStatus: %s %s", r.Code, r.Message)
	}
	if strings.Contains(r.Value, "null") {
		t.Fatalf("a list crossed as null: %s", r.Value)
	}
}
