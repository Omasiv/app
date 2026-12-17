package schema

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

const fixtures = "../../spec/fixtures/"

func readFixture(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(fixtures + path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// shape is a field reduced to what the mapping tests care about.
func shape(f Field) string {
	s := string(f.Type)
	if f.Of != "" {
		s += " of " + string(f.Of)
	}
	if len(f.Options) > 0 {
		s += " [" + strings.Join(f.Options, " ") + "]"
	}
	if len(f.Fields) > 0 {
		sub := make([]string, len(f.Fields))
		for i, x := range f.Fields {
			sub[i] = x.Name + ":" + shape(x)
		}
		s += " {" + strings.Join(sub, ", ") + "}"
	}
	if f.Required {
		s += " required"
	}
	return s
}

func shapes(fields []Field) []string {
	out := make([]string, len(fields))
	for i, f := range fields {
		out[i] = f.Name + ": " + shape(f)
	}
	return out
}

func TestParsePagesCMSFixture(t *testing.T) {
	s, err := ParsePagesCMS(readFixture(t, "pages-cms/.pages.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if s.Source != SourcePagesCMS || len(s.Collections) != 2 {
		t.Fatalf("Source = %q, %d collections: %+v", s.Source, len(s.Collections), s.Collections)
	}
	posts, authors := s.Collections[0], s.Collections[1]
	if posts.Name != "posts" || posts.Label != "Blog posts" || posts.Path != "content/posts" ||
		posts.Filename != "{year}-{month}-{day}-{slug}.md" || posts.Format != YAMLFrontmatter {
		t.Errorf("posts = %+v", posts)
	}
	want := []string{
		"title: string required", "date: datetime", "published: date", "draft: boolean", "cover: image",
		"tags: list of string", "status: select [draft live]", "author: raw",
		"seo: object {description:text}", "body: markdown",
	}
	if got := shapes(posts.Fields); !reflect.DeepEqual(got, want) {
		t.Errorf("posts fields:\ngot  %q\nwant %q", got, want)
	}
	if posts.Fields[0].Label != "Title" || posts.Fields[1].Label != "Date" {
		t.Errorf("labels = %q, %q", posts.Fields[0].Label, posts.Fields[1].Label)
	}
	if authors.Name != "authors" || authors.Label != "Authors" || authors.Filename != "{slug}.md" {
		t.Errorf("authors = %+v", authors)
	}
	if got, want := shapes(authors.Fields), []string{"name: string", "weight: number"}; !reflect.DeepEqual(
		got,
		want,
	) {
		t.Errorf("authors fields = %q, want %q", got, want)
	}
	if len(s.Warnings) != 1 || !strings.Contains(s.Warnings[0], "author") ||
		!strings.Contains(s.Warnings[0], "reference") {
		t.Errorf("Warnings = %q", s.Warnings)
	}
	if len(s.Files) != 1 || s.Files[0].Name != "settings" || s.Files[0].Path == "" ||
		len(s.Files[0].Fields) == 0 {
		t.Errorf("Files = %+v", s.Files)
	}
}

func TestParsePagesCMSMapping(t *testing.T) {
	s, err := ParsePagesCMS([]byte(`content:
  - name: things
    type: collection
    path: /things/
    fields:
      - { name: a, type: code }
      - { name: b, type: object, list: { min: 1 }, fields: [{ name: x, type: number }] }
      - { name: c, type: uuid, list: true }
      - { name: d }
      - { name: e, type: select, options: { values: [1, two] } }
      - { name: f, type: date, options: { time: false } }
      - { name: g, type: string, list: false }
  - name: defaults
    type: collection
    path: notes
    fields: []
  - name: data
    type: collection
    path: data
    format: yaml
    fields: []
`))
	if err != nil {
		t.Fatal(err)
	}
	c := s.Collections[0]
	want := []string{
		"a: markdown",
		"b: list of object {x:number}",
		"c: list of raw",
		"d: raw",
		"e: select [1 two]",
		"f: date",
		"g: string",
	}
	if got := shapes(c.Fields); !reflect.DeepEqual(got, want) {
		t.Errorf("fields:\ngot  %q\nwant %q", got, want)
	}
	if c.Path != "things" || c.Format != YAMLFrontmatter {
		t.Errorf("Path = %q, Format = %q", c.Path, c.Format)
	}
	// Pages CMS names new files by date unless told otherwise.
	if got := s.Collections[1].Filename; got != "{year}-{month}-{day}-{slug}.md" {
		t.Errorf("default Filename = %q", got)
	}
	// A data-file collection is skipped; a field with no type is raw.
	if len(s.Collections) != 2 || len(s.Warnings) != 3 ||
		!strings.Contains(s.Warnings[0], "uuid") ||
		!strings.Contains(s.Warnings[1], `"d"`) ||
		!strings.Contains(s.Warnings[2], "yaml") {
		t.Errorf("Warnings = %q", s.Warnings)
	}
}

func TestParsePagesCMSErrors(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"content is not a list", "content: 5\n", "line 1"},
		{
			"collection without a path",
			"content:\n  - name: a\n    type: collection\n    fields: []\n",
			"path",
		},
		{"entry without a name", "content:\n  - type: collection\n    path: x\n", "name"},
		{
			"field without a name",
			"content:\n  - name: a\n    type: collection\n    path: x\n    fields:\n      - { type: string }\n",
			"line 6",
		},
		{"entry is not a map", "content:\n  - text\n", "line 2"},
		{"invalid YAML", "content: [\n", "line"},
		{
			"duplicate names",
			"content:\n  - {name: a, type: collection, path: x}\n  - {name: a, type: collection, path: y}\n",
			"\"a\"",
		},
	}
	for _, tt := range tests {
		_, err := ParsePagesCMS([]byte(tt.in))
		if !errors.Is(err, ErrConfig) || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err = %v, want ErrConfig containing %q", tt.name, err, tt.want)
		}
	}
	for _, in := range []string{"media: {}\n", ""} {
		s, err := ParsePagesCMS([]byte(in))
		if err != nil || s.Collections == nil || len(s.Collections) != 0 {
			t.Errorf("%q: %+v, %v (want no collections and no error)", in, s, err)
		}
	}
}

// A "raw" collection has files without front matter: it still opens, as a markdown collection.
func TestParsePagesCMSRawCollection(t *testing.T) {
	s, err := ParsePagesCMS([]byte(`content:
  - name: notes
    type: collection
    path: src/content/notes
    format: raw
    filename:
      template: "{year}-{month}-{day}-{hour}{minute}{second}.md"
    fields:
      - {name: body, type: rich-text}
`))
	if err != nil || len(s.Collections) != 1 {
		t.Fatalf("collections = %d, err = %v, warnings = %q", len(s.Collections), err, s.Warnings)
	}
	if c := s.Collections[0]; c.Format != YAMLFrontmatter ||
		c.Filename != "{year}-{month}-{day}-{hour}{minute}{second}.md" {
		t.Errorf("collection = %+v", c)
	}
	if len(s.Warnings) != 0 {
		t.Errorf("warnings = %q", s.Warnings)
	}
}

// A Pages CMS view block sets the entry list. Names this app has no column for are
// left out with a warning, and the list still loads.
func TestPagesCMSViewSetsTheList(t *testing.T) {
	s, err := ParsePagesCMS([]byte(`content:
  - name: post
    type: collection
    path: content/posts
    view:
      fields: [title, publishedAt, draft, nope]
      primary: title
      sort: [publishedAt, title]
      search: [title, summary, tags]
      default:
        sort: publishedAt
        order: desc
    fields:
      - { name: title, type: string }
      - { name: publishedAt, type: date }
      - { name: draft, type: boolean }
      - { name: summary, type: text }
      - { name: tags, type: string, list: true }
`))
	if err != nil {
		t.Fatal(err)
	}
	v := s.Collections[0].View
	if v == nil {
		t.Fatal("view not read")
	}
	if got := strings.Join(v.Fields, " "); got != "title publishedAt draft" {
		t.Errorf("fields = %q", got)
	}
	if got := strings.Join(v.Sort, " "); got != "publishedAt title" {
		t.Errorf("sort = %q", got)
	}
	if got := strings.Join(v.Search, " "); got != "title summary tags" {
		t.Errorf("search = %q", got)
	}
	if v.Default == nil || v.Default.Sort != "publishedAt" || v.Default.Order != "desc" {
		t.Errorf("default = %+v", v.Default)
	}
	if len(s.Warnings) != 1 || !strings.Contains(s.Warnings[0], `"nope"`) {
		t.Errorf("warnings = %q", s.Warnings)
	}
}
