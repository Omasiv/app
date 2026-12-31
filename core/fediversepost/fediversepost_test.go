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
	"regexp"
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
	own    []fediverse.OwnPost
	acct   string
	posts  map[string]fediverse.Post // by idempotency key
	media  []string
	lastIn fediverse.PostInput
	posted int
}

func newFake(account string) *fake {
	return &fake{acct: account, posts: map[string]fediverse.Post{}}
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

func (f *fake) Statuses(context.Context, string, url.Values, any) error { return nil }
func (f *fake) Status(context.Context, string, any) error               { return nil }
func (f *fake) Context(context.Context, string, any) error              { return nil }
func (f *fake) Favourite(context.Context, string, bool) error           { return nil }
func (f *fake) Reply(context.Context, fediverse.ReplyInput, any) error  { return nil }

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

// A server gives its own accounts without its name: "alice", where the settings can say "alice@masto.example.com".
func TestAnAccountIsTheSameWithAndWithoutItsServer(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, base()))
	name, _, _ := strings.Cut(acct, "@")
	target := Target{Site: s, Provider: newFake(name)}
	if _, err := Find(context.Background(), target, snap(t, s), "posts", "content/posts/hello.md", now); err != nil {
		t.Fatalf("Find: %v", err)
	}
	if _, err := Post(context.Background(), target, snap(t, s), "posts", "content/posts/hello.md", input(), author, now); err != nil {
		t.Fatalf("Post: %v", err)
	}
	other := Target{Site: s, Provider: newFake("bob")}
	if _, err := Find(context.Background(), other, snap(t, s), "posts", "content/posts/hello.md", now); !errors.Is(err, ErrWrongAccount) {
		t.Fatalf("another account: %v, want ErrWrongAccount", err)
	}
}

func TestSuggestLeavesThePicturesAltTextOut(t *testing.T) {
	srv := testgit.New(t)
	files := base()
	files["content/posts/pics.md"] = "---\ntitle: Pics\n---\nOut today.\n\n![screenshot 2026 12 30](/images/screenshot-2026-12-30.png)\n"
	for p, c := range files {
		if strings.HasSuffix(p, "fediverse.yml") {
			files[p] = regexp.MustCompile(`template: .*`).ReplaceAllString(c, `template: "{body}"`)
		}
	}
	pv, err := Suggest(context.Background(), nil, snap(t, open(t, seed(t, srv, files))), "posts", "content/posts/pics.md", now)
	if err != nil {
		t.Fatal(err)
	}
	if pv.Text != "Out today." {
		t.Fatalf("text = %q", pv.Text)
	}
}

func TestPicturesGoWithoutText(t *testing.T) {
	srv := testgit.New(t)
	files := base()
	files["content/posts/pics.md"] = "---\ntitle: Pics\n---\n![A view](view.png)\n"
	files["content/posts/gone.md"] = "---\ntitle: Gone\n---\n![Gone](gone.png)\n"
	files["content/posts/view.png"] = string(png)
	s := open(t, seed(t, srv, files))
	f := newFake(acct)
	target := Target{Site: s, Provider: f}
	if _, err := Send(context.Background(), target, snap(t, s), "posts", "content/posts/pics.md", Input{}, now); err != nil {
		t.Fatalf("a picture alone: %v", err)
	}
	if f.lastIn.Text != "" || len(f.lastIn.MediaIDs) != 1 {
		t.Fatalf("sent = %+v", f.lastIn)
	}
	for name, in := range map[string]Input{"content/posts/gone.md": {}, "content/posts/pics.md": {NoImages: true}} {
		if _, err := Send(context.Background(), target, snap(t, s), "posts", name, in, now); err == nil {
			t.Fatalf("%s: a post with no text and no picture was made", name)
		}
	}
	if f.posted != 1 {
		t.Fatalf("posts = %d", f.posted)
	}
}
