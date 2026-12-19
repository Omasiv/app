package devto

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
)

var author = repo.Signature{Name: "Test", Email: "test@example.invalid", When: time.Unix(1700000000, 0)}

const blogYAML = `version: 1
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    url: /blog/{slug}/
    fields:
      - {name: title, type: string}
      - {name: body, type: markdown}
`

var seeds atomic.Int64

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

func plain() map[string]string {
	return map[string]string{
		"omasiv.yml":             blogYAML,
		"content/posts/hello.md": "---\ntitle: Hello\n---\nHello body\n",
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

func input() Input {
	return Input{Account: "alice", URL: "https://example.com/",
		Collections: map[string]schema.DevtoCollection{"posts": {Post: schema.DevtoPostExplicit, URL: "/blog/{slug}/", Tags: true}}}
}

func TestSaveWritesTheSettingsOnceAndNotAgainWhenUnchanged(t *testing.T) {
	srv := testgit.New(t)
	url := seed(t, srv, plain())
	s := open(t, url)
	saved, err := Save(context.Background(), Target{Site: s}, snap(t, s), input(), author)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if saved.Account != "alice" || saved.Key != schema.DefaultDevtoKey || saved.URL != "https://example.com" {
		t.Fatalf("saved = %+v", saved)
	}
	st, err := SiteStatus(snap(t, s))
	if err != nil || !st.On || st.Settings.Account != "alice" {
		t.Fatalf("status after save = %+v, %v", st, err)
	}

	s = open(t, url)
	before := snap(t, s).Rev
	if _, err := Save(context.Background(), Target{Site: s}, snap(t, s), input(), author); err != nil {
		t.Fatal(err)
	}
	if snap(t, s).Rev != before {
		t.Fatal("an unchanged save committed")
	}
}

func TestSaveKeepsTheAccountOnALaterSaveAndTakesAnAtSign(t *testing.T) {
	srv := testgit.New(t)
	url := seed(t, srv, plain())
	s := open(t, url)
	if _, err := Save(context.Background(), Target{Site: s}, snap(t, s), input(), author); err != nil {
		t.Fatal(err)
	}
	s = open(t, url)
	got, err := Save(context.Background(), Target{Site: s}, snap(t, s), Input{Account: "@bob"}, author)
	if err != nil || got.Account != "bob" || got.URL != "https://example.com" {
		t.Fatalf("a later save = %+v, %v", got, err)
	}
}

func TestSaveRefusesBadInputs(t *testing.T) {
	srv := testgit.New(t)
	ctx := context.Background()
	cases := map[string]func(*Input){
		"no account": func(i *Input) { i.Account = "" },
		"http site":  func(i *Input) { i.URL = "http://example.com" },
		"unknown collection": func(i *Input) {
			i.Collections = map[string]schema.DevtoCollection{"nope": {Post: schema.DevtoPostExplicit}}
		},
		"bad key": func(i *Input) { i.Key = "1 bad" },
	}
	for name, mut := range cases {
		t.Run(name, func(t *testing.T) {
			s := open(t, seed(t, srv, plain()))
			in := input()
			mut(&in)
			if _, err := Save(ctx, Target{Site: s}, snap(t, s), in, author); err == nil {
				t.Fatalf("%s was saved", name)
			}
		})
	}
}

func TestSaveRefusesAKeyAnotherFeatureOwns(t *testing.T) {
	srv := testgit.New(t)
	files := plain()
	files[schema.MicropubFile] = "endpoint: https://blog.example.net/micropub\nurl: https://example.com\ncollections:\n  posts: {post: explicit, url: \"/blog/{slug}/\"}\n"
	s := open(t, seed(t, srv, files))
	in := input()
	in.Key = schema.DefaultMicropubKey
	if _, err := Save(context.Background(), Target{Site: s}, snap(t, s), in, author); err == nil || !strings.Contains(err.Error(), "already the micropub key") {
		t.Fatalf("a clashing key = %v", err)
	}
}

func TestTheKeyIsFixedOnceOn(t *testing.T) {
	srv := testgit.New(t)
	url := seed(t, srv, plain())
	s := open(t, url)
	if _, err := Save(context.Background(), Target{Site: s}, snap(t, s), input(), author); err != nil {
		t.Fatal(err)
	}
	s = open(t, url)
	in := input()
	in.Key = "other"
	if _, err := Save(context.Background(), Target{Site: s}, snap(t, s), in, author); err == nil || !strings.Contains(err.Error(), "can't be changed") {
		t.Fatalf("a key change = %v", err)
	}
}

func TestDisableRemovesTheFileAndAnInvalidOneCanBeTurnedOff(t *testing.T) {
	srv := testgit.New(t)
	files := plain()
	files[schema.DevtoFile] = "account: [unclosed\n"
	url := seed(t, srv, files)
	s := open(t, url)
	st, err := SiteStatus(snap(t, s))
	if err != nil || st.On || st.Problem == "" {
		t.Fatalf("an invalid file should be reported, not loaded: %+v, %v", st, err)
	}
	if err := Disable(context.Background(), Target{Site: s}, snap(t, s), author); err != nil {
		t.Fatalf("Disable of an invalid file: %v", err)
	}
	s = open(t, url)
	if err := Disable(context.Background(), Target{Site: s}, snap(t, s), author); err == nil {
		t.Fatal("a second disable should say the site is off")
	}
}

func TestSuggestionKeepsTheCollectionsOff(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, plain()))
	st, err := SiteStatus(snap(t, s))
	if err != nil {
		t.Fatal(err)
	}
	c := st.Suggestion.Collections["posts"]
	if st.On || c.Post != schema.DevtoPostOff || c.URL != "/posts/{slug}/" {
		t.Fatalf("status = %+v", st)
	}
}
