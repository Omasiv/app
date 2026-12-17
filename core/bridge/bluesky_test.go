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

// postedOf decodes a post's Value, which is set even when the post failed.
func postedOf(t *testing.T, r *Reply) wire.BlueskyPosted {
	t.Helper()
	var p wire.BlueskyPosted
	if err := json.Unmarshal([]byte(r.Value), &p); err != nil {
		t.Fatalf("decode %q: %v", r.Value, err)
	}
	return p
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

func TestBlueskyPostLinksTheEntryToItsPost(t *testing.T) {
	dir, _, meta, creds := bskySite(t)
	r := BlueskyPost(dir, "main", "omasiv", "", "", meta, creds, "posts", helloPath, "Hello from the blog", true, false, writeName, writeEmail)
	if r.Code != "" {
		t.Fatalf("post: %s %s", r.Code, r.Message)
	}
	p := postedOf(t, r)
	if !strings.HasPrefix(p.URI, "at://") || p.CID == "" || p.Metadata == "" || p.Credentials == "" {
		t.Fatalf("posted = %+v", p)
	}
	if e := entryOf(t, dir, helloPath); !strings.Contains(e.FieldsJSON, p.URI) {
		t.Fatalf("entry does not link the post: %s", e.FieldsJSON)
	}
	if again := BlueskyPost(dir, "main", "omasiv", "", "", meta, creds, "posts", helloPath, "Again", true, false, writeName, writeEmail); again.Code != "alreadyPosted" {
		t.Fatalf("posting again = %q, want alreadyPosted", again.Code)
	}
}

func TestBlueskyPostNeedsASignedInAccount(t *testing.T) {
	dir, _, _, _ := bskySite(t)
	r := BlueskyPost(dir, "main", "omasiv", "", "", "", "", "posts", helloPath, "Hi", true, false, writeName, writeEmail)
	if r.Code != wire.CodeSignedOut {
		t.Fatalf("code = %q (%s), want signedOut", r.Code, r.Message)
	}
}

func TestBlueskyPostOfADraftIsRefused(t *testing.T) {
	dir, _, meta, creds := bskySite(t)
	editHello(t, dir, "Drafted\n")
	r := BlueskyPost(dir, "main", "omasiv", "", "", meta, creds, "posts", helloPath, "Hi", true, false, writeName, writeEmail)
	if r.Code != wire.CodeDraftPending {
		t.Fatalf("code = %q (%s), want draftPending", r.Code, r.Message)
	}
}

func TestBlueskyPostForAnotherAccountIsWrong(t *testing.T) {
	meta, creds, f := signInFake(t)
	useFakePDS(t, f)
	srv := testgit.New(t)
	files := readFiles()
	files[".omasiv/bluesky.yml"] = &fstest.MapFile{Data: []byte(strings.Replace(bskyFile, fakepds.DID, "did:plc:zzzzzzzzzzzzzzzzzzzzzzzz", 1))}
	dir := cloneFor(t, readSite(t, srv, files))
	r := BlueskyPost(dir, "main", "omasiv", "", "", meta, creds, "posts", helloPath, "Hi", true, false, writeName, writeEmail)
	if r.Code != wire.CodeWrongAccount {
		t.Fatalf("code = %q (%s), want wrongAccount", r.Code, r.Message)
	}
}

// An expired access token is refreshed during the post. The account the shell gets back must carry the new tokens,
// or the next call fails.
func TestBlueskyPostReturnsTheRefreshedTokens(t *testing.T) {
	dir, f, meta, creds := bskySite(t)
	f.ExpireToken()
	r := BlueskyPost(dir, "main", "omasiv", "", "", meta, creds, "posts", helloPath, "Hello", true, false, writeName, writeEmail)
	if r.Code != "" {
		t.Fatalf("post after expiry: %s %s", r.Code, r.Message)
	}
	p := postedOf(t, r)
	if p.Credentials == creds {
		t.Fatal("the account came back with the old tokens")
	}
	// The returned account restores and can post again.
	if sess, err := restoreAccount(p.Metadata, p.Credentials); err != nil || sess == nil {
		t.Fatalf("returned account does not restore: %v", err)
	}
}
