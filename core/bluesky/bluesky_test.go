package bluesky

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/atprotosite"
	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/internal/fakepds"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/publish"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/site"
	"github.com/Omasiv/app/core/standardsite"
)

var (
	now    = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	author = repo.Signature{Name: "Test", Email: "test@example.invalid", When: time.Unix(1700000000, 0)}
)

const blogYAML = `version: 1
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    url: /blog/{slug}/
    fields:
      - {name: title, type: string}
      - {name: summary, type: string}
      - {name: body, type: markdown}
`

const bskyYAML = "did: " + fakepds.DID + "\nurl: https://example.com/\ncollections:\n  posts:\n    post: explicit\n    url: /blog/{slug}/\n    template: \"{title} {url}\"\n    linkCard: true\n"

const hello = "---\ntitle: Hello\nsummary: A short one\n---\nHello body\n"

var seeds atomic.Int64

// seed makes a new origin with files on its main branch. Each origin has its own name, so tests can share a server.
func seed(t *testing.T, srv *testgit.Server, files map[string]string) string {
	t.Helper()
	url := srv.InitBare(fmt.Sprintf("blog-%d", seeds.Add(1)))
	src := t.TempDir()
	gitIn(t, src, "init", "-q", "-b", "main")
	writeAll(t, src, files)
	gitIn(t, src, "add", "-A")
	gitIn(t, src, "commit", "-q", "-m", "seed")
	gitIn(t, src, "push", "-q", url, "main")
	return url
}

// base is the blog every test starts from: a Bluesky site with one explicit collection, and hello.
func base() map[string]string {
	return map[string]string{
		"omasiv.yml":             blogYAML,
		"content/posts/hello.md": hello,
		schemaBlueskyFile:        bskyYAML,
	}
}

const schemaBlueskyFile = ".omasiv/bluesky.yml"

func writeAll(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for p, c := range files {
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.invalid"}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// open clones origin and fetches what a snapshot does not fetch on its own: the entry's files.
func open(t *testing.T, url string) *site.Site {
	t.Helper()
	r, err := repo.Clone(context.Background(), url, filepath.Join(t.TempDir(), "clone.git"), repo.Options{})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}
	s, err := site.New(r, site.Config{Branch: "main", Prefix: "omasiv"})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func snap(t *testing.T, s *site.Site) content.Snapshot {
	t.Helper()
	sn, err := content.Current(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	return sn
}

func signedIn(t *testing.T) (*fakepds.Server, *atproto.Client, *atproto.Session) {
	t.Helper()
	f := fakepds.New()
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
	return f, c, &s
}

// draftTitle saves a title change to hello in a draft, so the entry has one.
func draftTitle(t *testing.T, s *site.Site, p, title string) {
	t.Helper()
	sn := snap(t, s)
	c, err := content.FindCollection(sn.Main, "posts")
	if err != nil {
		t.Fatal(err)
	}
	e, err := content.Open(sn, c, p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := content.Save(s, sn, c, content.Edit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": title}}, author); err != nil {
		t.Fatal(err)
	}
}

func input() Input { return Input{Text: "Hello from the blog", LinkCard: true} }

func TestPostWritesThePostAndLinksTheEntry(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, base()))
	f, client, sess := signedIn(t)
	target := Target{Site: s, Client: client, Session: sess}

	out, err := Post(context.Background(), target, snap(t, s), "posts", "content/posts/hello.md", input(), author, now, &atproto.TIDClock{})
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	if out.URI == "" || out.CID == "" {
		t.Fatalf("posted = %+v", out)
	}
	if f.Records() != 1 {
		t.Fatalf("records = %d, want the post", f.Records())
	}
	rec, _, err := client.GetRecord(context.Background(), *target.Session, fakepds.DID, standardsite.PostCollection, postKey(fakepds.DID, "content/posts/hello.md"))
	if err != nil {
		t.Fatalf("the post is not at its key: %v", err)
	}
	if !strings.Contains(string(rec.Value), "Hello from the blog") || !strings.Contains(string(rec.Value), "https://example.com/blog/hello/") {
		t.Fatalf("the post = %s", rec.Value)
	}
	fileOnMain := mainFile(t, s, "content/posts/hello.md")
	if !strings.Contains(fileOnMain, "bluesky:") || !strings.Contains(fileOnMain, out.URI) {
		t.Fatalf("the entry does not link to its post:\n%s", fileOnMain)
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

func TestSuggestUsesTheTemplateAndTheLink(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, base()))
	pv, err := Suggest(snap(t, s), "posts", "content/posts/hello.md", now)
	if err != nil {
		t.Fatal(err)
	}
	// The template is "{title} {url}": the title, then the link.
	if pv.Text != "Hello https://example.com/blog/hello/" {
		t.Fatalf("preview text = %q", pv.Text)
	}
	if pv.Link != "https://example.com/blog/hello/" || pv.Title != "Hello" || pv.Description != "A short one" {
		t.Fatalf("preview = %+v", pv)
	}
}

func TestPostRefusesWhatItCannotDo(t *testing.T) {
	srv := testgit.New(t)
	ctx := context.Background()
	var tids atproto.TIDClock

	t.Run("site without bluesky settings", func(t *testing.T) {
		files := base()
		delete(files, schemaBlueskyFile)
		s := open(t, seed(t, srv, files))
		_, client, sess := signedIn(t)
		_, err := Post(ctx, Target{Site: s, Client: client, Session: sess}, snap(t, s), "posts", "content/posts/hello.md", input(), author, now, &tids)
		if !errors.Is(err, ErrOff) {
			t.Fatalf("err = %v, want ErrOff", err)
		}
	})
	t.Run("collection that does not post", func(t *testing.T) {
		files := base()
		files[schemaBlueskyFile] = strings.Replace(bskyYAML, "post: explicit", `post: "off"`, 1)
		s := open(t, seed(t, srv, files))
		_, client, sess := signedIn(t)
		_, err := Post(ctx, Target{Site: s, Client: client, Session: sess}, snap(t, s), "posts", "content/posts/hello.md", input(), author, now, &tids)
		if !errors.Is(err, ErrCollectionOff) {
			t.Fatalf("err = %v, want ErrCollectionOff", err)
		}
	})
	t.Run("signed out", func(t *testing.T) {
		s := open(t, seed(t, srv, base()))
		_, err := Post(ctx, Target{Site: s}, snap(t, s), "posts", "content/posts/hello.md", input(), author, now, &tids)
		if !errors.Is(err, ErrSignedOut) {
			t.Fatalf("err = %v, want ErrSignedOut", err)
		}
	})
	t.Run("a draft changes the entry", func(t *testing.T) {
		url := seed(t, srv, base())
		s := open(t, url)
		draftTitle(t, s, "content/posts/hello.md", "Draft")
		_, client, sess := signedIn(t)
		_, err := Post(ctx, Target{Site: s, Client: client, Session: sess}, snap(t, s), "posts", "content/posts/hello.md", input(), author, now, &tids)
		if !errors.Is(err, ErrDraft) {
			t.Fatalf("err = %v, want ErrDraft", err)
		}
	})
	t.Run("a JSON entry cannot hold the link, and nothing is posted", func(t *testing.T) {
		files := base()
		files["content/posts/json.md"] = "{\"title\": \"J\"}\nbody\n"
		s := open(t, seed(t, srv, files))
		f, client, sess := signedIn(t)
		_, err := Post(ctx, Target{Site: s, Client: client, Session: sess}, snap(t, s), "posts", "content/posts/json.md", input(), author, now, &tids)
		if !errors.Is(err, ErrReadOnly) {
			t.Fatalf("err = %v, want ErrReadOnly", err)
		}
		if f.Records() != 0 {
			t.Fatalf("a refused post still wrote %d records", f.Records())
		}
	})
	t.Run("a session for another account", func(t *testing.T) {
		files := base()
		files[schemaBlueskyFile] = strings.Replace(bskyYAML, fakepds.DID, "did:plc:zzzzzzzzzzzzzzzzzzzzzzzz", 1)
		s := open(t, seed(t, srv, files))
		_, client, sess := signedIn(t)
		_, err := Post(ctx, Target{Site: s, Client: client, Session: sess}, snap(t, s), "posts", "content/posts/hello.md", input(), author, now, &tids)
		if !errors.Is(err, ErrWrongAccount) {
			t.Fatalf("err = %v, want ErrWrongAccount", err)
		}
	})
}

func TestPostingTwiceIsRefused(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, base()))
	_, client, sess := signedIn(t)
	target := Target{Site: s, Client: client, Session: sess}
	var tids atproto.TIDClock
	if _, err := Post(context.Background(), target, snap(t, s), "posts", "content/posts/hello.md", input(), author, now, &tids); err != nil {
		t.Fatal(err)
	}
	_, err := Post(context.Background(), target, snap(t, s), "posts", "content/posts/hello.md", input(), author, now, &tids)
	if !errors.Is(err, ErrAlreadyPosted) {
		t.Fatalf("second post = %v, want ErrAlreadyPosted", err)
	}
}

func TestPostToAPublishedEntryRefreshesItsDocumentRecord(t *testing.T) {
	srv := testgit.New(t)
	url := seed(t, srv, base())
	s := open(t, url)
	f, client, sess := signedIn(t)
	var tids atproto.TIDClock
	target := Target{Site: s, Client: client, Session: sess}
	ctx := context.Background()

	// Turn atproto on, then publish the entry, so it has a document record.
	if _, err := atprotosite.Enable(ctx, atprotosite.Target{Site: s, Client: client, Session: sess}, snap(t, s),
		atprotosite.Input{Name: "My Site", URL: "https://example.com"}, author, now, &tids); err != nil {
		t.Fatalf("Enable atproto: %v", err)
	}
	s = open(t, url)
	target.Site = s
	draftTitle(t, s, "content/posts/hello.md", "Hello again")
	plan, err := publish.Prepare(snap(t, s), "posts/hello", now, &tids)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := publish.Publish(ctx, target, plan, author, ""); err != nil {
		t.Fatal(err)
	}
	rkey := plan.Puts[0].RKey

	out, err := Post(ctx, target, snap(t, s), "posts", "content/posts/hello.md", input(), author, now, &tids)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	if out.Document.State != publish.Published {
		t.Fatalf("the document record was not written again: %+v", out.Document)
	}
	rec, _, err := client.GetRecord(ctx, *target.Session, fakepds.DID, standardsite.CollectionDocument, rkey)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rec.Value), out.URI) {
		t.Fatalf("the document record does not carry the post's reference: %s", rec.Value)
	}
	_ = f
}

// mediaFiles adds an entry whose body has two images (one missing) and a cover, to the blog.
func mediaFiles() map[string]string {
	files := base()
	files["content/posts/pics.md"] = "---\ntitle: Pics\nsummary: Some pictures\nimage: cover.png\n---\n![A view](view.png)\n\n![Gone](gone.png)\n"
	files["content/posts/view.png"] = string(png)
	files["cover.png"] = string(png)
	return files
}

var png = []byte("\x89PNG\r\n\x1a\n" + strings.Repeat("x", 64))

func TestPostAttachesTheImagesAndSaysWhichWereLeftOut(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, mediaFiles()))
	_, client, sess := signedIn(t)
	target := Target{Site: s, Client: client, Session: sess}
	var tids atproto.TIDClock

	pv, err := Suggest(snap(t, s), "posts", "content/posts/pics.md", now)
	if err != nil {
		t.Fatal(err)
	}
	if pv.Image != "cover.png" || len(pv.Images) != 2 || pv.Images[0].Problem != "" || pv.Images[1].Problem == "" {
		t.Fatalf("preview = %+v", pv)
	}

	out, err := Post(context.Background(), target, snap(t, s), "posts", "content/posts/pics.md",
		Input{Text: "Pictures", LinkCard: true, Images: true}, author, now, &tids)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	if !strings.Contains(out.LeftOut, "gone.png") {
		t.Fatalf("left out = %q", out.LeftOut)
	}
	rec, _, err := client.GetRecord(context.Background(), *target.Session, fakepds.DID, standardsite.PostCollection,
		postKey(fakepds.DID, "content/posts/pics.md"))
	if err != nil {
		t.Fatal(err)
	}
	v := string(rec.Value)
	if !strings.Contains(v, "app.bsky.embed.images") || strings.Contains(v, "app.bsky.embed.external") {
		t.Fatalf("the images should take the card's place: %s", v)
	}
	if !strings.Contains(v, "https://example.com/blog/pics/") {
		t.Fatalf("the link should go in the text when the images take the card: %s", v)
	}
}

func TestPostAsACardCarriesTheThumbnail(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, mediaFiles()))
	_, client, sess := signedIn(t)
	target := Target{Site: s, Client: client, Session: sess}
	var tids atproto.TIDClock

	if _, err := Post(context.Background(), target, snap(t, s), "posts", "content/posts/pics.md",
		Input{Text: "A card", LinkCard: true}, author, now, &tids); err != nil {
		t.Fatalf("Post: %v", err)
	}
	rec, _, err := client.GetRecord(context.Background(), *target.Session, fakepds.DID, standardsite.PostCollection,
		postKey(fakepds.DID, "content/posts/pics.md"))
	if err != nil {
		t.Fatal(err)
	}
	v := string(rec.Value)
	if !strings.Contains(v, "app.bsky.embed.external") || !strings.Contains(v, `"thumb"`) {
		t.Fatalf("the card should carry its thumbnail: %s", v)
	}
}

func TestSuggestLeavesThePicturesAltTextOut(t *testing.T) {
	srv := testgit.New(t)
	files := base()
	files[".omasiv/bluesky.yml"] = strings.Replace(files[".omasiv/bluesky.yml"], "{title} {url}", "{body}", 1)
	files["content/posts/pics.md"] = "---\ntitle: Pics\n---\nOut today.\n\n![screenshot 2026 12 30](/images/screenshot-2026-12-30.png)\n"
	pv, err := Suggest(snap(t, open(t, seed(t, srv, files))), "posts", "content/posts/pics.md", now)
	if err != nil {
		t.Fatal(err)
	}
	if pv.Text != "Out today." {
		t.Fatalf("text = %q", pv.Text)
	}
}
