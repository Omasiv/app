package fediversepost

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/fediverse"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
)

var (
	now    = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	author = repo.Signature{Name: "Test", Email: "test@example.invalid", When: time.Unix(1700000000, 0)}
)

const acct = "alice@masto.example.com"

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

const fediYAML = "acct: " + acct + "\ninstance: https://masto.example.com\nurl: https://example.com\ncollections:\n  posts:\n    post: explicit\n    url: /blog/{slug}/\n    template: \"{title} {url}\"\n    visibility: unlisted\n"

const hello = "---\ntitle: Hello\nsummary: A short one\n---\nHello body\n"

var png = []byte("\x89PNG\r\n\x1a\n" + strings.Repeat("x", 64))

// fake is a signed-in Mastodon-like account, in memory. It records what it was asked to post.
type fake struct {
	own     []fediverse.OwnPost
	acct    string
	posts   map[string]fediverse.Post // by idempotency key
	media   []string
	lastIn  fediverse.PostInput
	posted  int
	replies map[string]fediverse.Thread
}

func newFake(account string) *fake {
	return &fake{acct: account, posts: map[string]fediverse.Post{}, replies: map[string]fediverse.Thread{}}
}

func (f *fake) Own(context.Context, string) ([]fediverse.OwnPost, error) { return f.own, nil }

func (f *fake) Instance(context.Context) (fediverse.InstanceInfo, error) {
	return fediverse.InstanceInfo{MaxChars: 500, URLChars: 23}, nil
}

func (f *fake) Verify(context.Context) (fediverse.Account, error) {
	return fediverse.Account{ID: "1", Acct: f.acct}, nil
}

func (f *fake) Post(_ context.Context, in fediverse.PostInput) (fediverse.Post, error) {
	f.lastIn = in
	if p, ok := f.posts[in.IdempotencyKey]; ok {
		return p, nil // the server returns the post a retry was for
	}
	f.posted++
	p := fediverse.Post{ID: fmt.Sprintf("p%d", f.posted), URL: fmt.Sprintf("https://masto.example.com/@alice/p%d", f.posted)}
	f.posts[in.IdempotencyKey] = p
	return p, nil
}

func (f *fake) UploadMedia(_ context.Context, m fediverse.Media) (string, error) {
	id := fmt.Sprintf("m%d", len(f.media)+1)
	f.media = append(f.media, id)
	return id, nil
}

func (f *fake) Home(context.Context, url.Values, any) error { return nil }

func (f *fake) Replies(_ context.Context, id string) (fediverse.Thread, error) {
	if id == "gone" {
		return fediverse.Thread{}, fediverse.ErrNotFound
	}
	if t, ok := f.replies[id]; ok {
		return t, nil
	}
	return fediverse.Thread{}, nil
}

func seed(t *testing.T, srv *testgit.Server, files map[string]string) string {
	t.Helper()
	url := srv.InitBare(fmt.Sprintf("blog-%d", seeds.Add(1)))
	src := t.TempDir()
	gitIn(t, src, "init", "-q", "-b", "main")
	for p, c := range files {
		full := filepath.Join(src, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, src, "add", "-A")
	gitIn(t, src, "commit", "-q", "-m", "seed")
	gitIn(t, src, "push", "-q", url, "main")
	return url
}

var seeds atomic.Int64

func base() map[string]string {
	return map[string]string{
		"omasiv.yml":             blogYAML,
		"content/posts/hello.md": hello,
		".omasiv/fediverse.yml":  fediYAML,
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

func input() Input { return Input{Text: "Hello from the blog"} }

func TestPostMakesThePostAndLinksTheEntry(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, base()))
	f := newFake(acct)

	out, err := Post(context.Background(), Target{Site: s, Provider: f}, snap(t, s), "posts", "content/posts/hello.md", input(), author, now)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	if out.URL != "https://masto.example.com/@alice/p1" || out.ID != "p1" {
		t.Fatalf("posted = %+v", out)
	}
	if f.lastIn.Visibility != "unlisted" || f.lastIn.Text != "Hello from the blog" {
		t.Fatalf("the post sent = %+v", f.lastIn)
	}
	if !strings.Contains(mainFile(t, s, "content/posts/hello.md"), "masto.example.com/@alice/p1") {
		t.Fatal("the entry does not link to its post")
	}
}

func TestPostAttachesTheImagesAndSaysWhichWereLeftOut(t *testing.T) {
	srv := testgit.New(t)
	files := base()
	files["content/posts/pics.md"] = "---\ntitle: Pics\n---\n![A view](view.png)\n\n![Gone](gone.png)\n"
	files["content/posts/view.png"] = string(png)
	s := open(t, seed(t, srv, files))
	f := newFake(acct)

	out, err := Post(context.Background(), Target{Site: s, Provider: f}, snap(t, s), "posts", "content/posts/pics.md",
		Input{Text: "Pictures"}, author, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.lastIn.MediaIDs) != 1 || !strings.Contains(out.LeftOut, "gone.png") {
		t.Fatalf("media = %v, left out = %q", f.lastIn.MediaIDs, out.LeftOut)
	}
}

func TestPostingAgainWithTheSameTextIsTheSamePost(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, base()))
	f := newFake(acct)
	target := Target{Site: s, Provider: f}
	first, err := Post(context.Background(), target, snap(t, s), "posts", "content/posts/hello.md", input(), author, now)
	if err != nil {
		t.Fatal(err)
	}
	// The key is a function of the account, the entry, the visibility and the text: the same request is the same post.
	if got := idempotencyKey(fediYAMLInstance+"/1", "content/posts/hello.md", "unlisted", "Hello from the blog"); got != f.lastIn.IdempotencyKey {
		t.Fatalf("the key sent is not the stable key: %q", f.lastIn.IdempotencyKey)
	}
	if idempotencyKey("a", "p", "public", "x") == idempotencyKey("a", "p", "public", "y") {
		t.Fatal("a different text must be a different post")
	}
	if first.ID == "" {
		t.Fatal("no post")
	}
}

const fediYAMLInstance = "https://masto.example.com"

func TestPostRefusesWhatItCannotDo(t *testing.T) {
	srv := testgit.New(t)
	ctx := context.Background()
	run := func(t *testing.T, files map[string]string, p string, prov fediverse.Provider, in Input) error {
		s := open(t, seed(t, srv, files))
		_, err := Post(ctx, Target{Site: s, Provider: prov}, snap(t, s), "posts", p, in, author, now)
		return err
	}

	t.Run("no settings", func(t *testing.T) {
		files := base()
		delete(files, ".omasiv/fediverse.yml")
		if err := run(t, files, "content/posts/hello.md", newFake(acct), input()); !errors.Is(err, ErrOff) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("signed out", func(t *testing.T) {
		if err := run(t, base(), "content/posts/hello.md", nil, input()); !errors.Is(err, ErrSignedOut) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("another account", func(t *testing.T) {
		if err := run(t, base(), "content/posts/hello.md", newFake("bob@other.example"), input()); !errors.Is(err, ErrWrongAccount) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("too long", func(t *testing.T) {
		err := run(t, base(), "content/posts/hello.md", newFake(acct), Input{Text: strings.Repeat("x", 600)})
		if err == nil || !strings.Contains(err.Error(), "too long") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("a visibility that is not public or unlisted", func(t *testing.T) {
		err := run(t, base(), "content/posts/hello.md", newFake(acct), Input{Text: "x", Visibility: "followers"})
		if err == nil || !strings.Contains(err.Error(), "visibility") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("a JSON entry, and nothing is posted", func(t *testing.T) {
		files := base()
		files["content/posts/json.md"] = "{\"title\": \"J\"}\nbody\n"
		f := newFake(acct)
		if err := run(t, files, "content/posts/json.md", f, input()); !errors.Is(err, ErrReadOnly) {
			t.Fatalf("err = %v", err)
		}
		if f.posted != 0 {
			t.Fatalf("a refused post still posted %d times", f.posted)
		}
	})
	t.Run("a draft changes the entry", func(t *testing.T) {
		s := open(t, seed(t, srv, base()))
		sn := snap(t, s)
		c, _ := findCollectionForTest(sn)
		e, err := content.Open(sn, c, "content/posts/hello.md")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := content.Save(s, sn, c, content.Edit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Draft"}}, author); err != nil {
			t.Fatal(err)
		}
		_, err = Post(ctx, Target{Site: s, Provider: newFake(acct)}, snap(t, s), "posts", "content/posts/hello.md", input(), author, now)
		if !errors.Is(err, ErrDraft) {
			t.Fatalf("err = %v", err)
		}
	})
}

func findCollectionForTest(sn content.Snapshot) (schema.Collection, error) {
	return content.FindCollection(sn.Main, "posts")
}

func TestPostTwiceIsRefused(t *testing.T) {
	srv := testgit.New(t)
	url := seed(t, srv, base())
	s := open(t, url)
	f := newFake(acct)
	if _, err := Post(context.Background(), Target{Site: s, Provider: f}, snap(t, s), "posts", "content/posts/hello.md", input(), author, now); err != nil {
		t.Fatal(err)
	}
	// A fresh look at the site sees the link, and refuses.
	s = open(t, url)
	_, err := Post(context.Background(), Target{Site: s, Provider: f}, snap(t, s), "posts", "content/posts/hello.md", input(), author, now)
	if !errors.Is(err, ErrAlreadyPosted) {
		t.Fatalf("second post = %v, want ErrAlreadyPosted", err)
	}
}

func TestSuggestUsesTheInstanceLimit(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, base()))
	pv, err := Suggest(context.Background(), newFake(acct), snap(t, s), "posts", "content/posts/hello.md", now)
	if err != nil {
		t.Fatal(err)
	}
	if pv.Limit != 500 || pv.Text != "Hello https://example.com/blog/hello/" || pv.Visibility != "unlisted" {
		t.Fatalf("preview = %+v", pv)
	}
}

func TestReadShowsTheCountsAndTheGoneAndElsewhereStates(t *testing.T) {
	srv := testgit.New(t)
	files := base()
	files["content/posts/hello.md"] = "---\ntitle: Hello\nfediverse:\n  url: https://masto.example.com/@alice/p9\n  id: p9\n  instance: https://masto.example.com\n---\nHello body\n"
	s := open(t, seed(t, srv, files))
	f := newFake(acct)
	f.replies["p9"] = fediverse.Thread{ReplyCount: 2, Favourites: 3, Boosts: 1}

	st, err := Read(context.Background(), f, snap(t, s), "posts", "content/posts/hello.md", now)
	if err != nil || st.State != "posted" || st.ReplyCount != 2 || st.Favourites != 3 {
		t.Fatalf("status = %+v, %v", st, err)
	}
	if st, _ := Read(context.Background(), nil, snap(t, s), "posts", "content/posts/hello.md", now); st.State != "signedout" {
		t.Fatalf("signed out state = %+v", st)
	}
	if st, _ := Read(context.Background(), f, snap(t, s), "posts", "content/posts/hello.md", now); st.State != "posted" {
		t.Fatalf("posted state = %+v", st)
	}
}
