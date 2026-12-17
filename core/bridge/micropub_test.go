package bridge

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

const mpToken = "good-token"

// mpEndpoint is a Micropub endpoint that accepts mpToken and answers each post with an address. It counts the posts.
func mpEndpoint(t *testing.T) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	var posts atomic.Int64
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+mpToken {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		posts.Add(1)
		w.Header().Set("Location", fmt.Sprintf("https://example.com/notes/%d", posts.Load()))
		w.WriteHeader(http.StatusCreated)
	}))
	t.Cleanup(ts.Close)
	prev := newMicropubHTTP
	newMicropubHTTP = func() *http.Client { return ts.Client() }
	t.Cleanup(func() { newMicropubHTTP = prev })
	return ts, &posts
}

// mpSite is the test blog with Micropub settings for the endpoint.
func mpSite(t *testing.T, endpoint string) string {
	t.Helper()
	files := readFiles()
	files[".omasiv/micropub.yml"] = &fstest.MapFile{Data: []byte(
		"endpoint: " + endpoint + "\nurl: https://example.com/\ncollections:\n  posts:\n    post: explicit\n    url: /blog/{slug}/\n    template: \"{title} {url}\"\n")}
	srv := testgit.New(t)
	return cloneFor(t, readSite(t, srv, files))
}

func TestMicropubSettingsTurnOnAndOff(t *testing.T) {
	ts, _ := mpEndpoint(t)
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, readFiles()))

	var st wire.MicropubStatus
	mustValue(t, MicropubStatus(dir, "main", "omasiv", "", ""), &st)
	if st.On {
		t.Fatalf("on before any settings: %+v", st)
	}

	cols := `[{"name":"posts","post":"explicit","url":"/blog/{slug}/","template":"{title} {url}"}]`
	var saved wire.MicropubSettings
	mustValue(t, MicropubSaveSettings(dir, "main", "omasiv", "", "", ts.URL, "https://example.com/", "", cols, writeName, writeEmail), &saved)
	if saved.Endpoint != ts.URL || saved.Key != "micropub" {
		t.Fatalf("saved = %+v", saved)
	}
	mustValue(t, MicropubStatus(dir, "main", "omasiv", "", ""), &st)
	if !st.On || st.Settings.Endpoint != ts.URL {
		t.Fatalf("after save = %+v", st)
	}

	if r := MicropubDisable(dir, "main", "omasiv", "", "", writeName, writeEmail); r.Code != "" {
		t.Fatalf("disable: %s %s", r.Code, r.Message)
	}
	mustValue(t, MicropubStatus(dir, "main", "omasiv", "", ""), &st)
	if st.On {
		t.Fatal("still on after disable")
	}
	if r := MicropubDisable(dir, "main", "omasiv", "", "", writeName, writeEmail); r.Code != "featureOff" {
		t.Fatalf("disabling again = %q, want featureOff", r.Code)
	}
}

func TestMicropubSettingsThatAreNotValidAreInvalid(t *testing.T) {
	ts, _ := mpEndpoint(t)
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, readFiles()))
	cols := `[{"name":"posts","post":"explicit","url":"/blog/{slug}/","template":"{nope}"}]`
	if r := MicropubSaveSettings(dir, "main", "omasiv", "", "", ts.URL, "https://example.com/", "", cols, writeName, writeEmail); r.Code != wire.CodeInvalidSettings {
		t.Fatalf("bad template = %q (%s), want invalidSettings", r.Code, r.Message)
	}
	if r := MicropubSaveSettings(dir, "main", "omasiv", "", "", "http://insecure.example/mp", "https://example.com/", "", "", writeName, writeEmail); r.Code != wire.CodeInvalidSettings {
		t.Fatalf("plain http endpoint = %q, want invalidSettings", r.Code)
	}
}

func TestMicropubPreviewSuggestsTheTextAndTheLink(t *testing.T) {
	ts, _ := mpEndpoint(t)
	dir := mpSite(t, ts.URL)
	var p wire.MicropubPreview
	mustValue(t, MicropubPreview(dir, "main", "omasiv", "", "", "posts", helloPath), &p)
	if !strings.HasPrefix(p.Text, "Hello ") || !strings.Contains(p.Link, "/blog/hello/") {
		t.Fatalf("preview = %+v", p)
	}
}

func TestMicropubPostCreatesThePostAndLinksTheEntry(t *testing.T) {
	ts, posts := mpEndpoint(t)
	dir := mpSite(t, ts.URL)
	r := MicropubPost(dir, "main", "omasiv", "", "", ts.URL, mpToken, "posts", helloPath, "Hello", false, "", writeName, writeEmail)
	if r.Code != "" {
		t.Fatalf("post: %s %s", r.Code, r.Message)
	}
	var p wire.MicropubPosted
	mustValue(t, r, &p)
	if !strings.HasPrefix(p.URL, "https://example.com/notes/") || posts.Load() != 1 {
		t.Fatalf("posted = %+v after %d posts", p, posts.Load())
	}
	if e := entryOf(t, dir, helloPath); !strings.Contains(e.FieldsJSON, p.URL) {
		t.Fatalf("entry does not link the post: %s", e.FieldsJSON)
	}
	if again := MicropubPost(dir, "main", "omasiv", "", "", ts.URL, mpToken, "posts", helloPath, "Again", false, "", writeName, writeEmail); again.Code != "alreadyPosted" {
		t.Fatalf("posting again = %q, want alreadyPosted", again.Code)
	}
}

func TestMicropubPostWithARememberedAddressOnlyLinks(t *testing.T) {
	ts, posts := mpEndpoint(t)
	dir := mpSite(t, ts.URL)
	remembered := "https://example.com/notes/earlier"
	r := MicropubPost(dir, "main", "omasiv", "", "", ts.URL, mpToken, "posts", helloPath, "Hello", false, remembered, writeName, writeEmail)
	if r.Code != "" {
		t.Fatalf("link retry: %s %s", r.Code, r.Message)
	}
	if posts.Load() != 0 {
		t.Fatalf("a retry made %d new posts, want none", posts.Load())
	}
	if e := entryOf(t, dir, helloPath); !strings.Contains(e.FieldsJSON, remembered) {
		t.Fatalf("entry does not link the remembered post: %s", e.FieldsJSON)
	}
}

func TestMicropubPostNeedsAWorkingToken(t *testing.T) {
	ts, posts := mpEndpoint(t)
	dir := mpSite(t, ts.URL)
	r := MicropubPost(dir, "main", "omasiv", "", "", ts.URL, "stale-token", "posts", helloPath, "Hi", false, "", writeName, writeEmail)
	if r.Code != wire.CodeSignedOut {
		t.Fatalf("code = %q (%s), want signedOut", r.Code, r.Message)
	}
	if posts.Load() != 0 {
		t.Fatal("a refused token still made a post")
	}
}

func TestMicropubPostToAnotherEndpointIsWrong(t *testing.T) {
	ts, _ := mpEndpoint(t)
	dir := mpSite(t, "https://other.example/micropub")
	r := MicropubPost(dir, "main", "omasiv", "", "", ts.URL, mpToken, "posts", helloPath, "Hi", false, "", writeName, writeEmail)
	if r.Code != wire.CodeWrongEndpoint {
		t.Fatalf("code = %q (%s), want wrongEndpoint", r.Code, r.Message)
	}
}

func TestMicropubPostOfADraftIsRefused(t *testing.T) {
	ts, _ := mpEndpoint(t)
	dir := mpSite(t, ts.URL)
	editHello(t, dir, "Drafted\n")
	r := MicropubPost(dir, "main", "omasiv", "", "", ts.URL, mpToken, "posts", helloPath, "Hi", false, "", writeName, writeEmail)
	if r.Code != wire.CodeDraftPending {
		t.Fatalf("code = %q (%s), want draftPending", r.Code, r.Message)
	}
}
