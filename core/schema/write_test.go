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
	cs[0].Fields = append(cs[0].Fields, Field{Name: "tags", Type: List}, Field{Name: "kind", Type: Select, Options: []string{"note", "yes"}, Required: true})
	cs = append(cs, Collection{Name: "pages", Label: "Site pages", Path: "content/pages", Format: TOMLFrontmatter, Filename: "{slug}/index.md", Fields: []Field{
		{Name: "title", Type: String},
		{Name: "hero", Type: Object, Fields: []Field{{Name: "image", Type: Image}, {Name: "alt", Type: Text}}},
		{Name: "links", Type: List, Fields: []Field{{Name: "url", Type: String}}},
	}})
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
    path: content/posts
    fields:
      - {name: title, type: string}
      - {name: body, type: markdown}
      - {name: tags, type: list}
      - {name: kind, type: select, required: true, options: [note, yes]}
  - name: pages
    label: Site pages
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
	cs := []Collection{{Name: "posts", Path: "content/posts", Fields: []Field{{Name: "title", Type: String}}}}
	media := []Media{{Name: DefaultMediaName, Input: "static/images", Output: "/images", Storage: StorageRepo}, {Name: "guess", Input: "x", Storage: StorageRepo, Inferred: true}}
	out, err := WritePressroom(nil, cs, media)
	if err != nil {
		t.Fatal(err)
	}
	s, err := ParsePressroom(out)
	if err != nil || len(s.Media) != 1 || s.Media[0].Input != "static/images" || s.Collections[0].Name != "posts" {
		t.Fatalf("new file:\n%s\n%+v %v", out, s, err)
	}
	crlf := strings.ReplaceAll(writeBase, "\n", "\r\n")
	out, err = WritePressroom([]byte(crlf), cs, nil)
	if err != nil || strings.Count(string(out), "\n") != strings.Count(string(out), "\r\n") || !strings.HasSuffix(string(out), "extra: yes\r\n") {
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
