package bridge

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

const devtoKey = "devto-key"

// devtoServer is dev.to's API as the client uses it: the key in api-key, the account at /api/users/me, and articles at
// /api/articles. It counts the articles it makes. newDevtoHTTP sends dev.to's host to it, so the core is unchanged.
func devtoServer(t *testing.T) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	var articles atomic.Int64
	var canonical atomic.Value // the last article's
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("api-key") != devtoKey {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/users/me":
			_, _ = fmt.Fprint(w, `{"username":"sid"}`)
		case r.Method == http.MethodPost && r.URL.Path == "/api/articles":
			b, _ := io.ReadAll(r.Body)
			var in struct {
				Article struct {
					Canonical string `json:"canonical_url"`
				} `json:"article"`
			}
			_ = json.Unmarshal(b, &in)
			n := articles.Add(1)
			canonical.Store(in.Article.Canonical)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = fmt.Fprintf(w, `{"id":%d,"url":"https://dev.to/sid/hello-%d"}`, n, n)
		case r.Method == http.MethodGet && r.URL.Path == "/api/articles/me/all":
			if c, _ := canonical.Load().(string); c != "" {
				_, _ = fmt.Fprintf(w, `[{"id":1,"url":"https://dev.to/sid/hello-1","canonical_url":%q}]`, c)
				return
			}
			_, _ = fmt.Fprint(w, `[]`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(ts.Close)

	target, err := url.Parse(ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	prev := newDevtoHTTP
	newDevtoHTTP = func() *http.Client {
		c := ts.Client()
		c.Transport = &devtoHost{target: target, base: c.Transport}
		return c
	}
	t.Cleanup(func() { newDevtoHTTP = prev })
	return ts, &articles
}

// devtoHost sends a request for dev.to's host to the test server, and leaves its path alone.
type devtoHost struct {
	target *url.URL
	base   http.RoundTripper
}

func (d *devtoHost) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.URL.Scheme = d.target.Scheme
	r.URL.Host = d.target.Host
	r.Host = d.target.Host
	return d.base.RoundTrip(r)
}

// devtoSite is the test blog with dev.to settings on: the posts collection posts as a published article.
func devtoSite(t *testing.T) string {
	t.Helper()
	files := readFiles()
	files[".omasiv/devto.yml"] = &fstest.MapFile{Data: []byte(
		"account: sid\nurl: https://example.com\nkey: devto\ncollections:\n  posts:\n    post: explicit\n    url: /blog/{slug}/\n    publish: true\n    tags: true\n")}
	srv := testgit.New(t)
	return cloneFor(t, readSite(t, srv, files))
}

func TestDevtoSignInKeepsAWorkingKeysAccount(t *testing.T) {
	devtoServer(t)
	var in wire.DevtoSignedIn
	mustValue(t, DevtoSignIn(devtoKey), &in)
	if in.Account != "sid" {
		t.Fatalf("signed in = %+v", in)
	}
}

func TestDevtoSignInRefusesAWrongKeyAndAnEmptyOne(t *testing.T) {
	devtoServer(t)
	if r := DevtoSignIn("not-the-key"); r.Code != "signedOut" {
		t.Fatalf("wrong key: code = %q (%s), want signedOut", r.Code, r.Message)
	}
	if r := DevtoSignIn("  "); r.Code != "invalid" {
		t.Fatalf("empty key: code = %q (%s), want invalid", r.Code, r.Message)
	}
}

func TestDevtoSettingsTurnOnAndReadBack(t *testing.T) {
	devtoServer(t)
	dir := cloneFor(t, readSite(t, testgit.New(t), readFiles()))
	cols := `[{"name":"posts","post":"explicit","url":"/blog/{slug}/","publish":true,"tags":true}]`
	var saved wire.DevtoSettings
	mustValue(t, DevtoSaveSettings(dir, "main", "omasiv", "", "", "sid", "https://example.com", "devto", cols, writeName, writeEmail), &saved)
	if saved.Account != "sid" || saved.Key != "devto" || len(saved.Collections) != 1 || !saved.Collections[0].Publish {
		t.Fatalf("saved = %+v", saved)
	}
	var st wire.DevtoStatus
	mustValue(t, DevtoStatus(dir, "main", "omasiv", "", ""), &st)
	if !st.On || st.Settings.Account != "sid" {
		t.Fatalf("status = %+v", st)
	}
}

func TestDevtoPostCreatesTheArticleAndLinksTheEntry(t *testing.T) {
	_, articles := devtoServer(t)
	dir := devtoSite(t)
	var p wire.DevtoPosted
	mustValue(t, DevtoPost(dir, "main", "omasiv", "", "", devtoKey, "posts", helloPath, "", 0, writeName, writeEmail), &p)
	if p.URL == "" || p.ID == 0 || articles.Load() != 1 {
		t.Fatalf("posted = %+v, articles = %d", p, articles.Load())
	}
}

func TestDevtoPostRememberedOnlyLinks(t *testing.T) {
	_, articles := devtoServer(t)
	dir := devtoSite(t)
	var p wire.DevtoPosted
	mustValue(t, DevtoPost(dir, "main", "omasiv", "", "", devtoKey, "posts", helloPath, "https://dev.to/sid/hello-9", 9, writeName, writeEmail), &p)
	if p.URL != "https://dev.to/sid/hello-9" || p.ID != 9 || articles.Load() != 0 {
		t.Fatalf("posted = %+v, articles = %d; a remembered article must not be made again", p, articles.Load())
	}
}

func TestDevtoPostWithARefusedKeyMakesNothing(t *testing.T) {
	_, articles := devtoServer(t)
	dir := devtoSite(t)
	r := DevtoPost(dir, "main", "omasiv", "", "", "not-the-key", "posts", helloPath, "", 0, writeName, writeEmail)
	if r.Code != "signedOut" || articles.Load() != 0 {
		t.Fatalf("code = %q (%s), articles = %d; a refused key must post nothing", r.Code, r.Message, articles.Load())
	}
}

func TestDevtoPreviewShowsTheArticle(t *testing.T) {
	devtoServer(t)
	dir := devtoSite(t)
	var p wire.DevtoPreview
	mustValue(t, DevtoPreview(dir, "main", "omasiv", "", "", "posts", helloPath), &p)
	if p.Title == "" || p.Markdown == "" || !p.Publish {
		t.Fatalf("preview = %+v", p)
	}
}
