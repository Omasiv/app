package schema

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

// Tests for the findings of the whole-branch review (C1, I1 to I8).

var parsers = []struct {
	name   string
	parse  func([]byte) (Schema, error)
	prefix string // what comes before the collection's fields
	object string // a field that nests, less its fields
}{
	{
		"pressroom",
		ParsePressroom,
		"version: 1\ncollections:\n  - name: a\n    path: x\n",
		"type: object",
	},
	{
		"pages",
		ParsePagesCMS,
		"content:\n  - name: a\n    type: collection\n    path: x\n",
		"type: object",
	},
	{"decap", ParseDecap, "collections:\n  - name: a\n    folder: x\n", "widget: object"},
}

// C1: an anchor that contains itself must not recurse forever.
func TestAliasCycleIsAnError(t *testing.T) {
	for _, p := range parsers {
		src := p.prefix + "    fields: &f\n      - {name: o, " + p.object + ", fields: *f}\n"
		if _, err := p.parse([]byte(src)); !errors.Is(err, ErrConfig) ||
			!strings.Contains(err.Error(), "line ") {
			t.Errorf("%s: err = %v", p.name, err)
		}
	}
	list := "collections:\n  - name: a\n    folder: x\n    fields:\n      - &f {name: l, widget: list, field: *f}\n"
	if _, err := ParseDecap([]byte(list)); !errors.Is(err, ErrConfig) {
		t.Errorf("decap list of itself: %v", err)
	}
}

// C1: aliases that double the fields at every level must be refused early.
func TestAliasBombIsAnError(t *testing.T) {
	for _, p := range parsers {
		// Depth 4 and 25 aliases per level: about 16,000 fields from a 3 KB file.
		var b strings.Builder
		b.WriteString(
			"f0: &f0 [{name: a, " + strings.Replace(p.object, "object", "string", 1) + "}]\n",
		)
		for i := 1; i <= 3; i++ {
			fmt.Fprintf(&b, "f%d: &f%d [", i, i)
			for j := range 25 {
				fmt.Fprintf(&b, "{name: n%d, %s, fields: *f%d}, ", j, p.object, i-1)
			}
			b.WriteString("]\n")
		}
		src := b.String() + p.prefix + "    fields: *f3\n"
		_, err := p.parse([]byte(src))
		if !errors.Is(err, ErrConfig) || !strings.Contains(err.Error(), "fields") {
			t.Errorf("%s: err = %v", p.name, err)
		}
	}
	// Deeper than any real config: refused by depth, not by running out of memory.
	var b strings.Builder
	b.WriteString("f0: &f0 [{name: a, type: string}]\n")
	for i := 1; i <= 40; i++ {
		fmt.Fprintf(
			&b,
			"f%d: &f%d [{name: a, type: object, fields: *f%d}, {name: b, type: object, fields: *f%d}]\n",
			i,
			i,
			i-1,
			i-1,
		)
	}
	b.WriteString("version: 1\ncollections:\n  - {name: a, path: x, fields: *f40}\n")
	if _, err := ParsePressroom([]byte(b.String())); !errors.Is(err, ErrConfig) {
		t.Errorf("deep bomb: %v", err)
	}
}

// I1: paths and filenames must stay inside the site and the collection.
func TestValidatePathsAndFilenames(t *testing.T) {
	bad := []Collection{
		{Path: `content\posts`},
		{Path: `..\..\x`},
		{Path: `C:\Users\x`},
		{Path: "content/./posts"},
		{Path: "./content"},
		{Path: "a//b"},
		{Path: "."},
		{Path: "a/../b"},
		{Path: "/abs"},
		{Path: "a/"},
		{Path: "ok", Filename: "../../../{slug}.md"},
		{Path: "ok", Filename: "/etc/{slug}"},
		{Path: "ok", Filename: `..\{slug}.md`},
		{Path: "ok", Filename: "{slug}.md/../../z"},
		{Path: "ok", Filename: "a//{slug}.md"},
		{Path: "ok", Filename: "{slug}/"},
	}
	for _, c := range bad {
		c.Name = "c"
		if err := (Schema{Collections: []Collection{c}}).Validate(); !errors.Is(err, ErrConfig) {
			t.Errorf("path %q filename %q: err = %v", c.Path, c.Filename, err)
		}
	}
	good := []Collection{
		{Path: "content/posts"},
		{Path: "_posts", Filename: "{year}-{month}-{day}-{slug}.md"},
		{Path: "a.b/c d", Filename: "{slug}/index.md"},
		{Path: "x", Filename: ""},
	}
	for _, c := range good {
		c.Name = "c"
		if err := (Schema{Collections: []Collection{c}}).Validate(); err != nil {
			t.Errorf("path %q filename %q: %v", c.Path, c.Filename, err)
		}
	}
	// Through a parser: the config is refused, not cleaned up.
	for _, src := range []string{
		"collections:\n  - {name: a, folder: x, slug: '../../{{slug}}', fields: []}\n",
		"collections:\n  - {name: a, folder: x, extension: 'md/../../z', fields: []}\n",
		"collections:\n  - {name: a, folder: 'x/./y', fields: []}\n",
	} {
		if _, err := ParseDecap([]byte(src)); !errors.Is(err, ErrConfig) {
			t.Errorf("%q: err = %v", src, err)
		}
	}
	// A list of selects needs options as much as a select does.
	s := Schema{
		Collections: []Collection{
			{Name: "c", Path: "x", Fields: []Field{{Name: "f", Type: List, Of: Select}}},
		},
	}
	if err := s.Validate(); !errors.Is(err, ErrConfig) {
		t.Errorf("list of select without options: %v", err)
	}
}

// I2: YAML merge keys carry field settings.
func TestMergeKeys(t *testing.T) {
	decap := "base: &f {widget: boolean, required: false}\ntwo: &g {label: Shared}\ncollections:\n  - name: a\n    folder: x\n    fields:\n" +
		"      - {<<: *f, name: t}\n      - {<<: [*g, *f], name: u, required: true}\n"
	s, err := ParseDecap([]byte(decap))
	if err != nil {
		t.Fatal(err)
	}
	if got := shapes(s.Collections[0].Fields); !reflect.DeepEqual(
		got,
		[]string{"t: boolean", "u: boolean required"},
	) ||
		s.Collections[0].Fields[1].Label != "Shared" {
		t.Errorf("decap: %q, label %q", got, s.Collections[0].Fields[1].Label)
	}
	pages := "f: &f {type: boolean}\ncontent:\n  - name: a\n    type: collection\n    path: x\n    fields:\n      - {<<: *f, name: t}\n"
	if s, err = ParsePagesCMS([]byte(pages)); err != nil ||
		s.Collections[0].Fields[0].Type != Boolean {
		t.Errorf("pages: %+v, %v", s, err)
	}
	pressroom := "f: &f {type: number}\nversion: 1\ncollections:\n  - name: a\n    path: x\n    fields:\n      - {<<: *f, name: t}\n"
	if s, err = ParsePressroom([]byte(pressroom)); err != nil ||
		s.Collections[0].Fields[0].Type != Number {
		t.Errorf("pressroom: %+v, %v", s, err)
	}
	// A merge key that includes itself ends.
	loop := "version: 1\ncollections:\n  - name: a\n    path: x\n    fields:\n      - &m {<<: *m, name: t, type: string}\n"
	if _, err = ParsePressroom([]byte(loop)); err != nil && !errors.Is(err, ErrConfig) {
		t.Errorf("self merge: %v", err)
	}
}

// I3: what a content file holds cannot make inference fail.
func TestInferenceSurvivesOddKeys(t *testing.T) {
	site := fstest.MapFS{
		"content/posts/a.md": {
			Data: []byte("---\n\"\": x\ntitle: A\nmeta: {\"\": 1, ok: 2}\n---\n"),
		},
		"content/posts/b.md": yamlFile("title: B"),
	}
	s, err := Infer(site)
	if err != nil {
		t.Fatal(err)
	}
	if got := shapes(s.Collections[0].Fields); !reflect.DeepEqual(
		got,
		[]string{"title: string required", "meta: object {ok:number}", "body: markdown"},
	) {
		t.Errorf("fields: %q", got)
	}
	if len(s.Warnings) != 2 || !strings.Contains(s.Warnings[0], "empty") {
		t.Errorf("warnings: %q", s.Warnings)
	}
	// An adapter's bad proposal is not a config error: there is no config.
	bad := fakeAdapter{name: "bad", detect: true, cols: []Collection{{Name: "x", Path: "../x"}}}
	if _, err = InferWith(site, []Adapter{bad}); !errors.Is(err, ErrInfer) ||
		errors.Is(err, ErrConfig) {
		t.Errorf("invalid proposal: %v", err)
	}
}

// I4: the folder budget bounds the work and keeps what was already found.
func TestScanFolderBudget(t *testing.T) {
	post := yamlFile("title: T")
	bundles := fstest.MapFS{"content/docs/a.md": post, "content/news/a.md": post}
	for i := range maxScanDirs + 500 {
		bundles[fmt.Sprintf("content/blog/post-%04d/index.md", i)] = post
	}
	counting := &dirCountingFS{FS: bundles}
	cs, warnings, err := ScanCollections(counting, ScanOptions{Roots: []string{"content"}})
	want := []string{
		"content/blog blog {slug}/index.md",
		"content/docs docs {slug}.md",
		"content/news news {slug}.md",
	}
	if got := describe(cs); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("many bundles: %q, %v", got, err)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], fmt.Sprint(maxScanDirs)) ||
		counting.dirs > maxScanDirs+2 {
		t.Errorf(
			"many bundles: warnings %q, %d folders read (limit %d)",
			warnings,
			counting.dirs,
			maxScanDirs,
		)
	}

	images := fstest.MapFS{"content/posts/a.md": post}
	for i := range maxScanDirs + 500 {
		images[fmt.Sprintf("content/img/d%05d/x.png", i)] = &fstest.MapFile{}
	}
	counting = &dirCountingFS{FS: images}
	cs, _, err = ScanCollections(counting, ScanOptions{Roots: []string{"content"}})
	if got := describe(cs); err != nil ||
		!reflect.DeepEqual(got, []string{"content/posts posts {slug}.md"}) ||
		counting.dirs > maxScanDirs+2 {
		t.Errorf("many image folders: %q, %d folders read, %v", got, counting.dirs, err)
	}
}

// I5: body is the file body whatever the widget.
func TestBodyFieldIsTheFileBody(t *testing.T) {
	decap := "collections:\n  - name: a\n    folder: x\n    fields:\n      - {name: body, widget: text}\n      - {name: meta, widget: object, fields: [{name: body, widget: text}]}\n"
	s, err := ParseDecap([]byte(decap))
	if got := shapes(s.Collections[0].Fields); err != nil ||
		!reflect.DeepEqual(
			got,
			[]string{"body: markdown required", "meta: object {body:text required} required"},
		) {
		t.Errorf("decap: %q, %v", got, err)
	}
	pages := "content:\n  - name: a\n    type: collection\n    path: x\n    fields:\n      - {name: body, type: text}\n"
	s, err = ParsePagesCMS([]byte(pages))
	if got := shapes(s.Collections[0].Fields); err != nil ||
		!reflect.DeepEqual(got, []string{"body: markdown"}) {
		t.Errorf("pages: %q, %v", got, err)
	}
	odd := "collections:\n  - name: a\n    folder: x\n    fields:\n      - {name: body, widget: number}\n"
	s, err = ParseDecap([]byte(odd))
	if err != nil || len(s.Warnings) != 1 || !strings.Contains(s.Warnings[0], "body") {
		t.Errorf("number body: %+v, %v", s, err)
	}
}

// I6: mappings the first version got silently wrong.
func TestDecapMappings(t *testing.T) {
	src := `collections:
  - name: posts
    folder: content/posts
    path: '{{slug}}/index'
    fields:
      - {name: tags, widget: select, multiple: true, options: [a, b]}
      - {name: one, widget: select, options: [a, b], required: false}
      - name: blocks
        widget: list
        types:
          - {name: quote, widget: object, fields: [{name: text, widget: string}]}
  - {name: data, folder: data, extension: yml, fields: [{name: title}]}
  - {name: json, folder: data2, format: json, fields: [{name: title}]}
  - {name: fm, folder: data3, extension: yml, format: frontmatter, fields: [{name: title}]}
  - {name: odd, folder: notes, slug: '{{fields.title | lower}}-{{weekday}}', fields: [{name: title}]}
`
	s, err := ParseDecap([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"content/posts posts {slug}/index.md",
		"data3 fm {slug}.yml",
		"notes odd {fields.title | lower}-{weekday}.md",
	}
	if got := describe(s.Collections); !reflect.DeepEqual(got, want) {
		t.Fatalf("collections: %q", got)
	}
	if got := shapes(s.Collections[0].Fields); !reflect.DeepEqual(
		got,
		[]string{
			"tags: list of select [a b] required",
			"one: select [a b]",
			"blocks: raw required",
		},
	) {
		t.Errorf("fields: %q", got)
	}
	for _, w := range []string{`"blocks"`, `"data"`, `"json"`, "{fields.title | lower}", "{weekday}"} {
		if !strings.Contains(strings.Join(s.Warnings, "\n"), w) {
			t.Errorf("no warning mentions %s: %q", w, s.Warnings)
		}
	}
	if len(s.Warnings) != 4 {
		t.Errorf("%d warnings: %q", len(s.Warnings), s.Warnings)
	}
}

func TestPagesCMSMappings(t *testing.T) {
	src := `content:
  - name: posts
    type: collection
    path: content/posts
    filename: '{fields.slug}-{weekday}.md'
    fields:
      - {name: tags, type: select, options: {multiple: true, values: [a, b]}}
      - {name: seo, component: seo}
  - {name: data, type: collection, path: data, format: yaml, fields: [{name: title, type: string}]}
  - {name: byext, type: collection, path: data2, filename: '{primary}.json', fields: [{name: title, type: string}]}
`
	s, err := ParsePagesCMS([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if got := describe(s.Collections); !reflect.DeepEqual(
		got,
		[]string{"content/posts posts {fields.slug}-{weekday}.md"},
	) {
		t.Fatalf("collections: %q", got)
	}
	if got := shapes(s.Collections[0].Fields); !reflect.DeepEqual(
		got,
		[]string{"tags: list of select [a b]", "seo: raw"},
	) {
		t.Errorf("fields: %q", got)
	}
	for _, w := range []string{`"seo"`, `"data"`, `"byext"`, "{fields.slug}", "{weekday}"} {
		if !strings.Contains(strings.Join(s.Warnings, "\n"), w) {
			t.Errorf("no warning mentions %s: %q", w, s.Warnings)
		}
	}
}

// I7: a config with nothing to edit does not leave the app empty.
func TestLoadConfigWithoutCollections(t *testing.T) {
	post := yamlFile("title: A")
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	tests := []struct {
		name, path, config string
		warnings           int
	}{
		{"empty .pages.yml", ".pages.yml", "", 1},
		{"media only", ".pages.yml", "media: {input: static}\n", 1},
		{
			"decap with only files",
			"admin/config.yml",
			"collections:\n  - name: pages\n    files:\n      - {name: about, file: about.md, fields: []}\n",
			2,
		}, // + about.md doesn't exist yet
		{"pressroom.yml with no collections", "pressroom.yml", "version: 1\ncollections: []\n", 1},
	}
	for _, tt := range tests {
		s, err := Load(fstest.MapFS{tt.path: file(tt.config), "content/posts/a.md": post})
		if err != nil {
			t.Errorf("%s: %v", tt.name, err)
			continue
		}
		if s.Source != SourceInferred || s.Generator != "generic" || len(s.Collections) != 1 ||
			s.SourcePath != "" {
			t.Errorf("%s: %+v", tt.name, s)
		}
		if len(s.Warnings) != tt.warnings || !strings.Contains(s.Warnings[0], tt.path) {
			t.Errorf("%s: warnings %q", tt.name, s.Warnings)
		}
	}
}

// I8: Jekyll sub-folders hold entries of their collection.
func TestJekyllSubfolders(t *testing.T) {
	site := fstest.MapFS{
		"_config.yml":                 {Data: []byte("collections: {recipes: {}}\n")},
		"_posts/2020/2020-01-01-a.md": yamlFile("title: A\nold: true"),
		"_posts/2026-01-01-b.md":      yamlFile("title: B"),
		"_recipes/desserts/cake.md":   yamlFile("title: Cake"),
	}
	s, err := Infer(site)
	want := []string{"_posts posts {year}-{month}-{day}-{slug}.md", "_recipes recipes {slug}.md"}
	if got := describe(s.Collections); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("collections: %q, %v", got, err)
	}
	if got := shapes(s.Collections[0].Fields); !reflect.DeepEqual(
		got,
		[]string{"title: string required", "old: boolean", "body: markdown"},
	) {
		t.Errorf("posts fields: %q", got)
	}
}
