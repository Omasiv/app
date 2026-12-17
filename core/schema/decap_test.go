package schema

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestParseDecapFixture(t *testing.T) {
	s, err := ParseDecap(readFixture(t, "decap/static/admin/config.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if s.Source != SourceDecap || len(s.Collections) != 2 {
		t.Fatalf("Source = %q, %d collections: %+v", s.Source, len(s.Collections), s.Collections)
	}
	blog, notes := s.Collections[0], s.Collections[1]
	if blog.Name != "blog" || blog.Label != "Blog" || blog.Path != "content/blog" ||
		blog.Filename != "{year}-{month}-{day}-{slug}.md" || blog.Format != YAMLFrontmatter {
		t.Errorf("blog = %+v", blog)
	}
	want := []string{
		"title: string required", "date: datetime required", "day: date required", "draft: boolean", "cover: image",
		"tags: list of string", "links: list of object {url:string required}", "kind: select [note essay] required",
		"layout: string required", "author: raw required", "body: markdown required",
	}
	if got := shapes(blog.Fields); !reflect.DeepEqual(got, want) {
		t.Errorf("blog fields:\ngot  %q\nwant %q", got, want)
	}
	if blog.Fields[1].Label != "Publish date" {
		t.Errorf("date label = %q", blog.Fields[1].Label)
	}
	if notes.Name != "notes" || notes.Filename != "{slug}.mdx" || notes.Format != TOMLFrontmatter {
		t.Errorf("notes = %+v", notes)
	}
	if got, want := shapes(notes.Fields), []string{"title: string required"}; !reflect.DeepEqual(
		got,
		want,
	) {
		t.Errorf("notes fields = %q, want %q", got, want)
	}
	if len(s.Warnings) != 1 || !strings.Contains(s.Warnings[0], "author") ||
		!strings.Contains(s.Warnings[0], "relation") {
		t.Errorf("Warnings = %q", s.Warnings)
	}
	if len(s.Files) == 0 || !strings.HasPrefix(s.Files[0].Name, "pages/") || s.Files[0].Path == "" {
		t.Errorf("Files = %+v", s.Files)
	}
}

func TestParseDecapMapping(t *testing.T) {
	s, err := ParseDecap([]byte(`collections:
  - name: things
    folder: /things/
    format: frontmatter
    extension: markdown
    fields:
      - { name: a, widget: date }
      - { name: b, widget: list, field: { name: n, widget: number } }
      - { name: c, widget: hidden, default: 3 }
      - { name: d, widget: hidden, default: true }
      - { name: e, widget: hidden }
      - { name: f, widget: object, fields: [{ name: x, widget: text, required: false }] }
      - { name: g, widget: color }
      - { name: h, widget: list, field: { name: n, widget: map } }
      - { name: i, widget: select, options: [1, 2] }
      - { name: j, widget: datetime, time_format: "HH:mm" }
  - name: odd
    folder: odd
    format: yaml
    slug: "{{slug}}"
    fields: []
  - name: neither
`))
	if err != nil {
		t.Fatal(err)
	}
	c := s.Collections[0]
	want := []string{
		"a: date required", "b: list of number required", "c: number required", "d: boolean required", "e: string required",
		"f: object {x:text} required", "g: raw required", "h: list of raw required", "i: select [1 2] required", "j: datetime required",
	}
	if got := shapes(c.Fields); !reflect.DeepEqual(got, want) {
		t.Errorf("fields:\ngot  %q\nwant %q", got, want)
	}
	if c.Path != "things" || c.Format != YAMLFrontmatter || c.Filename != "{slug}.markdown" {
		t.Errorf("things = %+v", c)
	}
	// "odd" stores plain YAML files, not frontmatter: skipped with a warning.
	if len(s.Collections) != 1 {
		t.Errorf("collections = %+v", s.Collections)
	}
	wantWarnings := []string{"color", "map", "yaml", "neither"}
	if len(s.Warnings) != len(wantWarnings) {
		t.Fatalf("Warnings = %q", s.Warnings)
	}
	for i, w := range wantWarnings {
		if !strings.Contains(s.Warnings[i], w) {
			t.Errorf("warning %d = %q, want it to mention %q", i, s.Warnings[i], w)
		}
	}
}

func TestParseDecapErrors(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"collections is not a list", "collections: 5\n", "line 1"},
		{
			"field without a name",
			"collections:\n  - name: a\n    folder: x\n    fields:\n      - { widget: string }\n",
			"line 5",
		},
		{"collection without a name", "collections:\n  - folder: x\n", "name"},
		{"collection is not a map", "collections:\n  - text\n", "line 2"},
		{"invalid YAML", "collections: [\n", "line"},
		{
			"required is not a bool",
			"collections:\n  - name: a\n    folder: x\n    fields:\n      - { name: t, required: 5 }\n",
			"required",
		},
	}
	for _, tt := range tests {
		_, err := ParseDecap([]byte(tt.in))
		if !errors.Is(err, ErrConfig) || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err = %v, want ErrConfig containing %q", tt.name, err, tt.want)
		}
	}
	s, err := ParseDecap([]byte("backend: {name: github}\n"))
	if err != nil || s.Collections == nil || len(s.Collections) != 0 {
		t.Errorf("no collections key: %+v, %v", s, err)
	}
}
