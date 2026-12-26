package bridge

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/wire"
)

const readConfig = `version: 1
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    url: /blog/{slug}/
    fields:
      - {name: title, type: string}
      - {name: body, type: markdown}
`

// readSite pushes the given files as one commit to a new bare repository and returns its URL.
func readSite(t *testing.T, srv *testgit.Server, files fstest.MapFS) string {
	t.Helper()
	url := srv.InitBare("read")
	src := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", src, "-c", "user.name=Test", "-c", "user.email=test@example.invalid"}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q", "-b", "main")
	for p, f := range files {
		full := filepath.Join(src, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, f.Data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("add", "-A")
	git("commit", "-q", "-m", "site")
	git("push", "-q", url, "main")
	return url
}

func readFiles() fstest.MapFS {
	return fstest.MapFS{
		"omasiv.yml":             {Data: []byte(readConfig)},
		"content/posts/hello.md": {Data: []byte("---\ntitle: Hello\ndate: 2026-01-02\n---\nRead [the other one](/blog/other/) and [missing](/blog/nope/).\n")},
		"content/posts/other.md": {Data: []byte("---\ntitle: Other\n---\n## Intro\n\nBack to [hello](/blog/hello/).\n")},
	}
}

// cloneFor clones url into a new directory and returns it.
func cloneFor(t *testing.T, url string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "clone.git")
	if r := Clone(url, dir, "", "", nil); r.Code != "" {
		t.Fatalf("Clone: %s %s", r.Code, r.Message)
	}
	return dir
}

func mustValue(t *testing.T, r *Reply, v any) {
	t.Helper()
	if r.Code != "" {
		t.Fatalf("code %q: %s", r.Code, r.Message)
	}
	if err := json.Unmarshal([]byte(r.Value), v); err != nil {
		t.Fatalf("decode %q: %v", r.Value, err)
	}
}

func TestCollectionsAndEntriesAreListed(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, readFiles()))

	var cs []wire.Collection
	mustValue(t, Collections(dir, "main", "omasiv", "", ""), &cs)
	if len(cs) != 1 || cs[0].Name != "posts" || cs[0].URL != "/blog/{slug}/" || cs[0].Format != "yaml-frontmatter" {
		t.Fatalf("collections = %+v", cs)
	}

	var list wire.EntryList
	mustValue(t, Entries(dir, "main", "omasiv", "", "", "posts", 0), &list)
	if len(list.Entries) != 2 || list.Truncated {
		t.Fatalf("entries = %+v", list)
	}
	if list.Entries[0].Ref.Path != "content/posts/hello.md" || list.Entries[0].Title != "Hello" {
		t.Fatalf("first entry = %+v", list.Entries[0])
	}

	if r := Entries(dir, "main", "omasiv", "", "", "nope", 0); r.Code != "notFound" {
		t.Fatalf("unknown collection code = %q", r.Code)
	}
}

func TestEntryReadsTheBodyAndFieldsAsJSON(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, readFiles()))

	var e wire.Entry
	mustValue(t, Entry(dir, "main", "omasiv", "", "", "posts", "content/posts/hello.md"), &e)
	if e.Source != "main" || e.Format != "yaml-frontmatter" || e.Ref.Collection != "posts" {
		t.Fatalf("entry = %+v", e)
	}
	if !strings.Contains(e.Body, "Read [the other one]") {
		t.Fatalf("body = %q", e.Body)
	}
	var fields map[string]any
	if err := json.Unmarshal([]byte(e.FieldsJSON), &fields); err != nil || fields["title"] != "Hello" {
		t.Fatalf("fields = %q (%v)", e.FieldsJSON, err)
	}
	var byPath wire.Entry
	mustValue(t, Entry(dir, "main", "omasiv", "", "", "", "content/posts/hello.md"), &byPath)
	if byPath.Ref.Collection != "posts" || byPath.Body != e.Body {
		t.Fatalf("entry by its path = %+v", byPath)
	}
	if r := Entry(dir, "main", "omasiv", "", "", "", "elsewhere/x.md"); r.Code != "notFound" {
		t.Fatalf("a path in no collection = %q (%s)", r.Code, r.Message)
	}
	if r := Entry(dir, "main", "omasiv", "", "", "posts", "content/posts/gone.md"); r.Code != "notFound" {
		t.Fatalf("missing entry code = %q (%s)", r.Code, r.Message)
	}
}

func TestLinksAndBrokenLinksAreListed(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, readFiles()))

	var el wire.EntryLinks
	mustValue(t, EntryLinks(dir, "main", "omasiv", "", "", "content/posts/hello.md"), &el)
	if len(el.Outgoing) != 2 || len(el.Incoming) != 1 {
		t.Fatalf("links = out %d in %d", len(el.Outgoing), len(el.Incoming))
	}
	if !el.Outgoing[0].Linked || el.Outgoing[0].Target.Path != "content/posts/other.md" || el.Outgoing[0].Status != "ok" {
		t.Fatalf("good link = %+v", el.Outgoing[0])
	}
	if el.Outgoing[1].Status != "broken" || el.Outgoing[1].Linked {
		t.Fatalf("broken link = %+v", el.Outgoing[1])
	}

	var broken []wire.Link
	mustValue(t, BrokenLinks(dir, "main", "omasiv", "", ""), &broken)
	if len(broken) != 1 || broken[0].URL != "/blog/nope/" {
		t.Fatalf("broken = %+v", broken)
	}

	if r := EntryLinks(dir, "main", "omasiv", "", "", "content/posts/gone.md"); r.Code != "notFound" {
		t.Fatalf("links of a missing entry code = %q", r.Code)
	}
}

func TestDraftsAreListedWithTheirTouchedPaths(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, readFiles())
	dir := cloneFor(t, url)

	var none []wire.Draft
	mustValue(t, Drafts(dir, "main", "omasiv", "", ""), &none)
	if len(none) != 0 {
		t.Fatalf("drafts before any save = %+v", none)
	}

	// Save a draft through the content layer, from the clone the read operations use.
	s, err := openRead(dir, "main", "omasiv", "", "")
	if err != nil {
		t.Fatal(err)
	}
	snap, err := content.Current(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	if err := snap.Ensure(schema.ConfigPaths()...); err != nil {
		t.Fatal(err)
	}
	sch, err := schema.Load(snap.Main)
	if err != nil {
		t.Fatal(err)
	}
	c, err := content.CollectionNamed(sch.Collections, "posts")
	if err != nil {
		t.Fatal(err)
	}
	e, err := content.Open(snap, c, "content/posts/other.md")
	if err != nil {
		t.Fatal(err)
	}
	body := "Edited body\n"
	if _, err := content.Save(s, snap, c, content.Edit{
		Ref:    content.Ref{Collection: "posts", Path: "content/posts/other.md"},
		Base:   e.Base,
		Fields: map[string]any{"title": "Other, revised"},
		Body:   &body,
	}, repo.Signature{Name: "Test", Email: "test@example.invalid"}); err != nil {
		t.Fatal(err)
	}

	var drafts []wire.Draft
	mustValue(t, Drafts(dir, "main", "omasiv", "", ""), &drafts)
	if len(drafts) != 1 || len(drafts[0].Touched) != 1 || drafts[0].Touched[0] != "content/posts/other.md" {
		t.Fatalf("drafts = %+v", drafts)
	}
	if drafts[0].When == "" || drafts[0].Base == "" {
		t.Fatalf("draft is missing its time or base: %+v", drafts[0])
	}
}

// After a full clone (ADR 0106) a read of a private site needs no credentials: it reads the device's own copy and makes no
// network call. The clone and any fetch still need credentials (ADR 0044).
func TestReadsAreLocalAfterACloneOfAPrivateSite(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, readFiles())
	srv.RequireAuth("sid", "secret")
	dir := filepath.Join(t.TempDir(), "private.git")
	if r := Clone(url, dir, "sid", "secret", nil); r.Code != "" {
		t.Fatalf("Clone with credentials: %s", r.Code)
	}
	var list wire.EntryList
	mustValue(t, Entries(dir, "main", "omasiv", "", "", "posts", 0), &list)
	if len(list.Entries) != 2 {
		t.Fatalf("entries without credentials after a full clone = %+v", list)
	}
}

const viewConfig = `version: 1
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    fields:
      - {name: title, type: string}
      - {name: tags, type: list, of: string}
      - {name: featured, type: boolean}
      - {name: rating, type: number}
      - {name: body, type: markdown}
    view:
      fields: [tags, featured]
      sort: [title, date]
      search: [tags]
      default: {sort: date, order: desc}
`

func TestEntriesCarryListedFieldsAndCollectionsTheirView(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, fstest.MapFS{
		"omasiv.yml": {Data: []byte(viewConfig)},
		"content/posts/a.md": {Data: []byte(
			"---\ntitle: A\nrating: 4\nfeatured: true\ntags: [go, swift]\n---\nText.\n")},
		"content/posts/b.md": {Data: []byte("---\ntitle: B\ntags: []\n---\nText.\n")},
	}))

	var cs []wire.Collection
	mustValue(t, Collections(dir, "main", "omasiv", "", ""), &cs)
	v := cs[0].View
	if strings.Join(v.Fields, ",") != "tags,featured" || strings.Join(v.Sort, ",") != "title,date" ||
		strings.Join(v.Search, ",") != "tags" || v.DefaultSort != "date" || v.DefaultOrder != "desc" {
		t.Fatalf("view = %+v", v)
	}

	var list wire.EntryList
	mustValue(t, Entries(dir, "main", "omasiv", "", "", "posts", 0), &list)
	byTitle := map[string][]wire.FieldValue{}
	for _, e := range list.Entries {
		byTitle[e.Title] = e.Fields
	}
	// Schema order, list items one each, the title field too; markdown and empty lists are left out.
	want := []wire.FieldValue{
		{Name: "title", Values: []string{"A"}},
		{Name: "tags", Values: []string{"go", "swift"}},
		{Name: "featured", Values: []string{"true"}},
		{Name: "rating", Values: []string{"4"}},
	}
	if got, _ := json.Marshal(byTitle["A"]); string(got) != string(must(json.Marshal(want))) {
		t.Fatalf("A fields = %s", got)
	}
	if got := byTitle["B"]; len(got) != 1 || got[0].Name != "title" {
		t.Fatalf("B fields = %+v", got)
	}
}

func TestCollectionsWithoutAViewSendEmptyLists(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, readFiles()))
	r := Collections(dir, "main", "omasiv", "", "")
	if !strings.Contains(r.Value, `"view":{"fields":[],"sort":[],"search":[],"defaultSort":"","defaultOrder":""}`) {
		t.Fatalf("value = %s", r.Value)
	}
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}

func TestEntryNamesTheTablesItCannotChange(t *testing.T) {
	files := readFiles()
	files["content/posts/toml.md"] = &fstest.MapFile{Data: []byte("+++\ntitle = \"T\"\ntags = [\"a\"]\n[[links]]\nurl = \"/\"\n+++\nx\n")}
	dir := cloneFor(t, readSite(t, testgit.New(t), files))
	var got wire.Entry
	mustValue(t, Entry(dir, "main", "omasiv", "", "", "posts", "content/posts/toml.md"), &got)
	if len(got.Locked) != 1 || got.Locked[0] != (wire.Locked{Key: "links", Why: "layout"}) {
		t.Fatalf("locked = %+v", got.Locked)
	}
}
