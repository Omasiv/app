package bridge

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/internal/fakepds"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

// bskyFile is the Bluesky settings for the test site: the fake account, explicit posts from posts/.
const bskyFile = "did: " + fakepds.DID + "\nurl: https://example.com/\ncollections:\n  posts:\n    post: explicit\n    url: /blog/{slug}/\n    template: \"{title} {url}\"\n    linkCard: true\n"

// signInFake signs the fake PDS account in and returns its session as the two JSON strings the shell keeps.
func signInFake(t *testing.T) (metadataJSON, credentialsJSON string, f *fakepds.Server) {
	t.Helper()
	f = fakepds.New()
	c := atproto.New(atproto.Options{HTTP: &http.Client{Transport: f.Transport()}, LookupTXT: f.LookupTXT})
	ctx := context.Background()
	id, err := c.ResolveHandle(ctx, fakepds.Handle)
	if err != nil {
		t.Fatal(err)
	}
	p, authURL, err := c.Begin(ctx, id, fakepds.Redirect, atproto.ScopesFor(atproto.CapabilityStandardSitePublication, atproto.CapabilityBlobs))
	if err != nil {
		t.Fatal(err)
	}
	code, state, iss, err := f.Approve(authURL)
	if err != nil {
		t.Fatal(err)
	}
	s, err := c.Finish(ctx, p, atproto.Callback{Code: code, State: state, Issuer: iss})
	if err != nil {
		t.Fatal(err)
	}
	m, _ := json.Marshal(s.Metadata())
	cr, err := s.Credentials()
	if err != nil {
		t.Fatal(err)
	}
	cj, _ := json.Marshal(cr)
	return string(m), string(cj), f
}

// useFakePDS sends the bridge's Bluesky calls to the fake PDS for the rest of the test.
func useFakePDS(t *testing.T, f *fakepds.Server) {
	t.Helper()
	prev := newATProto
	newATProto = func() *atproto.Client {
		return atproto.New(atproto.Options{HTTP: &http.Client{Transport: f.Transport()}, LookupTXT: f.LookupTXT})
	}
	t.Cleanup(func() { newATProto = prev })
}

// bskySite is the test blog with Bluesky settings for the fake account.
func bskySite(t *testing.T) (dir string, f *fakepds.Server, meta, creds string) {
	t.Helper()
	meta, creds, f = signInFake(t)
	useFakePDS(t, f)
	files := readFiles()
	files[".omasiv/bluesky.yml"] = &fstest.MapFile{Data: []byte(bskyFile)}
	srv := testgit.New(t)
	return cloneFor(t, readSite(t, srv, files)), f, meta, creds
}

func TestBlueskySettingsTurnOnAndOff(t *testing.T) {
	meta, creds, f := signInFake(t)
	useFakePDS(t, f)
	srv := testgit.New(t)
	files := readFiles()
	dir := cloneFor(t, readSite(t, srv, files))

	var st wire.BlueskyStatus
	mustValue(t, BlueskyStatus(dir, "main", "omasiv", "", ""), &st)
	if st.On || len(st.Suggestion.Collections) != 1 || st.Suggestion.Collections[0].Post != "off" {
		t.Fatalf("before = %+v", st)
	}

	cols := `[{"name":"posts","post":"explicit","url":"/blog/{slug}/","template":"{title} {url}","linkCard":true}]`
	var saved wire.BlueskySettings
	mustValue(t, BlueskySaveSettings(dir, "main", "omasiv", "", "", meta, creds, "https://example.com/", "", cols, writeName, writeEmail), &saved)
	if saved.DID != fakepds.DID || saved.Key != "bluesky" {
		t.Fatalf("saved = %+v", saved)
	}

	mustValue(t, BlueskyStatus(dir, "main", "omasiv", "", ""), &st)
	if !st.On || st.Settings.DID != fakepds.DID {
		t.Fatalf("after save = %+v", st)
	}

	if r := BlueskyDisable(dir, "main", "omasiv", "", "", meta, creds, writeName, writeEmail); r.Code != "" {
		t.Fatalf("disable: %s %s", r.Code, r.Message)
	}
	mustValue(t, BlueskyStatus(dir, "main", "omasiv", "", ""), &st)
	if st.On {
		t.Fatal("still on after disable")
	}
	if r := BlueskyDisable(dir, "main", "omasiv", "", "", meta, creds, writeName, writeEmail); r.Code != "featureOff" {
		t.Fatalf("disabling again = %q, want featureOff", r.Code)
	}
}

func TestBlueskySettingsWithAnInvalidTemplateAreInvalid(t *testing.T) {
	meta, creds, f := signInFake(t)
	useFakePDS(t, f)
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, readFiles()))
	cols := `[{"name":"posts","post":"explicit","url":"/blog/{slug}/","template":"{nope}","linkCard":true}]`
	if r := BlueskySaveSettings(dir, "main", "omasiv", "", "", meta, creds, "https://example.com/", "", cols, writeName, writeEmail); r.Code != wire.CodeInvalidSettings {
		t.Fatalf("code = %q (%s), want invalidSettings", r.Code, r.Message)
	}
}

func TestBlueskyPreviewSuggestsTheTextAndTheLink(t *testing.T) {
	dir, _, _, _ := bskySite(t)
	var p wire.BlueskyPreview
	mustValue(t, BlueskyPreview(dir, "main", "omasiv", "", "", "posts", helloPath), &p)
	if !strings.HasPrefix(p.Text, "Hello ") || !strings.Contains(p.Link, "/blog/hello/") {
		t.Fatalf("preview = %+v", p)
	}
}
