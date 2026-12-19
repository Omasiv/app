package devto

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/longform"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
)

var nowT = time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)

const postPath = "content/posts/hello.md"

const coverYAML = `version: 1
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    url: /blog/{slug}/
    fields:
      - {name: title, type: string}
      - {name: cover, type: image}
      - {name: tags, type: list}
      - {name: body, type: markdown}
`

const postBody = `---
title: Hello
cover: img/hero.jpg
tags:
  - Go Lang
  - notes
---
Hello body with [a link](/about) and ![cat](img/cat.jpg).
`

// fakeDevto answers the key check as account user and records each article it is sent.
type fakeDevto struct {
	mu      sync.Mutex
	user    string
	key     string
	omitURL bool
	// badAnswer makes the created article's answer something that is not JSON.
	badAnswer bool
	articles  []map[string]any
}

func (f *fakeDevto) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Header.Get("api-key") != f.key {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/api/users/me":
		_ = json.NewEncoder(w).Encode(map[string]string{"username": f.user})
	case r.Method == http.MethodPost && r.URL.Path == "/api/articles":
		var body struct {
			Article map[string]any `json:"article"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		f.articles = append(f.articles, body.Article)
		w.WriteHeader(http.StatusCreated)
		if f.badAnswer {
			_, _ = w.Write([]byte("<html>gateway</html>"))
			return
		}
		if f.omitURL {
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 7})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 42, "url": "https://dev.to/alice/hello-42"})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (f *fakeDevto) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.articles)
}

func postSettings(t *testing.T) []byte {
	t.Helper()
	data, err := schema.MarshalDevto(schema.Devto{
		Account: "alice", URL: "https://example.com", Key: schema.DefaultDevtoKey,
		Collections: map[string]schema.DevtoCollection{"posts": {
			Post: schema.DevtoPostExplicit, URL: "/blog/{slug}/", Publish: true, Tags: true, Cover: true,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func setupPost(t *testing.T) string {
	t.Helper()
	srv := testgit.New(t)
	return seed(t, srv, map[string]string{
		"omasiv.yml":     coverYAML,
		postPath:         postBody,
		schema.DevtoFile: string(postSettings(t)),
	})
}

func newTestClient(ts *httptest.Server, key string) *Client {
	c := NewClient(key, ts.Client())
	c.base = ts.URL
	return c
}

func mainFileAt(t *testing.T, s *site.Site, p string) string {
	t.Helper()
	sn := snap(t, s)
	if err := sn.Ensure(p); err != nil {
		t.Fatal(err)
	}
	b, err := fs.ReadFile(sn.Main, p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSuggestPreparesTheArticle(t *testing.T) {
	s := open(t, setupPost(t))
	pv, err := Suggest(snap(t, s), "posts", postPath, nowT)
	if err != nil {
		t.Fatal(err)
	}
	if pv.Title != "Hello" || pv.CanonicalURL != "https://example.com/blog/hello/" || !pv.Publish {
		t.Fatalf("preview = %+v", pv)
	}
	if !strings.Contains(pv.Markdown, "(https://example.com/about)") || !strings.Contains(pv.Markdown, "(https://example.com/blog/hello/img/cat.jpg)") {
		t.Fatalf("links are not absolute:\n%s", pv.Markdown)
	}
	if len(pv.Tags) != 2 || pv.Tags[0] != "golang" {
		t.Fatalf("tags = %v", pv.Tags)
	}
	if pv.Cover != "https://example.com/img/hero.jpg" {
		t.Fatalf("cover = %q", pv.Cover)
	}
}

func TestPostCreatesTheArticleAndLinksTheEntry(t *testing.T) {
	f := &fakeDevto{user: "alice", key: "k"}
	ts := httptest.NewTLSServer(f)
	defer ts.Close()
	url := setupPost(t)
	s := open(t, url)
	got, err := Post(context.Background(), Target{Site: s, Client: newTestClient(ts, "k")}, snap(t, s), "posts", postPath, PostInput{}, author, nowT)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	if got.URL != "https://dev.to/alice/hello-42" || got.ID != 42 {
		t.Fatalf("posted = %+v", got)
	}
	if f.count() != 1 {
		t.Fatalf("articles = %d", f.count())
	}
	a := f.articles[0]
	if a["title"] != "Hello" || a["published"] != true || a["canonical_url"] != "https://example.com/blog/hello/" {
		t.Fatalf("article = %v", a)
	}
	if tags, _ := a["tags"].([]any); len(tags) != 2 || tags[0] != "golang" {
		t.Fatalf("tags sent = %v", a["tags"])
	}
	if a["main_image"] != "https://example.com/img/hero.jpg" {
		t.Fatalf("cover sent = %v", a["main_image"])
	}
	link := mainFileAt(t, open(t, url), postPath)
	if !strings.Contains(link, "https://dev.to/alice/hello-42") || !strings.Contains(link, "id: 42") {
		t.Fatalf("the entry does not link its article:\n%s", link)
	}
}

func TestAnArticleIsNotMadeTwice(t *testing.T) {
	f := &fakeDevto{user: "alice", key: "k"}
	ts := httptest.NewTLSServer(f)
	defer ts.Close()
	url := setupPost(t)
	c := newTestClient(ts, "k")
	s := open(t, url)
	if _, err := Post(context.Background(), Target{Site: s, Client: c}, snap(t, s), "posts", postPath, PostInput{}, author, nowT); err != nil {
		t.Fatal(err)
	}
	s = open(t, url)
	_, err := Post(context.Background(), Target{Site: s, Client: c}, snap(t, s), "posts", postPath, PostInput{}, author, nowT)
	if !errors.Is(err, ErrAlreadyPosted) || f.count() != 1 {
		t.Fatalf("second post: err %v, articles %d", err, f.count())
	}
}

func TestRefusedPostsCreateNothing(t *testing.T) {
	f := &fakeDevto{user: "alice", key: "k"}
	ts := httptest.NewTLSServer(f)
	defer ts.Close()
	url := setupPost(t)
	ctx := context.Background()
	cases := map[string]struct {
		c    *Client
		coll string
		user string
		want error
	}{
		"signed out":         {nil, "posts", "alice", ErrSignedOut},
		"another account":    {newTestClient(ts, "k"), "posts", "bob", ErrWrongAccount},
		"unknown collection": {newTestClient(ts, "k"), "notes", "alice", ErrCollectionOff},
		"refused key":        {newTestClient(ts, "wrong"), "posts", "alice", ErrUnauthorized},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f.user = tc.user
			s := open(t, url)
			_, err := Post(ctx, Target{Site: s, Client: tc.c}, snap(t, s), tc.coll, postPath, PostInput{}, author, nowT)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
	if f.count() != 0 {
		t.Fatalf("refused posts created %d articles", f.count())
	}
}

func TestAnArticleMadeButNotLinkedIsRetriedWithoutAgain(t *testing.T) {
	f := &fakeDevto{user: "alice", key: "k"}
	ts := httptest.NewTLSServer(f)
	defer ts.Close()
	url := setupPost(t)
	ctx := context.Background()
	c := newTestClient(ts, "k")

	stale := open(t, url)
	staleSnap := snap(t, stale)
	other := open(t, url)
	if _, err := Save(ctx, Target{Site: other}, snap(t, other), Input{
		Account: "alice", URL: "https://example.org",
		Collections: map[string]schema.DevtoCollection{"posts": {Post: schema.DevtoPostExplicit, URL: "/blog/{slug}/", Publish: true, Tags: true, Cover: true}},
	}, author); err != nil {
		t.Fatal(err)
	}
	got, err := Post(ctx, Target{Site: stale, Client: c}, staleSnap, "posts", postPath, PostInput{}, author, nowT)
	if !errors.Is(err, ErrNotLinked) || got.URL == "" {
		t.Fatalf("err = %v, posted %+v", err, got)
	}
	if f.count() != 1 {
		t.Fatalf("articles = %d", f.count())
	}

	fresh := open(t, url)
	again, err := Post(ctx, Target{Site: fresh, Client: c}, snap(t, fresh), "posts", postPath, PostInput{Remembered: got}, author, nowT)
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if again != got || f.count() != 1 {
		t.Fatalf("retry = %+v, articles %d", again, f.count())
	}
	if !strings.Contains(mainFileAt(t, open(t, url), postPath), "hello-42") {
		t.Fatal("the retry did not link the entry")
	}
}

func TestAnArticleWithoutAnAddressIsNotLinked(t *testing.T) {
	f := &fakeDevto{user: "alice", key: "k", omitURL: true}
	ts := httptest.NewTLSServer(f)
	defer ts.Close()
	url := setupPost(t)
	s := open(t, url)
	_, err := Post(context.Background(), Target{Site: s, Client: newTestClient(ts, "k")}, snap(t, s), "posts", postPath, PostInput{}, author, nowT)
	if !errors.Is(err, ErrNoURL) {
		t.Fatalf("err = %v", err)
	}
	if strings.Contains(mainFileAt(t, open(t, url), postPath), "dev.to") {
		t.Fatal("an article with no address linked the entry")
	}
}

func TestADraftStopsThePost(t *testing.T) {
	f := &fakeDevto{user: "alice", key: "k"}
	ts := httptest.NewTLSServer(f)
	defer ts.Close()
	s := open(t, setupPost(t))
	sn := snap(t, s)
	sc, err := schema.Load(sn.Main)
	if err != nil {
		t.Fatal(err)
	}
	e, err := content.Open(sn, sc.Collections[0], postPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := content.Save(s, sn, sc.Collections[0], content.Edit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Draft"}}, author); err != nil {
		t.Fatal(err)
	}
	_, err = Post(context.Background(), Target{Site: s, Client: newTestClient(ts, "k")}, snap(t, s), "posts", postPath, PostInput{}, author, nowT)
	if !errors.Is(err, ErrDraft) || f.count() != 0 {
		t.Fatalf("err = %v, articles %d", err, f.count())
	}
}

var _ = repo.ErrNotFound

// An article that was created but whose answer cannot be read is reported with the read failure, and it is still an
// article without an address, so nothing is linked.
func TestAnUnreadableAnswerIsReportedWithItsCause(t *testing.T) {
	f := &fakeDevto{user: "alice", key: "k", badAnswer: true}
	ts := httptest.NewTLSServer(f)
	defer ts.Close()
	_, err := newTestClient(ts, "k").Create(context.Background(), longform.Article{Title: "Hello", Markdown: "x"}, false)
	if !errors.Is(err, ErrNoURL) {
		t.Fatalf("err = %v, want ErrNoURL", err)
	}
	if !strings.Contains(err.Error(), "could not be read") {
		t.Fatalf("the read failure is missing from %q", err)
	}
}
