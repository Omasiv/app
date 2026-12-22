package schema

import (
	"strings"
	"testing"
)

const writeBase = `# Site config
version: 1

media:
  input: static/images
  output: /images

# Content
collections:
  - name: posts
    path: content/posts
    fields:
      - {name: title, type: string}
      - {name: body, type: markdown}

# Kept below the collections
extra: yes
`

func TestWriteOmasivKeepsOtherLines(t *testing.T) {
	s, err := ParseOmasiv([]byte(writeBase))
	if err != nil {
		t.Fatal(err)
	}
	// Unchanged collections: byte-identical.
	out, err := WriteOmasiv([]byte(writeBase), s.Collections, s.Media)
	if err != nil || string(out) != writeBase {
		t.Fatalf("unchanged:\n%s\n%v", out, err)
	}
	cs := s.Collections
	cs[0].Fields = append(
		cs[0].Fields,
		Field{Name: "tags", Type: List},
		Field{Name: "kind", Type: Select, Options: []string{"note", "yes"}, Required: true},
	)
	cs[0].Icon = "pen"
	cs = append(
		cs,
		Collection{
			Name:     "pages",
			Label:    "Site pages",
			Icon:     "book",
			Path:     "content/pages",
			Format:   TOMLFrontmatter,
			Filename: "{slug}/index.md",
			Fields: []Field{
				{Name: "title", Type: String},
				{
					Name:   "hero",
					Type:   Object,
					Fields: []Field{{Name: "image", Type: Image}, {Name: "alt", Type: Text}},
				},
				{Name: "links", Type: List, Fields: []Field{{Name: "url", Type: String}}},
			},
		},
	)
	out, err = WriteOmasiv([]byte(writeBase), cs, s.Media)
	if err != nil {
		t.Fatal(err)
	}
	// Golden: only the collections block differs.
	want := `# Site config
version: 1

media:
  input: static/images
  output: /images

# Content
collections:
  - name: posts
    icon: pen
    path: content/posts
    fields:
      - {name: title, type: string}
      - {name: body, type: markdown}
      - {name: tags, type: list}
      - {name: kind, type: select, required: true, options: [note, yes]}
  - name: pages
    label: Site pages
    icon: book
    path: content/pages
    filename: '{slug}/index.md'
    format: toml-frontmatter
    fields:
      - {name: title, type: string}
      - name: hero
        type: object
        fields:
          - {name: image, type: image}
          - {name: alt, type: text}
      - name: links
        type: list
        fields:
          - {name: url, type: string}

# Kept below the collections
extra: yes
`
	if string(out) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out, want)
	}
}

func TestWriteOmasivNewFileAndCRLF(t *testing.T) {
	cs := []Collection{
		{Name: "posts", Path: "content/posts", Fields: []Field{{Name: "title", Type: String}}},
	}
	media := []Media{
		{Name: DefaultMediaName, Input: "static/images", Output: "/images", Storage: StorageRepo},
		{Name: "guess", Input: "x", Storage: StorageRepo, Inferred: true},
	}
	out, err := WriteOmasiv(nil, cs, media)
	if err != nil {
		t.Fatal(err)
	}
	s, err := ParseOmasiv(out)
	if err != nil || len(s.Media) != 1 || s.Media[0].Input != "static/images" ||
		s.Collections[0].Name != "posts" {
		t.Fatalf("new file:\n%s\n%+v %v", out, s, err)
	}
	crlf := strings.ReplaceAll(writeBase, "\n", "\r\n")
	out, err = WriteOmasiv([]byte(crlf), cs, nil)
	if err != nil || strings.Count(string(out), "\n") != strings.Count(string(out), "\r\n") ||
		!strings.HasSuffix(string(out), "extra: yes\r\n") {
		t.Fatalf("crlf:\n%q\n%v", out, err)
	}
}

func TestWriteOmasivRefusesInvalid(t *testing.T) {
	for name, cs := range map[string][]Collection{
		"duplicate": {{Name: "a", Path: "x", Fields: []Field{}}, {Name: "a", Path: "y", Fields: []Field{}}},
		"media":     {{Name: "a", Path: "x", Fields: []Field{{Name: "i", Type: Image, Media: "nope"}}}},
	} {
		if _, err := WriteOmasiv(nil, cs, nil); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestWriteOmasivLeavesSurroundingLinesAlone(t *testing.T) {
	cs := []Collection{{Name: "posts", Path: "content/posts", Fields: []Field{
		{Name: "meta", Type: Object, Fields: []Field{}},
		{Name: "items", Type: List, Of: Object, Fields: []Field{}},
		{Name: "null", Label: "~", Type: String},
	}}}
	for name, tc := range map[string]struct{ before, after string }{
		"section comment then blank": {"version: 1\n", "\n# Media\n\nmedia:\n  input: static/images\n"},
		"last key, trailing comment": {"version: 1\n", "# old:\n#   - name: x\n"},
		"document end and next doc":  {"version: 1\n", "...\n---\nother: doc\n"},
		"comment between items":      {"version: 1\n", "extra: 1\n"},
	} {
		block := "collections:\n  - name: old\n    path: x\n    fields: []\n"
		if name == "comment between items" {
			block = "collections:\n  - name: old\n    path: x\n    fields: []\n# between\n  - name: old2\n    path: y\n    fields: []\n"
		}
		src := tc.before + block + tc.after
		out, err := WriteOmasiv([]byte(src), cs, nil)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !strings.HasPrefix(string(out), tc.before+"collections:\n") ||
			!strings.HasSuffix(string(out), tc.after) ||
			strings.Contains(string(out), "name: old") {
			t.Errorf("%s:\n%s", name, out)
		}
		// Saving again changes nothing.
		again, err := WriteOmasiv(out, cs, nil)
		if err != nil || string(again) != string(out) {
			t.Errorf("%s: second save changed the file: %v\n%s", name, err, again)
		}
	}
}

func TestWriteOmasivRefusesAnchorsAndMixedEndings(t *testing.T) {
	cs := []Collection{{Name: "posts", Path: "p", Fields: []Field{}}}
	if _, err := WriteOmasiv([]byte("version: 1\ncollections:\n  - &p {name: a, path: x, fields: []}\nother: *p\n"), cs, nil); err == nil ||
		!strings.Contains(err.Error(), "anchor") {
		t.Errorf("anchor: %v", err)
	}
	if _, err := WriteOmasiv([]byte("version: 1\r\nextra: 1\ncollections:\r\n  - {name: a, path: x, fields: []}\r\n"), cs, nil); err == nil ||
		!strings.Contains(err.Error(), "line endings") {
		t.Errorf("mixed endings: %v", err)
	}
}

func TestWriteOmasivTakesEmptyListsInAViewAsNone(t *testing.T) {
	c := Collection{
		Name: "posts", Path: "content/posts", Filename: "{slug}.md", Format: YAMLFrontmatter,
		Fields: []Field{{Name: "title", Type: String}, {Name: "tags", Type: List}},
		View:   &ListView{Fields: []string{"tags"}, Sort: []string{}, Search: []string{}, Default: &ListDefault{}},
	}
	out, err := WriteOmasiv(nil, []Collection{c}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseOmasiv(out)
	if err != nil {
		t.Fatal(err)
	}
	if v := got.Collections[0].View; v == nil || len(v.Fields) != 1 || v.Sort != nil || v.Default != nil {
		t.Fatalf("view read back = %+v", v)
	}
	c.View = &ListView{Sort: []string{}}
	if _, err := WriteOmasiv(nil, []Collection{c}, nil); err != nil {
		t.Fatalf("a view with nothing set: %v", err)
	}
}

func TestDifferenceNamesWhereAWriteReadsBackDifferently(t *testing.T) {
	a := []Collection{{Name: "posts", Fields: []Field{{Name: "title", Type: String}}, View: &ListView{Fields: []string{"tags"}}}}
	b := []Collection{{Name: "posts", Fields: []Field{{Name: "title", Type: Text}}}}
	if got := difference(a, b); !strings.Contains(got, `collection "posts": field "title"`) || !strings.Contains(got, `"type":"text"`) {
		t.Fatalf("difference = %s", got)
	}
	b[0].Fields[0].Type = String
	if got := difference(a, b); !strings.Contains(got, "list view: wrote {") || !strings.Contains(got, "read back null") {
		t.Fatalf("difference = %s", got)
	}
	if got := difference(a, nil); got != "wrote 1 collections, read back 0" {
		t.Fatalf("difference = %s", got)
	}
}
