package schema

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestParseOmasiv(t *testing.T) {
	s, err := ParseOmasiv([]byte(`version: 1
site: {name: Blog}            # sections we do not read are ignored
collections:
  - name: posts
    path: content/posts/
    filename: "{year}-{month}-{day}-{slug}.md"
    format: toml-frontmatter
    future_key: ignored
    fields:
      - {name: title, type: string, required: true}
      - {name: tags, type: list}
      - {name: links, type: list, fields: [{name: url, type: string}]}
      - {name: nums, type: list, of: number}
      - {name: status, type: select, options: [draft, live]}
      - {name: seoTitle, label: SEO, type: text}
      - {name: body, type: markdown}
  - name: pages
    path: content/pages
    fields: [{name: title, type: string}]
`))
	if err != nil {
		t.Fatal(err)
	}
	want := Schema{Source: SourceOmasiv, Collections: []Collection{
		{
			Name: "posts", Label: "Posts", Path: "content/posts", Filename: "{year}-{month}-{day}-{slug}.md", Format: TOMLFrontmatter,
			Fields: []Field{
				{Name: "title", Label: "Title", Type: String, Required: true},
				{Name: "tags", Label: "Tags", Type: List, Of: String},
				{
					Name:   "links",
					Label:  "Links",
					Type:   List,
					Of:     Object,
					Fields: []Field{{Name: "url", Label: "Url", Type: String}},
				},
				{Name: "nums", Label: "Nums", Type: List, Of: Number},
				{Name: "status", Label: "Status", Type: Select, Options: []string{"draft", "live"}},
				{Name: "seoTitle", Label: "SEO", Type: Text},
				{Name: "body", Label: "Body", Type: Markdown},
			},
		},
		{
			Name: "pages", Label: "Pages", Path: "content/pages", Filename: "{slug}.md", Format: YAMLFrontmatter,
			Fields: []Field{{Name: "title", Label: "Title", Type: String}},
		},
	}}
	if !reflect.DeepEqual(s, want) {
		t.Errorf("got  %+v\nwant %+v", s, want)
	}

	empty, err := ParseOmasiv([]byte("version: 1\n"))
	if err != nil || empty.Collections == nil || len(empty.Collections) != 0 {
		t.Errorf("no collections: %+v, %v (want an empty, non-nil list)", empty, err)
	}
}

func TestParseOmasivErrors(t *testing.T) {
	col := func(fields string) string {
		return "version: 1\ncollections:\n  - name: posts\n    path: content/posts\n    fields:\n" + fields
	}
	tests := []struct{ name, in, want string }{
		{"wrong version", "version: 2\n", "version"},
		{"no version", "collections: []\n", "version"},
		{"collections is a map", "version: 1\ncollections: {a: 1}\n", "line 2"},
		{
			"collection without a name",
			"version: 1\ncollections:\n  - path: x\n    fields: []\n",
			"name",
		},
		{
			"collection without fields",
			"version: 1\ncollections:\n  - name: a\n    path: x\n",
			"fields",
		},
		{"collection is not a map", "version: 1\ncollections:\n  - just text\n", "line 3"},
		{"unknown field type", col("      - {name: c, type: colour}\n"), "colour"},
		{"unknown field type has a line", col("      - {name: c, type: colour}\n"), "line 6"},
		{"field without a type", col("      - {name: c}\n"), "type"},
		{"fields is not a list", col("      title: string\n"), "line"},
		{
			"required is not a bool",
			col("      - {name: c, type: string, required: maybe}\n"),
			"required",
		},
		{"options is not a list", col("      - {name: c, type: select, options: a}\n"), "options"},
		{
			"two collections with one name",
			col(
				"      - {name: t, type: string}\n",
			) + "  - name: posts\n    path: other\n    fields: []\n",
			"posts",
		},
		{
			"path outside the site",
			"version: 1\ncollections:\n  - name: a\n    path: ../outside\n    fields: []\n",
			"path",
		},
		{"select without options", col("      - {name: s, type: select}\n"), "options"},
		{
			"unknown format",
			"version: 1\ncollections:\n  - name: a\n    path: x\n    format: xml\n    fields: []\n",
			"xml",
		},
		{"invalid YAML", "version: [1\n", "line"},
		{"not a mapping", "- a\n- b\n", "mapping"},
		{"empty file", "", "version"},
	}
	for _, tt := range tests {
		_, err := ParseOmasiv([]byte(tt.in))
		if !errors.Is(err, ErrConfig) || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err = %v, want ErrConfig containing %q", tt.name, err, tt.want)
		}
	}
}

func TestOmasivReadsACollectionIcon(t *testing.T) {
	s, err := ParseOmasiv(
		[]byte(
			"version: 1\ncollections:\n  - name: notes\n    icon: note\n    path: content/notes\n    fields:\n      - {name: title, type: string}\n  - name: posts\n    path: content/posts\n    fields:\n      - {name: title, type: string}\n",
		),
	)
	if err != nil {
		t.Fatal(err)
	}
	if s.Collections[0].Icon != "note" || s.Collections[1].Icon != "" {
		t.Fatalf("icons = %q, %q", s.Collections[0].Icon, s.Collections[1].Icon)
	}
}

func TestOmasivReadsAndWritesView(t *testing.T) {
	src := []byte(
		"version: 1\ncollections:\n  - name: projects\n    path: content/projects\n    view:\n      fields: [date, tags]\n      sort: [date, title]\n      search: [tags]\n      default: {sort: date, order: desc}\n    fields:\n      - {name: title, type: string}\n      - {name: date, type: date}\n      - {name: tags, type: list}\n  - name: posts\n    path: content/posts\n    fields:\n      - {name: title, type: string}\n",
	)
	s, err := ParseOmasiv(src)
	if err != nil {
		t.Fatal(err)
	}
	v := s.Collections[0].View
	if v == nil || strings.Join(v.Fields, " ") != "date tags" || strings.Join(v.Sort, " ") != "date title" ||
		strings.Join(v.Search, " ") != "tags" || v.Default == nil || v.Default.Sort != "date" ||
		v.Default.Order != "desc" {
		t.Fatalf("view = %+v", v)
	}
	if s.Collections[1].View != nil {
		t.Fatalf("default view = %+v", s.Collections[1].View)
	}
	// Clearing the view removes the block; an unset view is not written.
	cs := s.Collections
	cs[0].View = nil
	out, err := WriteOmasiv(src, cs, s.Media)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "view:") {
		t.Fatalf("empty view written:\n%s", out)
	}
	cs[0].View = &ListView{Fields: []string{"tags"}}
	out, err = WriteOmasiv(src, cs, s.Media)
	if err != nil {
		t.Fatal(err)
	}
	back, err := ParseOmasiv(out)
	if err != nil || back.Collections[0].View == nil ||
		strings.Join(back.Collections[0].View.Fields, " ") != "tags" {
		t.Fatalf("round trip: %v\n%s", err, out)
	}
	for _, bad := range []string{
		strings.Replace(string(src), "[date, tags]", "[nope]", 1),
		strings.Replace(string(src), "order: desc", "order: up", 1),
		strings.Replace(string(src), "default: {sort: date", "default: {sort: nope", 1),
	} {
		if _, err := ParseOmasiv([]byte(bad)); err == nil {
			t.Fatalf("an invalid view was accepted:\n%s", bad)
		}
	}
}
