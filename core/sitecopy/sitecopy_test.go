package sitecopy

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/site"
	"github.com/go-git/go-git/v5/plumbing"
)

var author = repo.Signature{Name: "Test", Email: "t@example.com", When: time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)}
var at = time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)

var seeds struct {
	sync.Mutex
	n int
}

const sourceConfig = `version: 1
media:
  - {name: default, input: static/images, output: /images}
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    url: /blog/{slug}/
    fields:
      - {name: title, type: string}
      - {name: tags, type: list, of: string}
      - {name: description, type: string}
      - {name: cover, type: image}
      - {name: gallery, type: list, of: image}
      - {name: mood, type: select, options: [calm, wild]}
      - {name: rating, type: number}
      - {name: slug, type: string}
      - {name: series, type: relation, to: posts}
      - {name: seo, type: object, fields: [{name: title, type: string}]}
      - {name: body, type: markdown}
`

const destConfig = `version: 1
media:
  - {name: default, input: public/img, output: /img}
collections:
  - name: notes
    path: content/notes
    filename: "{slug}.md"
    fields:
      - {name: title, type: string}
      - {name: tags, type: list, of: string}
      - {name: summary, type: string}
      - {name: cover, type: image, label: Cover picture}
      - {name: gallery, type: list, of: image}
      - {name: mood, type: select, options: [calm]}
      - {name: rating, type: string}
      - {name: slug, type: string}
      - {name: series, type: relation, to: notes}
      - {name: seo, type: object, fields: [{name: title, type: string}]}
      - {name: body, type: markdown}
`

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func openSite(t *testing.T, files map[string][]byte) *site.Site {
	t.Helper()
	seeds.Lock()
	seeds.n++
	name := fmt.Sprintf("sitecopy-%d", seeds.n)
	seeds.Unlock()
	url := testgit.New(t).InitBare(name)
	src := t.TempDir()
	gitIn(t, src, "init", "-q", "-b", "main")
	for p, c := range files {
		full := filepath.Join(src, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, c, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, src, "add", "-A")
	gitIn(t, src, "commit", "-q", "-m", "seed")
	gitIn(t, src, "push", "-q", url, "main")
	r, err := repo.Clone(context.Background(), url, filepath.Join(t.TempDir(), "clone.git"), repo.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s, err := site.New(r, site.Config{Branch: "main", Prefix: "omasiv"})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func snapOf(t *testing.T, s *site.Site) content.Snapshot {
	t.Helper()
	snap, err := content.Current(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

const post = "---\ntitle: Hello\ntags: [go, tools]\ndescription: A greeting\n---\nSome **text**.\n"

const postPath = "content/posts/hello.md"

// pair is a source site with one post and the files given, and a destination site with one note collection.
func pair(t *testing.T, postBody string, files map[string]string) (src, dst *site.Site) {
	t.Helper()
	all := map[string][]byte{"omasiv.yml": []byte(sourceConfig), postPath: []byte(postBody)}
	for p, data := range files {
		all[p] = []byte(data)
	}
	return openSite(t, all), openSite(t, map[string][]byte{"omasiv.yml": []byte(destConfig)})
}

func request(t *testing.T, src, dst *site.Site) Request {
	t.Helper()
	return Request{
		Source: snapOf(t, src), SourceCollection: "posts", SourcePath: postPath, SourceURL: "https://example.com",
		Destination: snapOf(t, dst), DestinationCollection: "notes",
	}
}

func prepare(t *testing.T, r Request) Plan {
	t.Helper()
	p, err := Prepare(r)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// copyOf makes the copy and reads it back, with the files in its draft.
func copyOf(t *testing.T, dst *site.Site, r Request) (content.Entry, site.View) {
	t.Helper()
	p := prepare(t, r)
	if p.Blocked() {
		t.Fatalf("blocked: %+v", p.Blockers)
	}
	saved, err := Create(dst, r, p.Revs, "", author, at)
	if err != nil {
		t.Fatal(err)
	}
	after := snapOf(t, dst)
	c, err := content.FindCollection(after.Main, "notes")
	if err != nil {
		t.Fatal(err)
	}
	e, err := content.Open(after, c, saved.Path)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Drafts) != 1 || after.Rev != r.Destination.Rev {
		t.Fatalf("drafts = %d, publish branch moved = %v", len(after.Drafts), after.Rev != r.Destination.Rev)
	}
	return e, after.Drafts[0]
}

func codes(notes []Note) string {
	var out []string
	for _, n := range notes {
		out = append(out, n.Field+":"+n.Code)
	}
	return strings.Join(out, " ")
}

func TestAPlainPostIsReviewedAndCopied(t *testing.T) {
	src, dst := pair(t, post, nil)
	r := request(t, src, dst)
	p := prepare(t, r)
	if strings.Join(p.Fields, " ") != "Title Tags" || !p.HasText || codes(p.LeftOut) != "description:noField" || p.Slug != "hello" {
		t.Fatalf("plan = %+v", p)
	}
	if after := snapOf(t, dst); after.Rev != r.Destination.Rev || len(after.Drafts) != 0 {
		t.Fatal("a review wrote to the destination")
	}
	e, d := copyOf(t, dst, r)
	if d.Name != "notes/hello" || e.Fields["title"] != "Hello" || e.Fields["summary"] != nil || !strings.Contains(e.Body, "Some **text**.") {
		t.Fatalf("copy = %+v body=%q draft %q", e.Fields, e.Body, d.Name)
	}
	if after := snapOf(t, src); after.Rev != r.Source.Rev || len(after.Drafts) != 0 {
		t.Fatal("the copy changed the source")
	}
}

func TestFieldsThatDoNotFitAreLeftOutWithTheReason(t *testing.T) {
	src, dst := pair(t, "---\ntitle: Hello\nmood: wild\nrating: 4\nslug: mine\nseries: content/posts/other.md\nseo: {title: X}\nodd: 1\ncover: ''\n---\nText.\n", nil)
	got := codes(prepare(t, request(t, src, dst)).LeftOut)
	if want := "mood:noOption rating:otherType slug:ownAddress series:relation seo:nested odd:noField"; got != want {
		t.Fatalf("left out = %q, want %q", got, want)
	}
}

func TestPicturesGoAlongInTheSameDraft(t *testing.T) {
	body := "---\ntitle: Hello\ncover: /images/cat.png\ngallery: [/images/cat.png, /images/sub/dog.jpg]\n---\n" +
		"![cat](/images/cat.png \"A cat\") ![dog](</images/sub/dog.jpg>) <img src=\"/images/cat.png\">\n\n" +
		"[paper](/images/paper.pdf) ![far](https://cdn.example.org/x.png)\n\n`![code](/images/cat.png)`\n"
	src, dst := pair(t, body, map[string]string{
		"static/images/cat.png": "CAT", "static/images/sub/dog.jpg": "DOG", "static/images/paper.pdf": "PDF",
	})
	if _, err := dst.CommitPublished(context.Background(), plumbing.NewHash(snapOf(t, dst).Rev),
		[]repo.Change{{Path: "public/img/cat.png", Content: []byte("ANOTHER CAT")}}, "Add cat", author); err != nil {
		t.Fatal(err)
	}
	r := request(t, src, dst)
	if p := prepare(t, r); p.Pictures != 2 || p.Files != 1 || p.Folder != "public/img" || p.Linked != 0 || p.Fields[1] != "Cover picture" {
		t.Fatalf("plan = %+v", p)
	}
	e, d := copyOf(t, dst, r)
	if e.Fields["cover"] != "/img/cat-2.png" || fmt.Sprint(e.Fields["gallery"]) != "[/img/cat-2.png /img/dog.jpg]" {
		t.Fatalf("fields = %+v", e.Fields)
	}
	want := "![cat](/img/cat-2.png \"A cat\") ![dog](</img/dog.jpg>) <img src=\"/img/cat-2.png\">\n\n" +
		"[paper](/img/paper.pdf) ![far](https://cdn.example.org/x.png)\n\n`![code](/images/cat.png)`\n"
	if e.Body != want {
		t.Fatalf("body = %q\nwant   %q", e.Body, want)
	}
	if data, err := fs.ReadFile(d.FS, "public/img/cat-2.png"); err != nil || string(data) != "CAT" {
		t.Fatalf("copied picture = %q, %v", data, err)
	}
}

func TestPicturesStayWhenTheOtherSiteHasNoFolder(t *testing.T) {
	src, _ := pair(t, "---\ntitle: Hello\n---\n![cat](/images/cat.png)\n", map[string]string{"static/images/cat.png": "CAT"})
	dst := openSite(t, map[string][]byte{"omasiv.yml": []byte(destConfig[:strings.Index(destConfig, "media:")] + destConfig[strings.Index(destConfig, "collections:"):])})
	r := request(t, src, dst)
	if p := prepare(t, r); p.Linked != 1 || p.Pictures != 0 {
		t.Fatalf("plan = %+v", p)
	}
	if e, _ := copyOf(t, dst, r); e.Body != "![cat](https://example.com/images/cat.png)\n" {
		t.Fatalf("body = %q", e.Body)
	}
	r.SourceURL = ""
	if p := prepare(t, r); codes(p.Blockers) != "body:address" {
		t.Fatalf("with no live address: %+v", p.Blockers)
	}
}

func TestLinksBecomeFullAddresses(t *testing.T) {
	src, dst := pair(t, "---\ntitle: Hello\n---\n[a](/about/?x=1#y) [b](../other/) [c](other.md#part) [d](#here) [e](mailto:a@b.c)\n\n[ref]: /blog/other/\n", map[string]string{
		"content/posts/other.md": "---\ntitle: Other\n---\nX.\n",
	})
	r := request(t, src, dst)
	if p := prepare(t, r); p.Links != 4 {
		t.Fatalf("plan = %+v", p)
	}
	e, _ := copyOf(t, dst, r)
	want := "[a](https://example.com/about/?x=1#y) [b](https://example.com/blog/other/) [c](https://example.com/blog/other/#part) [d](#here) [e](mailto:a@b.c)\n\n[ref]: https://example.com/blog/other/\n"
	if e.Body != want {
		t.Fatalf("body = %q\nwant   %q", e.Body, want)
	}
}

func TestWhatCannotBeResolvedBlocksTheCopy(t *testing.T) {
	src, dst := pair(t, "---\ntitle: Hello\n---\n![gone](gone.png) ![gone](/images/gone.png) [no](missing.md)\n", nil)
	r := request(t, src, dst)
	p := prepare(t, r)
	if codes(p.Blockers) != "body:missing body:missing body:missing" || p.Blockers[0].Detail != "gone.png" {
		t.Fatalf("blockers = %+v", p.Blockers)
	}
	if _, err := Create(dst, r, p.Revs, "", author, at); !errors.Is(err, repo.ErrInvalid) {
		t.Fatalf("err = %v, want ErrInvalid", err)
	}
	if len(snapOf(t, dst).Drafts) != 0 {
		t.Fatal("a blocked copy wrote a draft")
	}
}

func TestADraftIsCopiedWithThePictureOnlyItHas(t *testing.T) {
	src, dst := pair(t, post, nil)
	if _, err := src.Save("posts/hello", []repo.Change{
		{Path: postPath, Content: []byte("---\ntitle: Newer\n---\n![new](/images/new.png)\n")},
		{Path: "static/images/new.png", Content: []byte("NEW")},
	}, author); err != nil {
		t.Fatal(err)
	}
	e, d := copyOf(t, dst, request(t, src, dst))
	if e.Fields["title"] != "Newer" || e.Body != "![new](/img/new.png)\n" {
		t.Fatalf("copy = %+v %q", e.Fields, e.Body)
	}
	if data, _ := fs.ReadFile(d.FS, "public/img/new.png"); string(data) != "NEW" {
		t.Fatalf("picture = %q", data)
	}
}

func TestTemplateTagsGoAlongAndAreReported(t *testing.T) {
	src, dst := pair(t, "---\ntitle: Hello\n---\n{{< figure src=\"/images/a.png\" >}} [x]({{ site.url }}/a)\n", nil)
	if p := prepare(t, request(t, src, dst)); !p.SiteMarkup || p.Blocked() {
		t.Fatalf("plan = %+v", p)
	}
}

func TestCreateRefusesAMovedSiteAndATakenSlug(t *testing.T) {
	src, dst := pair(t, post, nil)
	p := prepare(t, request(t, src, dst))
	if _, err := dst.CommitPublished(context.Background(), plumbing.NewHash(p.Revs.Destination), []repo.Change{
		{Path: "content/notes/hello.md", Content: []byte("---\ntitle: Taken\n---\nX.\n")},
	}, "Publish hello", author); err != nil {
		t.Fatal(err)
	}
	r := request(t, src, dst)
	if _, err := Create(dst, r, p.Revs, "", author, at); !errors.Is(err, repo.ErrStale) {
		t.Fatalf("moved destination: err = %v, want ErrStale", err)
	}
	var conflict *content.ConflictError
	if _, err := Create(dst, r, prepare(t, r).Revs, "", author, at); !errors.As(err, &conflict) {
		t.Fatalf("taken slug: err = %v, want a content conflict", err)
	}
	if len(snapOf(t, dst).Drafts) != 0 {
		t.Fatal("a refused copy wrote a draft")
	}
}
