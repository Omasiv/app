package api

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/internal/testgit"
	"github.com/webxsid/pressroom/core/schema"
)

const contentConfig = `version: 1
collections:
  - name: posts
    path: content/posts
    filename: "{year}-{month}-{day}-{slug}.md"
    fields:
      - {name: title, type: string}
      - {name: date, type: date}
      - {name: tags, type: list}
      - {name: body, type: markdown}
  - name: pages
    path: content/pages
    format: toml-frontmatter
    fields:
      - {name: title, type: string}
      - {name: date, type: date}
`

// contentFiles is a small site with the shapes ListEntries must handle.
var contentFiles = map[string]string{
	"pressroom.yml":                     contentConfig,
	"content/posts/2026-01-05-hello.md": "---\ntitle: Hello\ndate: 2026-01-05\n# a comment\ntags: [a, b]\n---\n\nHello body.\n",
	"content/posts/crlf.md":             "---\r\ntitle: Windows\r\ndate: 2026-02-01\r\n---\r\n\r\nCRLF body.\r\n",
	"content/posts/trip/index.md":       "---\ntitle: A Trip\ndate: 2025-12-24\n---\nTrip.\n",
	"content/posts/trip/photo.jpg":      "jpg",
	"content/posts/nodate.md":           "---\ntitle: Undated\n---\n",
	"content/posts/plain.md":            "Just text, no frontmatter.\n",
	"content/posts/data.md":             "{\n  \"title\": \"From JSON\",\n  \"date\": \"2026-03-01\"\n}\nJSON body.\n",
	"content/posts/.hidden.md":          "---\ntitle: Hidden\n---\n",
	"content/posts/_draft.md":           "---\ntitle: Underscore\n---\n",
	"content/posts/big.md":              "---\ntitle: Big\nbig: 9007199254740993\n---\n",
	"content/posts/hugo.md":             "+++\ntitle = \"Hugo\"\nmenu.main.weight = 1\n[params]\n  a = 1\n[[resources]]\n  src = \"a.jpg\"\n+++\nBody\n",
	"content/posts/notes.txt":           "not an entry",
	"content/posts/comp.mdx":            "---\ntitle: Comp\n---\n<Widget />\n",
	"content/posts/deep/er/nested.md":   "---\ntitle: Too deep\n---\n",
	"content/pages/about.md":            "+++\ntitle = \"About\"\ndate = 2024-06-01\n+++\nAbout us.\n",
}

// seedFiles creates a remote holding files and returns it and its URL.
func seedFiles(t *testing.T, files map[string]string) (*testgit.Server, string) {
	t.Helper()
	s := testgit.New(t)
	url := s.InitBare("site")
	w := t.TempDir()
	cli(t, w, "clone", url, ".")
	cli(t, w, "config", "core.autocrlf", "false")
	for p, c := range files {
		os.MkdirAll(filepath.Dir(filepath.Join(w, p)), 0o755)
		os.WriteFile(filepath.Join(w, p), []byte(c), 0o644)
	}
	cli(t, w, "add", ".")
	cli(t, w, "commit", "-m", "seed")
	cli(t, w, "push", "origin", "HEAD:main")
	return s, url
}

// contentSite is a Service with the content site added anonymously.
func contentSite(t *testing.T) (*testgit.Server, string, *Service, SiteSummary) {
	t.Helper()
	srv, url := seedFiles(t, contentFiles)
	s := newService(t, t.TempDir())
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatalf("AddSite: %v", err)
	}
	return srv, url, s, site
}

// otherDevice is a second clone of the site, for saving drafts behind the Service's back.
func otherDevice(t *testing.T, url string) *gitsync.Repo {
	t.Helper()
	r, err := gitsync.Clone(
		context.Background(),
		t.TempDir(),
		gitsync.Options{URL: url, Branch: "main", DraftPrefix: draftPrefix, BlobLimit: blobLimit},
	)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestListEntriesFixture(t *testing.T) {
	_, _, s, site := contentSite(t)
	got, err := s.ListEntries(site.ID, "posts")
	if err != nil {
		t.Fatalf("ListEntries: %v", err)
	}
	var rows []string
	for _, e := range got.Entries {
		rows = append(rows, fmt.Sprintf("%s|%s|%s|%s", e.Ref.Path, e.Slug, e.Title, e.Date))
		if e.Ref.Collection != "posts" || e.HasDraft || e.DraftOnly {
			t.Errorf("row %+v", e)
		}
	}
	want := []string{
		"content/posts/data.md|data|From JSON|2026-03-01",
		"content/posts/crlf.md|crlf|Windows|2026-02-01",
		"content/posts/2026-01-05-hello.md|hello|Hello|2026-01-05",
		"content/posts/trip/index.md|trip|A Trip|2025-12-24",
		"content/posts/big.md|big|Big|",
		"content/posts/comp.mdx|comp|Comp|",
		"content/posts/hugo.md|hugo|Hugo|",
		"content/posts/plain.md|plain|plain|",
		"content/posts/nodate.md|nodate|Undated|",
	}
	if strings.Join(rows, "\n") != strings.Join(want, "\n") {
		t.Fatalf("entries:\n%s\nwant:\n%s", strings.Join(rows, "\n"), strings.Join(want, "\n"))
	}
	if got.Truncated || got.Rev == "" {
		t.Errorf("Truncated %v, Rev %q", got.Truncated, got.Rev)
	}
	pages, err := s.ListEntries(site.ID, "pages")
	if err != nil || len(pages.Entries) != 1 || pages.Entries[0].Title != "About" ||
		pages.Entries[0].Date != "2024-06-01" {
		t.Fatalf("pages = %+v, %v", pages, err)
	}
}

func TestListEntriesUnknown(t *testing.T) {
	_, _, s, site := contentSite(t)
	if _, err := s.ListEntries(site.ID, "nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown collection = %v, want ErrNotFound", err)
	}
	if _, err := s.ListEntries("nope", "posts"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown site = %v, want ErrNotFound", err)
	}
}

// countingFS counts opened entry files.
type countingFS struct {
	fs.FS
	n atomic.Int64
}

func (c *countingFS) Open(name string) (fs.File, error) {
	if strings.HasSuffix(name, ".md") {
		c.n.Add(1)
	}
	return c.FS.Open(name)
}

func TestListEntriesTruncated(t *testing.T) { // Review Focus 4
	m := fstest.MapFS{}
	for i := range 20000 {
		m[fmt.Sprintf("posts/p%05d.md", i)] = &fstest.MapFile{Data: []byte("---\ntitle: x\n---\n")}
	}
	site := &countingFS{FS: m}
	got, err := listEntries(site, schema.Collection{Name: "posts", Path: "posts"}, nil, maxEntries)
	if err != nil || len(got.Entries) != maxEntries || !got.Truncated {
		t.Fatalf("= %d entries, truncated %v, %v", len(got.Entries), got.Truncated, err)
	}
	if n := site.n.Load(); n > maxEntries {
		t.Fatalf("%d entry files opened, want at most %d", n, maxEntries)
	}
	// The last names are kept: for dated files, the newest.
	kept := map[string]bool{}
	for _, e := range got.Entries {
		kept[e.Ref.Path] = true
	}
	if !kept["posts/p19999.md"] || kept["posts/p00000.md"] {
		t.Fatal("truncation kept the first names, want the last")
	}
	// Exactly limit entries plus a non-entry file is not truncated.
	small := fstest.MapFS{"posts/a.md": {}, "posts/b.md": {}, "posts/c.jpg": {}}
	if got, _ := listEntries(small, schema.Collection{Name: "posts", Path: "posts"}, nil, 2); got.Truncated ||
		len(got.Entries) != 2 {
		t.Fatalf(
			"2 entries and an image at limit 2 = %d, truncated %v",
			len(got.Entries),
			got.Truncated,
		)
	}
}

func TestGetEntryMainAndDraft(t *testing.T) {
	_, url, s, site := contentSite(t)
	ref := EntryRef{Collection: "posts", Path: "content/posts/2026-01-05-hello.md"}
	e, err := s.GetEntry(site.ID, ref)
	if err != nil {
		t.Fatalf("GetEntry: %v", err)
	}
	list, _ := s.ListEntries(site.ID, "posts")
	if e.Source != "main" || e.Base != list.Rev || e.Slug != "hello" ||
		e.Fields["title"] != "Hello" ||
		e.Body != "\nHello body.\n" ||
		strings.Join(e.Keys, ",") != "title,date,tags" ||
		e.Format != schema.YAMLFrontmatter ||
		e.ReadOnly {
		t.Fatalf("from main = %+v", e)
	}

	// Another device saves a draft of it, and a new entry; this device syncs.
	other := otherDevice(t, url)
	if _, err := savePushed(other, context.Background(), "posts/hello", gitsync.Change{Message: "draft", Files: map[string][]byte{
		ref.Path: []byte("---\ntitle: Hello again\n---\nDraft body.\n"),
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := savePushed(other, context.Background(), "posts/new-one", gitsync.Change{Message: "draft", Files: map[string][]byte{
		"content/posts/new-one.md": []byte("---\ntitle: Brand new\ndate: 2027-01-01\n---\n"),
	}}); err != nil {
		t.Fatal(err)
	}
	// A draft that adds a file and then removes it again lists nothing for it.
	gone, err := savePushed(
		other,
		context.Background(),
		"posts/gone",
		gitsync.Change{Message: "draft", Files: map[string][]byte{
			"content/posts/gone.md": []byte("---\ntitle: Gone\n---\n"),
		}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := savePushed(other, context.Background(), "posts/gone", gitsync.Change{Base: gone, Message: "draft", Files: map[string][]byte{
		"content/posts/gone.md": nil,
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Sync(context.Background(), site.ID); err != nil {
		t.Fatal(err)
	}
	e, err = s.GetEntry(site.ID, ref)
	if err != nil || e.Source != "draft" || e.Fields["title"] != "Hello again" ||
		e.Base == list.Rev {
		t.Fatalf("from draft = %+v, %v", e, err)
	}
	list, _ = s.ListEntries(site.ID, "posts")
	first := list.Entries[0]
	if first.Ref.Path != "content/posts/new-one.md" || !first.DraftOnly || !first.HasDraft ||
		first.Title != "Brand new" {
		t.Fatalf("first entry = %+v, want the draft-only new entry", first)
	}
	seen, draftOnly := map[string]bool{}, 0
	for _, x := range list.Entries {
		if seen[x.Ref.Path] {
			t.Errorf("%s listed twice", x.Ref.Path)
		}
		seen[x.Ref.Path] = true
		if x.DraftOnly {
			draftOnly++
		}
		if x.Ref.Path == ref.Path && (!x.HasDraft || x.DraftOnly) {
			t.Errorf("%s = %+v, want HasDraft and not DraftOnly", ref.Path, x)
		}
	}
	if draftOnly != 1 || seen["content/posts/gone.md"] {
		t.Errorf(
			"%d draft-only entries (gone.md listed: %v), want only new-one.md",
			draftOnly,
			seen["content/posts/gone.md"],
		)
	}
	if e, err := s.GetEntry(site.ID, EntryRef{Collection: "posts", Path: "content/posts/new-one.md"}); err != nil ||
		e.Source != "draft" {
		t.Fatalf("draft-only entry = %+v, %v", e, err)
	}
}

func TestGetEntryFormats(t *testing.T) {
	_, _, s, site := contentSite(t)
	page, err := s.GetEntry(site.ID, EntryRef{Collection: "pages", Path: "content/pages/about.md"})
	if err != nil || page.Format != schema.TOMLFrontmatter || page.Fields["date"] != "2024-06-01" ||
		page.ReadOnly {
		t.Fatalf("TOML = %+v, %v", page, err)
	}
	js, err := s.GetEntry(site.ID, EntryRef{Collection: "posts", Path: "content/posts/data.md"})
	if err != nil || js.Format != schema.JSONFrontmatter || !js.ReadOnly ||
		js.Fields["title"] != "From JSON" {
		t.Fatalf("JSON = %+v, %v", js, err)
	}
	if mdx, err := s.GetEntry(site.ID, EntryRef{Collection: "posts", Path: "content/posts/comp.mdx"}); err != nil ||
		!mdx.ReadOnly {
		t.Fatalf("MDX = %+v, %v; want read-only", mdx, err)
	}
	plain, err := s.GetEntry(site.ID, EntryRef{Collection: "posts", Path: "content/posts/plain.md"})
	if err != nil || plain.Body != "Just text, no frontmatter.\n" || len(plain.Keys) != 0 ||
		plain.Keys == nil ||
		plain.Format != schema.YAMLFrontmatter {
		t.Fatalf("no frontmatter = %+v, %v", plain, err)
	}
	for _, bad := range []EntryRef{
		{Collection: "posts", Path: "content/posts/missing.md"},
		{Collection: "posts", Path: "content/posts/../../pressroom.yml"},
		{Collection: "posts", Path: "content/pages/about.md"},
		{Collection: "nope", Path: "content/posts/plain.md"},
	} {
		if _, err := s.GetEntry(site.ID, bad); !errors.Is(err, ErrNotFound) {
			t.Errorf("GetEntry(%+v) = %v, want ErrNotFound", bad, err)
		}
	}
}

func TestContentNoNetwork(t *testing.T) {
	srv, _, s, site := contentSite(t)
	before := srv.Requests()
	if _, err := s.ListEntries(site.ID, "posts"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetEntry(site.ID, EntryRef{Collection: "posts", Path: "content/posts/crlf.md"}); err != nil {
		t.Fatal(err)
	}
	if n := srv.Requests() - before; n != 0 {
		t.Fatalf("%d network requests while reading content", n)
	}
}

// savePushed is a save from another device that has reached the host: it
// commits locally and pushes. ctx and the arguments are those of SaveDraft.
func savePushed(
	r *gitsync.Repo,
	ctx context.Context,
	name string,
	ch gitsync.Change,
) (string, error) {
	rev, err := r.SaveDraft(ctx, name, ch)
	if err != nil {
		return "", err
	}
	if _, err := r.PushDrafts(ctx); err != nil {
		return "", err
	}
	return rev, nil
}

// While a sync holds the site's lock over the network, a list the device has read answers at once.
func TestListEntriesAnswersWhileTheSiteIsBusy(t *testing.T) {
	_, _, s, site := contentSite(t)
	first, err := s.ListEntries(site.ID, "posts")
	if err != nil {
		t.Fatal(err)
	}
	sr, err := s.openRepo(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	sr.mu.Lock() // a sync in progress
	done := make(chan EntryList, 1)
	go func() {
		l, _ := s.ListEntries(site.ID, "posts")
		done <- l
	}()
	select {
	case l := <-done:
		if l.Rev != first.Rev || len(l.Entries) != len(first.Entries) {
			t.Fatalf("busy list = %+v", l)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("ListEntries waited for the busy site")
	}
	sr.mu.Unlock()
}
