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

const fediToken = "fedi-token"

// fediServer is a Mastodon-style server that accepts fediToken for the account "sid" and counts the posts it makes.
func fediServer(t *testing.T) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	var posts atomic.Int64
	mux := http.NewServeMux()
	authed := func(w http.ResponseWriter, r *http.Request) bool {
		if r.Header.Get("Authorization") != "Bearer "+fediToken {
			w.WriteHeader(http.StatusUnauthorized)
			return false
		}
		return true
	}
	mux.HandleFunc("/api/v2/instance", func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, `{"configuration":{"statuses":{"max_characters":500,"characters_reserved_per_url":23}}}`)
	})
	mux.HandleFunc("/api/v1/accounts/verify_credentials", func(w http.ResponseWriter, r *http.Request) {
		if authed(w, r) {
			_, _ = fmt.Fprint(w, `{"id":"1","acct":"sid","display_name":"Sid","avatar":""}`)
		}
	})
	mux.HandleFunc("/api/v1/statuses", func(w http.ResponseWriter, r *http.Request) {
		if !authed(w, r) {
			return
		}
		n := posts.Add(1)
		_, _ = fmt.Fprintf(w, `{"id":"%d","url":"https://mastodon.test/@sid/%d"}`, 40+n, 40+n)
	})
	ts := httptest.NewTLSServer(mux)
	t.Cleanup(ts.Close)
	prev := newFediverseHTTP
	newFediverseHTTP = func() *http.Client { return ts.Client() }
	t.Cleanup(func() { newFediverseHTTP = prev })
	return ts, &posts
}

// fediSite is the test blog with fediverse settings for the account "sid" on the server.
func fediSite(t *testing.T, instance string) string {
	t.Helper()
	files := readFiles()
	files[".omasiv/fediverse.yml"] = &fstest.MapFile{Data: []byte(
		"acct: sid\ninstance: " + instance + "\nurl: https://example.com/\ncollections:\n  posts:\n    post: explicit\n    url: /blog/{slug}/\n    template: \"{title} {url}\"\n    visibility: public\n")}
	srv := testgit.New(t)
	return cloneFor(t, readSite(t, srv, files))
}

func TestFediverseSettingsTurnOnAndOff(t *testing.T) {
	ts, _ := fediServer(t)
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, readFiles()))

	var st wire.FediverseStatus
	mustValue(t, FediverseStatus(dir, "main", "omasiv", "", ""), &st)
	if st.On {
		t.Fatalf("on before any settings: %+v", st)
	}

	cols := `[{"name":"posts","post":"explicit","url":"/blog/{slug}/","template":"{title} {url}","visibility":"public"}]`
	var saved wire.FediverseSettings
	mustValue(t, FediverseSaveSettings(dir, "main", "omasiv", "", "", ts.URL, fediToken, "sid", "https://example.com/", "", cols, writeName, writeEmail), &saved)
	if saved.Acct != "sid" || saved.Key != "fediverse" {
		t.Fatalf("saved = %+v", saved)
	}
	mustValue(t, FediverseStatus(dir, "main", "omasiv", "", ""), &st)
	if !st.On || st.Settings.Acct != "sid" {
		t.Fatalf("after save = %+v", st)
	}

	if r := FediverseDisable(dir, "main", "omasiv", "", "", writeName, writeEmail); r.Code != "" {
		t.Fatalf("disable: %s %s", r.Code, r.Message)
	}
	mustValue(t, FediverseStatus(dir, "main", "omasiv", "", ""), &st)
	if st.On {
		t.Fatal("still on after disable")
	}
	if r := FediverseDisable(dir, "main", "omasiv", "", "", writeName, writeEmail); r.Code != "featureOff" {
		t.Fatalf("disabling again = %q, want featureOff", r.Code)
	}
}

func TestFediverseSaveNeedsASignedInAccountThatIsTheNamedOne(t *testing.T) {
	ts, _ := fediServer(t)
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, readFiles()))

	if r := FediverseSaveSettings(dir, "main", "omasiv", "", "", ts.URL, "", "sid", "https://example.com/", "", "", writeName, writeEmail); r.Code != wire.CodeSignedOut {
		t.Fatalf("no token = %q, want signedOut", r.Code)
	}
	if r := FediverseSaveSettings(dir, "main", "omasiv", "", "", ts.URL, fediToken, "someone-else", "https://example.com/", "", "", writeName, writeEmail); r.Code != wire.CodeWrongAccount {
		t.Fatalf("other account = %q, want wrongAccount", r.Code)
	}
	if r := FediverseSaveSettings(dir, "main", "omasiv", "", "", ts.URL, "stale", "sid", "https://example.com/", "", "", writeName, writeEmail); r.Code != wire.CodeSignedOut {
		t.Fatalf("refused token = %q, want signedOut", r.Code)
	}
}

func TestFediversePreviewSuggestsTheTextAndTheLink(t *testing.T) {
	ts, _ := fediServer(t)
	dir := fediSite(t, ts.URL)
	var p wire.FediversePreview
	mustValue(t, FediversePreview(dir, "main", "omasiv", "", "", "", "", "posts", helloPath), &p)
	if !strings.HasPrefix(p.Text, "Hello ") || !strings.Contains(p.Link, "/blog/hello/") || p.Visibility != "public" {
		t.Fatalf("preview = %+v", p)
	}
}

func TestFediversePostLinksTheEntryToItsPost(t *testing.T) {
	ts, posts := fediServer(t)
	dir := fediSite(t, ts.URL)
	r := FediversePost(dir, "main", "omasiv", "", "", ts.URL, fediToken, "posts", helloPath, "Hello", "", false, writeName, writeEmail)
	if r.Code != "" {
		t.Fatalf("post: %s %s", r.Code, r.Message)
	}
	var p wire.FediversePosted
	mustValue(t, r, &p)
	if p.URL != "https://mastodon.test/@sid/41" || p.ID != "41" || p.Instance != ts.URL || posts.Load() != 1 {
		t.Fatalf("posted = %+v after %d posts", p, posts.Load())
	}
	if e := entryOf(t, dir, helloPath); !strings.Contains(e.FieldsJSON, p.URL) {
		t.Fatalf("entry does not link the post: %s", e.FieldsJSON)
	}
	if again := FediversePost(dir, "main", "omasiv", "", "", ts.URL, fediToken, "posts", helloPath, "Again", "", false, writeName, writeEmail); again.Code != "alreadyPosted" {
		t.Fatalf("posting again = %q, want alreadyPosted", again.Code)
	}
	if posts.Load() != 1 {
		t.Fatalf("posting again made a post: %d", posts.Load())
	}
}

func TestFediversePostNeedsASignedInAccount(t *testing.T) {
	ts, posts := fediServer(t)
	dir := fediSite(t, ts.URL)
	r := FediversePost(dir, "main", "omasiv", "", "", ts.URL, "", "posts", helloPath, "Hi", "", false, writeName, writeEmail)
	if r.Code != wire.CodeSignedOut {
		t.Fatalf("code = %q (%s), want signedOut", r.Code, r.Message)
	}
	if bad := FediversePost(dir, "main", "omasiv", "", "", ts.URL, "stale", "posts", helloPath, "Hi", "", false, writeName, writeEmail); bad.Code != wire.CodeSignedOut {
		t.Fatalf("refused token = %q, want signedOut", bad.Code)
	}
	if posts.Load() != 0 {
		t.Fatal("a signed-out post still made a post")
	}
}

func TestFediversePostOfADraftIsRefused(t *testing.T) {
	ts, _ := fediServer(t)
	dir := fediSite(t, ts.URL)
	editHello(t, dir, "Drafted\n")
	r := FediversePost(dir, "main", "omasiv", "", "", ts.URL, fediToken, "posts", helloPath, "Hi", "", false, writeName, writeEmail)
	if r.Code != wire.CodeDraftPending {
		t.Fatalf("code = %q (%s), want draftPending", r.Code, r.Message)
	}
}
