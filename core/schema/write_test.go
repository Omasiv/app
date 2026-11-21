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

func TestWritePressroomKeepsOtherLines(t *testing.T) {
	s, err := ParsePressroom([]byte(writeBase))
	if err != nil {
		t.Fatal(err)
	}
	// Unchanged collections: byte-identical.
	out, err := WritePressroom([]byte(writeBase), s.Collections, s.Media)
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
	out, err = WritePressroom([]byte(writeBase), cs, s.Media)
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

func TestWritePressroomNewFileAndCRLF(t *testing.T) {
	cs := []Collection{
		{Name: "posts", Path: "content/posts", Fields: []Field{{Name: "title", Type: String}}},
	}
	media := []Media{
		{Name: DefaultMediaName, Input: "static/images", Output: "/images", Storage: StorageRepo},
		{Name: "guess", Input: "x", Storage: StorageRepo, Inferred: true},
	}
	out, err := WritePressroom(nil, cs, media)
	if err != nil {
		t.Fatal(err)
	}
	s, err := ParsePressroom(out)
	if err != nil || len(s.Media) != 1 || s.Media[0].Input != "static/images" ||
		s.Collections[0].Name != "posts" {
		t.Fatalf("new file:\n%s\n%+v %v", out, s, err)
	}
	crlf := strings.ReplaceAll(writeBase, "\n", "\r\n")
	out, err = WritePressroom([]byte(crlf), cs, nil)
	if err != nil || strings.Count(string(out), "\n") != strings.Count(string(out), "\r\n") ||
		!strings.HasSuffix(string(out), "extra: yes\r\n") {
		t.Fatalf("crlf:\n%q\n%v", out, err)
	}
}

func TestWritePressroomRefusesInvalid(t *testing.T) {
	for name, cs := range map[string][]Collection{
		"duplicate": {{Name: "a", Path: "x", Fields: []Field{}}, {Name: "a", Path: "y", Fields: []Field{}}},
		"media":     {{Name: "a", Path: "x", Fields: []Field{{Name: "i", Type: Image, Media: "nope"}}}},
	} {
		if _, err := WritePressroom(nil, cs, nil); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestWritePressroomLeavesSurroundingLinesAlone(t *testing.T) {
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
		out, err := WritePressroom([]byte(src), cs, nil)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !strings.HasPrefix(string(out), tc.before+"collections:\n") ||
			!strings.HasSuffix(string(out), tc.after) ||
			strings.Contains(string(out), "name: old") {
			t.Errorf("%s:\n%s", name, out)
		}
		// Saving again changes nothing.
		again, err := WritePressroom(out, cs, nil)
		if err != nil || string(again) != string(out) {
			t.Errorf("%s: second save changed the file: %v\n%s", name, err, again)
		}
	}
}

func TestWritePressroomRefusesAnchorsAndMixedEndings(t *testing.T) {
	cs := []Collection{{Name: "posts", Path: "p", Fields: []Field{}}}
	if _, err := WritePressroom([]byte("version: 1\ncollections:\n  - &p {name: a, path: x, fields: []}\nother: *p\n"), cs, nil); err == nil ||
		!strings.Contains(err.Error(), "anchor") {
		t.Errorf("anchor: %v", err)
	}
	if _, err := WritePressroom([]byte("version: 1\r\nextra: 1\ncollections:\r\n  - {name: a, path: x, fields: []}\r\n"), cs, nil); err == nil ||
		!strings.Contains(err.Error(), "line endings") {
		t.Errorf("mixed endings: %v", err)
	}
}
