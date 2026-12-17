package content

import (
	"errors"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

const blogConfig = `version: 1
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    url: /blog/{slug}/
    fields:
      - {name: title, type: string}
      - {name: date, type: date}
      - {name: tags, type: list, of: string}
      - {name: draft, type: boolean}
      - {name: author, type: object, fields: [{name: name, type: string}]}
      - {name: body, type: markdown}
`

func blogSite() fstest.MapFS {
	return fstest.MapFS{
		"omasiv.yml":                      {Data: []byte(blogConfig)},
		"content/posts/2026-01-05-old.md": {Data: []byte("---\ntitle: Old post\ndate: 2026-01-05\ntags: [go, swift]\n---\nOne two three\n")},
		"content/posts/2026-03-01-new.md": {Data: []byte("---\ntitle: New post\ndate: 2026-03-01\ndraft: true\nauthor: {name: Ada}\n---\nbody\n")},
		"content/posts/no-date.md":        {Data: []byte("---\ntitle: Undated\n---\n")},
		"content/posts/broken.md":         {Data: []byte("---\ntitle: [unclosed\n---\n")},
		"content/posts/trip/index.md":     {Data: []byte("---\ntitle: Trip\ndate: 2026-02-01\n---\n")},
		"content/posts/_draft.md":         {Data: []byte("---\ntitle: Hidden\n---\n")},
		"content/posts/notes.txt":         {Data: []byte("not an entry")},
		"content/posts/.hidden.md":        {Data: []byte("---\ntitle: Hidden\n---\n")},
	}
}

func mustCollection(t *testing.T, site fs.FS) schema.Collection {
	t.Helper()
	c, err := FindCollection(site, "posts")
	if err != nil {
		t.Fatalf("FindCollection: %v", err)
	}
	return c
}

func TestEntriesListsNewestFirstAndSkipsNonEntries(t *testing.T) {
	site := blogSite()
	list, err := Entries(Snapshot{Main: site}, mustCollection(t, site), 0)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range list.Entries {
		got = append(got, e.Ref.Path)
	}
	// Dated entries newest first; undated ones after, by title. Drafts-by-underscore, dotfiles and
	// non-Markdown files are not entries.
	want := []string{
		"content/posts/2026-03-01-new.md",
		"content/posts/trip/index.md",
		"content/posts/2026-01-05-old.md",
		"content/posts/broken.md",
		"content/posts/no-date.md",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("paths = %v\nwant    %v", got, want)
	}
	if list.Truncated {
		t.Fatal("a short folder reported truncation")
	}
}

func TestEntriesSummaryFields(t *testing.T) {
	site := blogSite()
	list, err := Entries(Snapshot{Main: site}, mustCollection(t, site), 0)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]Summary{}
	for _, e := range list.Entries {
		by[e.Ref.Path] = e
	}
	old := by["content/posts/2026-01-05-old.md"]
	if old.Title != "Old post" || old.Date != "2026-01-05" || old.Words != 3 || old.Slug != "old" {
		t.Fatalf("old = %+v", old)
	}
	if !reflect.DeepEqual(old.Fields["tags"], []any{"go", "swift"}) {
		t.Fatalf("tags = %#v", old.Fields["tags"])
	}
	if old.Ref.Collection != "posts" {
		t.Fatalf("collection = %q", old.Ref.Collection)
	}
	newer := by["content/posts/2026-03-01-new.md"]
	if _, has := newer.Fields["author"]; has {
		t.Fatal("an object field is not listed")
	}
	if newer.Fields["draft"] != true {
		t.Fatalf("boolean field = %v", newer.Fields["draft"])
	}
	broken := by["content/posts/broken.md"]
	if broken.Title != "broken" {
		t.Fatalf("an unreadable file is listed by its slug, got %q", broken.Title)
	}
	trip := by["content/posts/trip/index.md"]
	if trip.Slug != "trip" || trip.Title != "Trip" {
		t.Fatalf("bundle = %+v", trip)
	}
}

func TestEntriesLimitKeepsTheNewest(t *testing.T) {
	site := fstest.MapFS{
		"omasiv.yml": {Data: []byte(blogConfig)},
	}
	for _, n := range []string{"2026-01-01-a", "2026-01-02-b", "2026-01-03-c", "2026-01-04-d"} {
		site["content/posts/"+n+".md"] = &fstest.MapFile{Data: []byte("---\ntitle: " + n + "\n---\n")}
	}
	list, err := Entries(Snapshot{Main: site}, mustCollection(t, site), 2)
	if err != nil {
		t.Fatal(err)
	}
	if !list.Truncated || len(list.Entries) != 2 {
		t.Fatalf("truncated=%t, %d entries", list.Truncated, len(list.Entries))
	}
	// Without dates the rows sort by title: the two newest names, c and d, are the ones kept.
	if list.Entries[0].Slug != "c" || list.Entries[1].Slug != "d" {
		t.Fatalf("kept %q, %q; want c and d", list.Entries[0].Slug, list.Entries[1].Slug)
	}
}

func TestEntriesMissingFolderIsEmpty(t *testing.T) {
	site := fstest.MapFS{"omasiv.yml": {Data: []byte(blogConfig)}}
	list, err := Entries(Snapshot{Main: site}, mustCollection(t, fstest.MapFS{"omasiv.yml": {Data: []byte(blogConfig)}}), 0)
	if err != nil || list.Entries == nil || len(list.Entries) != 0 {
		t.Fatalf("missing folder = %+v, %v", list, err)
	}
}

func TestOpenReadsAnEntry(t *testing.T) {
	site := blogSite()
	c := mustCollection(t, site)
	e, err := Open(Snapshot{Main: site}, c, "content/posts/2026-03-01-new.md")
	if err != nil {
		t.Fatal(err)
	}
	if e.Fields["title"] != "New post" || e.Body != "body\n" || e.Slug != "new" {
		t.Fatalf("entry = %+v", e)
	}
	if !reflect.DeepEqual(e.Keys, []string{"title", "date", "draft", "author"}) {
		t.Fatalf("keys in file order = %v", e.Keys)
	}
	if e.Format != schema.YAMLFrontmatter || e.ReadOnly {
		t.Fatalf("format %q readOnly %t", e.Format, e.ReadOnly)
	}
}

func TestOpenRefusesOtherCollectionsAndMissingEntries(t *testing.T) {
	site := blogSite()
	c := mustCollection(t, site)
	if _, err := Open(Snapshot{Main: site}, c, "content/posts/../../omasiv.yml"); !errors.Is(err, repo.ErrNotFound) {
		t.Fatalf("path traversal: %v", err)
	}
	if _, err := Open(Snapshot{Main: site}, c, "content/posts/gone.md"); !errors.Is(err, repo.ErrNotFound) {
		t.Fatalf("missing entry: %v", err)
	}
}

func TestOpenMarksMDXAndJSONReadOnly(t *testing.T) {
	site := fstest.MapFS{
		"omasiv.yml":          {Data: []byte(blogConfig)},
		"content/posts/a.mdx": {Data: []byte("---\ntitle: A\n---\n")},
		"content/posts/b.md":  {Data: []byte("{\"title\": \"B\"}\nbody\n")},
	}
	c := mustCollection(t, site)
	mdx, err := Open(Snapshot{Main: site}, c, "content/posts/a.mdx")
	if err != nil || !mdx.ReadOnly || mdx.ReadOnlyReason != "MDX file" {
		t.Fatalf("mdx = %+v, %v", mdx, err)
	}
	js, err := Open(Snapshot{Main: site}, c, "content/posts/b.md")
	if err != nil || !js.ReadOnly || js.ReadOnlyReason != "JSON front matter" || js.Format != schema.JSONFrontmatter {
		t.Fatalf("json = %+v, %v", js, err)
	}
}

func TestCutValue(t *testing.T) {
	long := strings.Repeat("é", 300)
	if v, ok := cutValue(long); !ok || len([]rune(v.(string))) != maxFieldText {
		t.Fatalf("long string not cut to %d runes", maxFieldText)
	}
	items := make([]any, 25)
	for i := range items {
		items[i] = "x"
	}
	v, ok := cutValue(items)
	if !ok || len(v.([]any)) != maxFieldItems {
		t.Fatalf("list not cut to %d items: %v", maxFieldItems, v)
	}
	if _, ok := cutValue(nil); ok {
		t.Fatal("nil was listed")
	}
	if v, ok := cutValue(3); !ok || v != 3 {
		t.Fatalf("number = %v", v)
	}
}

func TestFindCollectionMissing(t *testing.T) {
	site := blogSite()
	if _, err := FindCollection(site, "nope"); !errors.Is(err, repo.ErrNotFound) {
		t.Fatalf("FindCollection(nope) = %v", err)
	}
}
