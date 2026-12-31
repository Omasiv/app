package micropub

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
)

var now = time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)

const entryPath = "content/posts/hello.md"

const entryBody = `---
title: Hello
tags:
  - go
  - notes
---
Hello body ![Cat photo](img/cat.jpg) ![Remote](https://cdn.example.org/x.png) ![Logo](/static/logo.png) ![Local](ftp://host/a.png)
`

// fakeMicropub is a Micropub endpoint that records each form it is sent.
type fakeMicropub struct {
	mu    sync.Mutex
	token string
	forms []url.Values
}

func (f *fakeMicropub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer "+f.token {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if err := r.ParseForm(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	f.forms = append(f.forms, r.PostForm)
	w.Header().Set("Location", "https://micro.example.net/p/"+string(rune('0'+len(f.forms))))
	w.WriteHeader(http.StatusCreated)
}

func (f *fakeMicropub) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.forms)
}

// setup seeds a site with Micropub settings that name the fake endpoint, and an entry with images and tags.
func setup(t *testing.T, endpoint string, extra map[string]string) string {
	t.Helper()
	srv := testgit.New(t)
	data, err := schema.MarshalMicropub(schema.Micropub{
		Endpoint: endpoint, URL: "https://example.com", Key: schema.DefaultMicropubKey,
		Collections: map[string]schema.MicropubCollection{"posts": {
			Post: schema.MicropubPostExplicit, URL: "/blog/{slug}/", Template: "{title} {url}", Title: true, Tags: true,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"omasiv.yml":        blogYAML,
		entryPath:           entryBody,
		schema.MicropubFile: string(data),
	}
	for k, v := range extra {
		files[k] = v
	}
	return seed(t, srv, files)
}

func postIn(text string) PostInput { return PostInput{Text: text} }

func target(t *testing.T, s *site.Site, c *Client) Target { return Target{Site: s, Client: c} }

func TestSuggestPreviewsTheTextImagesAndProblems(t *testing.T) {
	f := &fakeMicropub{token: "tok"}
	ts := httptest.NewTLSServer(f)
	defer ts.Close()
	s := open(t, setup(t, ts.URL, nil))
	pv, err := Suggest(snap(t, s), "posts", entryPath, now)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(pv.Text, "Hello https://example.com/blog/hello/") {
		t.Fatalf("text = %q", pv.Text)
	}
	if pv.Name != true || len(pv.Tags) != 2 {
		t.Fatalf("name %v, tags %v", pv.Name, pv.Tags)
	}
	if len(pv.Images) != 4 || pv.Problems[0] != "" || pv.Problems[1] != "" || pv.Problems[2] != "" ||
		!strings.Contains(pv.Problems[3], "a.png has no public address") {
		t.Fatalf("images %+v problems %q", pv.Images, pv.Problems)
	}
}

func TestPostCreatesThePostAndLinksTheEntry(t *testing.T) {
	f := &fakeMicropub{token: "tok"}
	ts := httptest.NewTLSServer(f)
	defer ts.Close()
	url := setup(t, ts.URL, nil)
	s := open(t, url)
	got, err := Post(context.Background(), target(t, s, NewClient(ts.URL, "tok", ts.Client())),
		snap(t, s), "posts", entryPath, postIn("Hello from Omasiv"), author, now)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	if got.URL != "https://micro.example.net/p/1" {
		t.Fatalf("url = %q", got.URL)
	}
	if got.LeftOut == "" || !strings.Contains(got.LeftOut, "a.png") {
		t.Fatalf("left out = %q", got.LeftOut)
	}
	if f.count() != 1 {
		t.Fatalf("posts = %d", f.count())
	}
	form := f.forms[0]
	if form.Get("content") != "Hello from Omasiv" || form.Get("name") != "Hello" || form.Get("h") != "entry" {
		t.Fatalf("form = %v", form)
	}
	if got := form["category[]"]; len(got) != 2 || got[0] != "go" {
		t.Fatalf("categories = %v", got)
	}
	photos := form["photo[]"]
	if len(photos) != 3 || photos[0] != "https://example.com/blog/hello/img/cat.jpg" || photos[2] != "https://example.com/logo.png" {
		t.Fatalf("photos = %v", photos)
	}
	if alts := form["mp-photo-alt[]"]; len(alts) != 3 || alts[0] != "Cat photo" {
		t.Fatalf("alts = %v", alts)
	}
	link := mainFile(t, open(t, url), entryPath)
	if !strings.Contains(link, "https://micro.example.net/p/1") {
		t.Fatalf("the entry does not link its post:\n%s", link)
	}
}

func TestAPostIsNotMadeTwice(t *testing.T) {
	f := &fakeMicropub{token: "tok"}
	ts := httptest.NewTLSServer(f)
	defer ts.Close()
	url := setup(t, ts.URL, nil)
	c := NewClient(ts.URL, "tok", ts.Client())
	s := open(t, url)
	if _, err := Post(context.Background(), target(t, s, c), snap(t, s), "posts", entryPath, postIn("once"), author, now); err != nil {
		t.Fatal(err)
	}
	s = open(t, url)
	_, err := Post(context.Background(), target(t, s, c), snap(t, s), "posts", entryPath, postIn("again"), author, now)
	if !errors.Is(err, ErrAlreadyPosted) || f.count() != 1 {
		t.Fatalf("second post: err %v, posts %d", err, f.count())
	}
}

func TestNoImagesSendsTheTextAlone(t *testing.T) {
	f := &fakeMicropub{token: "tok"}
	ts := httptest.NewTLSServer(f)
	defer ts.Close()
	s := open(t, setup(t, ts.URL, nil))
	in := postIn("text only")
	in.NoImages = true
	if _, err := Post(context.Background(), target(t, s, NewClient(ts.URL, "tok", ts.Client())), snap(t, s), "posts", entryPath, in, author, now); err != nil {
		t.Fatal(err)
	}
	if len(f.forms[0]["photo[]"]) != 0 {
		t.Fatal("images were sent with NoImages")
	}
}

func TestRefusedPostsLinkNothingAndPostNothing(t *testing.T) {
	f := &fakeMicropub{token: "tok"}
	ts := httptest.NewTLSServer(f)
	defer ts.Close()
	url := setup(t, ts.URL, nil)
	ctx := context.Background()
	cases := map[string]struct {
		c    *Client
		coll string
		want error
	}{
		"signed out":         {nil, "posts", ErrSignedOut},
		"other endpoint":     {NewClient("https://other.example/mp", "tok", ts.Client()), "posts", ErrWrongEndpoint},
		"unknown collection": {NewClient(ts.URL, "tok", ts.Client()), "notes", ErrCollectionOff},
		"refused token":      {NewClient(ts.URL, "wrong", ts.Client()), "posts", ErrUnauthorized},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			s := open(t, url)
			_, err := Post(ctx, target(t, s, tc.c), snap(t, s), tc.coll, entryPath, postIn("x"), author, now)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
	if f.count() != 0 {
		t.Fatalf("refused posts reached the server %d times", f.count())
	}
	if strings.Contains(mainFile(t, open(t, url), entryPath), "micro.example.net") {
		t.Fatal("a refused post linked the entry")
	}
}

func TestAPostMadeButNotLinkedIsRetriedWithoutAgain(t *testing.T) {
	f := &fakeMicropub{token: "tok"}
	ts := httptest.NewTLSServer(f)
	defer ts.Close()
	url := setup(t, ts.URL, nil)
	ctx := context.Background()
	c := NewClient(ts.URL, "tok", ts.Client())

	// Read the site, then another clone moves the publish branch: the link commit fails after the post is made.
	stale := open(t, url)
	staleSnap := snap(t, stale)
	other := open(t, url)
	if _, err := Save(ctx, Target{Site: other}, snap(t, other), Input{URL: "https://example.org", Collections: map[string]schema.MicropubCollection{"posts": {Post: schema.MicropubPostExplicit, URL: "/blog/{slug}/", Template: "{title} {url}", Title: true, Tags: true}}}, author); err != nil {
		t.Fatal(err)
	}
	got, err := Post(ctx, target(t, stale, c), staleSnap, "posts", entryPath, postIn("hello"), author, now)
	if !errors.Is(err, ErrNotLinked) || got.URL == "" {
		t.Fatalf("err = %v, url %q", err, got.URL)
	}
	if f.count() != 1 {
		t.Fatalf("posts = %d", f.count())
	}

	// The shell keeps the address and passes it back: only the link is written.
	fresh := open(t, url)
	again, err := Post(ctx, target(t, fresh, c), snap(t, fresh), "posts", entryPath, PostInput{Remembered: got.URL}, author, now)
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if again.URL != got.URL || f.count() != 1 {
		t.Fatalf("retry url %q, posts %d", again.URL, f.count())
	}
	if !strings.Contains(mainFile(t, open(t, url), entryPath), got.URL) {
		t.Fatal("the retry did not link the entry")
	}
}

func TestADraftStopsThePost(t *testing.T) {
	f := &fakeMicropub{token: "tok"}
	ts := httptest.NewTLSServer(f)
	defer ts.Close()
	s := open(t, setup(t, ts.URL, nil))
	sn := snap(t, s)
	sc, err := schema.Load(sn.Main)
	if err != nil {
		t.Fatal(err)
	}
	e, err := content.Open(sn, sc.Collections[0], entryPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := content.Save(s, sn, sc.Collections[0], content.Edit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Draft"}}, author); err != nil {
		t.Fatal(err)
	}
	_, err = Post(context.Background(), target(t, s, NewClient(ts.URL, "tok", ts.Client())), snap(t, s), "posts", entryPath, postIn("x"), author, now)
	if !errors.Is(err, ErrDraft) || f.count() != 0 {
		t.Fatalf("err = %v, posts %d", err, f.count())
	}
}

func mainFile(t *testing.T, s *site.Site, p string) string {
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

func TestPicturesGoWithoutText(t *testing.T) {
	f := &fakeMicropub{token: "tok"}
	ts := httptest.NewTLSServer(f)
	defer ts.Close()
	s := open(t, setup(t, ts.URL, map[string]string{"content/posts/words.md": "---\ntitle: Words\n---\nNo picture\n"}))
	c := NewClient(ts.URL, "tok", ts.Client())
	if _, err := Send(context.Background(), target(t, s, c), snap(t, s), "posts", entryPath, postIn(""), now); err != nil {
		t.Fatalf("pictures alone: %v", err)
	}
	if f.count() != 1 || len(f.forms[0]["photo[]"]) != 3 || f.forms[0].Has("content") {
		t.Fatalf("sent = %v", f.forms)
	}
	if _, err := Send(context.Background(), target(t, s, c), snap(t, s), "posts", "content/posts/words.md", postIn(""), now); err == nil || f.count() != 1 {
		t.Fatalf("a post with no text and no picture: %v, posts %d", err, f.count())
	}
}
