package frontmatter

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func yamlDoc(t *testing.T, block string) *Doc {
	t.Helper()
	d, err := Parse([]byte("---\n" + block + "---\nbody\n"))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestYAMLFields(t *testing.T) {
	d := yamlDoc(t, `title: "Post 1"   # keep me
date: 2026-01-01
updated: 2026-01-02T10:30:00Z
draft: false
weight: 3
rating: 4.5
tags: [a, b]
nested:
  author: sid
empty:
`)
	want := map[string]any{
		"title": "Post 1", "date": "2026-01-01", "updated": "2026-01-02T10:30:00Z",
		"draft": false, "weight": int64(3), "rating": 4.5, "tags": []any{"a", "b"},
		"nested": map[string]any{"author": "sid"}, "empty": nil,
	}
	if got := d.Fields(); !reflect.DeepEqual(got, want) {
		t.Errorf("Fields = %#v\nwant     %#v", got, want)
	}
	wantKeys := []string{
		"title",
		"date",
		"updated",
		"draft",
		"weight",
		"rating",
		"tags",
		"nested",
		"empty",
	}
	if got := d.Keys(); !reflect.DeepEqual(got, wantKeys) {
		t.Errorf("Keys = %v, want %v", got, wantKeys)
	}
}

func TestYAMLFieldTypes(t *testing.T) {
	tests := []struct {
		line string
		want any
	}{
		{`v: plain text`, "plain text"},
		{`v: 'single'`, "single"},
		{`v: "2026-01-01"`, "2026-01-01"}, // a quoted date is just a string
		{`v: 2026-01-05 18:42:10 +0100`, "2026-01-05 18:42:10 +0100"},
		{`v: -7`, int64(-7)},
		{`v: 0x1F`, int64(31)},
		{`v: 1e3`, 1000.0},
		{`v: .inf`, ".inf"}, // not representable in JSON: keep the text
		{`v: .nan`, ".nan"},
		{`v: ~`, nil},
		{`v: null`, nil},
		{`v: yes`, "yes"}, // YAML 1.2: not a bool
		{`v: True`, true},
		{`v: !!binary aGk=`, "aGk="},
		{`v: !custom thing`, "thing"},
		{`v: []`, []any{}},
		{`v: {}`, map[string]any{}},
		{
			`v: [1, [2, x], {k: true}]`,
			[]any{int64(1), []any{int64(2), "x"}, map[string]any{"k": true}},
		},
		{`v: {1: a, true: b}`, map[string]any{"1": "a", "true": "b"}},
		{"v: |\n  line 1\n\n  # text\n", "line 1\n\n# text\n"},
		{"v: >-\n  folded\n  text\n", "folded text"},
	}
	for _, tt := range tests {
		d := yamlDoc(t, tt.line+"\n")
		if got := d.Fields()["v"]; !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%q: got %#v, want %#v", tt.line, got, tt.want)
		}
	}
}

func TestYAMLAliasesAndMergeKeys(t *testing.T) {
	d := yamlDoc(t, `base: &b
  x: 1
  y: 2
copy: *b
merged:
  <<: *b
  y: 3
<<: *b
`)
	want := map[string]any{
		"base":   map[string]any{"x": int64(1), "y": int64(2)},
		"copy":   map[string]any{"x": int64(1), "y": int64(2)},
		"merged": map[string]any{"x": int64(1), "y": int64(3)},
		"x":      int64(1), "y": int64(2),
	}
	if got := d.Fields(); !reflect.DeepEqual(got, want) {
		t.Errorf("Fields = %#v\nwant     %#v", got, want)
	}
	// Keys lists what is written in the file, not what a merge brings in.
	if got, want := d.Keys(), []string{"base", "copy", "merged"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Keys = %v, want %v", got, want)
	}
}

func TestYAMLEmptyBlocks(t *testing.T) {
	for _, block := range []string{"", "\n", "# only a comment\n", "\n# c\n\n"} {
		d := yamlDoc(t, block)
		if len(d.Fields()) != 0 || len(d.Keys()) != 0 {
			t.Errorf("block %q: Fields = %v, Keys = %v, want none", block, d.Fields(), d.Keys())
		}
	}
	d, err := Parse([]byte("# no frontmatter\n"))
	if err != nil {
		t.Fatal(err)
	}
	if d.Fields() == nil || len(d.Fields()) != 0 || len(d.Keys()) != 0 {
		t.Errorf("None: Fields = %#v, Keys = %v, want empty", d.Fields(), d.Keys())
	}
}

func TestFieldsReturnsACopy(t *testing.T) {
	d := yamlDoc(t, "tags: [a]\nnested:\n  k: v\n")
	f := d.Fields()
	f["tags"].([]any)[0] = "changed"
	f["nested"].(map[string]any)["k"] = "changed"
	f["new"] = 1
	want := map[string]any{"tags": []any{"a"}, "nested": map[string]any{"k": "v"}}
	if got := d.Fields(); !reflect.DeepEqual(got, want) {
		t.Errorf("Fields = %#v after a caller changed an earlier result", got)
	}
}

func spansOf(t *testing.T, block string) []keySpan {
	t.Helper()
	s, err := yamlCodec{}.spans([]byte(block))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestYAMLSpans(t *testing.T) {
	block := strings.Join([]string{
		"title: x",          // 0
		"# about tags",      // 1
		"tags:",             // 2
		"  - a",             // 3
		"  # inner",         // 4
		"  - b",             // 5
		"",                  // 6
		"body: |",           // 7
		"  line",            // 8
		"",                  // 9
		"  # not a comment", // 10
		"last: 1",           // 11
	}, "\n") + "\n"
	want := []keySpan{
		{key: "title", start: 0, end: 1, editable: true},
		{key: "tags", start: 2, end: 6, editable: true},
		{key: "body", start: 7, end: 11, editable: true},
		{key: "last", start: 11, end: 12, editable: true},
	}
	if got := spansOf(t, block); !reflect.DeepEqual(got, want) {
		t.Errorf("spans = %+v\nwant    %+v", got, want)
	}
	// The same block saved with CRLF has the same spans.
	if got := spansOf(t, strings.ReplaceAll(block, "\n", "\r\n")); !reflect.DeepEqual(got, want) {
		t.Errorf("CRLF spans = %+v\nwant         %+v", got, want)
	}
}

func TestYAMLSpanEnds(t *testing.T) {
	tests := []struct {
		name, block string
		want        []keySpan
	}{
		{
			"trailing comment and blank lines are not in the last span",
			"a: 1\n\n# trailing\n\n",
			[]keySpan{{key: "a", start: 0, end: 1, editable: true}},
		},
		{
			"an indented trailing comment is not part of a list",
			"a:\n  - x\n  # indented\nb: 2\n",
			[]keySpan{
				{key: "a", start: 0, end: 2, editable: true},
				{key: "b", start: 3, end: 4, editable: true},
			},
		},
		{
			"leading comment is before the first span",
			"# head\n\na: 1\n",
			[]keySpan{{key: "a", start: 2, end: 3, editable: true}},
		},
		{
			"unindented list under its key",
			"tags:\n- a\n- b\nz: 1\n",
			[]keySpan{
				{key: "tags", start: 0, end: 3, editable: true},
				{key: "z", start: 3, end: 4, editable: true},
			},
		},
		{
			"merge key has a span but is not editable",
			"a: &a\n  x: 1\n<<: *a\nb: 2\n",
			[]keySpan{
				{key: "a", start: 0, end: 2, editable: true},
				{key: "<<", start: 2, end: 3},
				{key: "b", start: 3, end: 4, editable: true},
			},
		},
		{
			"flow mapping on one line cannot be patched by line",
			"{a: 1, b: 2}\n",
			[]keySpan{{key: "a", start: 0, end: 1}, {key: "b", start: 0, end: 1}},
		},
	}
	for _, tt := range tests {
		if got := spansOf(t, tt.block); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s:\nspans = %+v\nwant    %+v", tt.name, got, tt.want)
		}
	}
}

func TestYAMLSyntaxErrors(t *testing.T) {
	blocks := map[string]string{
		"unclosed flow list":    "a: [1\n",
		"top level is a list":   "- a\n- b\n",
		"top level is a scalar": "just text\n",
		"duplicate key":         "a: 1\na: 2\n",
		"unknown alias":         "a: *nope\n",
		"self-referencing":      "a: &a [*a]\n",
		"map as a key":          "? {x: 1}\n: v\n",
		"tab indentation":       "a:\n\tb: 1\n",
	}
	for name, block := range blocks {
		_, err := Parse([]byte("---\n" + block + "---\n"))
		if !errors.Is(err, ErrSyntax) {
			t.Errorf("%s: err = %v, want ErrSyntax", name, err)
		}
	}
}

// A small file must not be able to make Parse build a huge value ("billion laughs").
func TestYAMLAliasExpansionIsBounded(t *testing.T) {
	var b strings.Builder
	b.WriteString("a0: &a0 [x, x, x, x, x, x, x, x, x, x]\n")
	for i := 1; i < 12; i++ {
		prev := "*a" + string(rune('0'+(i-1)%10)) + strings.Repeat("_", (i-1)/10)
		name := "a" + string(rune('0'+i%10)) + strings.Repeat("_", i/10)
		b.WriteString(
			name + ": &" + name + " [" + strings.TrimSuffix(
				strings.Repeat(prev+", ", 10),
				", ",
			) + "]\n",
		)
	}
	_, err := Parse([]byte("---\n" + b.String() + "---\n"))
	if !errors.Is(err, ErrSyntax) {
		t.Fatalf("err = %v, want ErrSyntax", err)
	}
}

func TestYAMLFixtureFields(t *testing.T) {
	f := fixtures(t)
	d, err := Parse(f["hugo/content/posts/yaml-post.md"])
	if err != nil {
		t.Fatal(err)
	}
	got := d.Fields()
	want := map[string]any{
		"title": "Getting Started with Hugo", "date": "2026-01-12T09:30:00+01:00", "lastmod": "2026-02-03",
		"draft": false, "slug": "getting-started",
		"description": "A short tour: install, create a site, add a theme.",
		"tags":        []any{"hugo", "static-sites", "how-to"},
		"categories":  []any{"Tutorials", "Hugo"},
		"author": map[string]any{
			"name":  "Sid",
			"links": map[string]any{"mastodon": "https://example.social/@sid"},
		},
		"weight":      int64(10),
		"cover":       map[string]any{"image": "images/cover.jpg", "alt": "A laptop on a desk"},
		"x_legacy_id": int64(4821),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Fields = %#v\nwant     %#v", got, want)
	}
	// Every YAML fixture decodes, including CRLF, BOM, block scalars and anchors.
	for name, src := range f {
		if _, err := Parse(src); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
