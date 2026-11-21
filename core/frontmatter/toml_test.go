package frontmatter

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func tomlDoc(t *testing.T, block string) *Doc {
	t.Helper()
	return mustParse(t, "+++\n"+block+"+++\nbody\n")
}

func TestTOMLFields(t *testing.T) {
	d := tomlDoc(t, `title = "Post"   # keep
date = 2026-01-01
updated = 2026-01-02T10:30:00Z
local = 2026-01-02T10:30:00
at = 10:30:00
draft = false
weight = 3
ratio = 1.5
tags = ["a", "b"]
point = { x = 1, y = 2 }
a.b = "dotted"
[params]
author = "sid"
[params.deep]
k = true
[[menu]]
name = "main"
`)
	want := map[string]any{
		"title": "Post", "date": "2026-01-01", "updated": "2026-01-02T10:30:00Z", "local": "2026-01-02T10:30:00",
		"at": "10:30:00", "draft": false, "weight": int64(3), "ratio": 1.5, "tags": []any{"a", "b"},
		"point":  map[string]any{"x": int64(1), "y": int64(2)},
		"a":      map[string]any{"b": "dotted"},
		"params": map[string]any{"author": "sid", "deep": map[string]any{"k": true}},
		"menu":   []any{map[string]any{"name": "main"}},
	}
	if got := d.Fields(); !reflect.DeepEqual(got, want) {
		t.Errorf("Fields = %#v\nwant     %#v", got, want)
	}
	wantKeys := []string{
		"title",
		"date",
		"updated",
		"local",
		"at",
		"draft",
		"weight",
		"ratio",
		"tags",
		"point",
		"a",
		"params",
		"menu",
	}
	if got := d.Keys(); !reflect.DeepEqual(got, wantKeys) {
		t.Errorf("Keys = %v\nwant   %v", got, wantKeys)
	}
}

func TestTOMLSpans(t *testing.T) {
	block := strings.Join([]string{
		`title = "x"  # c`, // 0
		``,                 // 1
		`# about tags`,     // 2
		`tags = [`,         // 3
		`  "a",`,           // 4
		`  # inner`,        // 5
		`]`,                // 6
		`text = """`,       // 7
		`# not a comment`,  // 8
		``,                 // 9
		`end"""`,           // 10
		`a.b = 1`,          // 11
		`a.c = 2`,          // 12
		``,                 // 13
		`  # about params`, // 14
		`[params]`,         // 15
		`author = "sid"`,   // 16
		`[params.deep]`,    // 17
		`[[menu]]`,         // 18
		`name = "m"`,       // 19
	}, "\n") + "\n"
	want := []keySpan{
		{key: "title", start: 0, end: 1, editable: true},
		{key: "tags", start: 3, end: 7, editable: true},
		{key: "text", start: 7, end: 11, editable: true},
		{key: "a", start: 11, end: 12},
		{key: "params", start: 15, end: 16, table: true},
		{key: "menu", start: 18, end: 19, table: true},
	}
	got, err := tomlCodec{}.spans([]byte(block))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("spans = %+v\nwant    %+v", got, want)
	}
	if at := (tomlCodec{}).insertLine([]byte(block)); at != 13 {
		t.Errorf("insertLine = %d, want 13 (after the last root pair)", at)
	}
}

func tomlSet(t *testing.T, span, key string, value any) string {
	t.Helper()
	const head, tail = "+++\nfirst = 1\n", "last = [\"x\"]\n\n[params]\nk = 1\n+++\nbody\n"
	d := mustParse(t, head+span+tail)
	if err := d.Set(key, value); err != nil {
		t.Fatalf("Set(%q, %#v) on %q: %v", key, value, span, err)
	}
	out := string(d.Bytes())
	if !strings.HasPrefix(out, head) || !strings.HasSuffix(out, tail) {
		t.Fatalf("Set(%q) on %q changed lines outside the span: %q", key, span, out)
	}
	if !sameJSON(d.Fields()[key], unplain(value)) {
		t.Errorf("Set(%q, %#v) on %q reads back as %#v", key, value, span, d.Fields()[key])
	}
	return out[len(head) : len(out)-len(tail)]
}

func TestTOMLSet(t *testing.T) {
	tests := []struct {
		old   string
		value any
		want  string
	}{
		{"title = \"Post\"   # keep\n", "New", "title = \"New\"   # keep\n"},
		{"title = 'Post'\n", "it's", "title = \"it's\"\n"},
		{"title = 'Post' # c\n", "plain", "title = 'plain' # c\n"},
		{"title = 'C:\\path'\n", "D:\\other", "title = 'D:\\other'\n"},
		{
			"title = \"Post\"#c\n",
			"say \"hi\" \\ there",
			"title = \"say \\\"hi\\\" \\\\ there\"#c\n",
		},
		{"title   =   \"Post\"\n", "tab\there", "title   =   \"tab\\there\"\n"},
		{"title = \"Post\"\n", "bell\a", "title = \"bell\\u0007\"\n"},
		{"title = \"Post\"\n", "two\nlines", "title = \"two\\nlines\"\n"},
		{"title = \"a # not a comment\" # real\n", "x", "title = \"x\" # real\n"},
		{"\"quoted = key\" = \"v\" # c\n", "x", "\"quoted = key\" = \"x\" # c\n"},
		{"title = \"\"\"\nmulti\nline\"\"\"\n", "one", "title = \"one\"\n"},
		{"title = '''one line''' # c\n", "x", "title = \"x\" # c\n"},
		{"date = 2026-01-01\n", Plain("2026-02-01"), "date = 2026-02-01\n"},
		{"date = 2026-01-01\n", "2026-02-01", "date = 2026-02-01\n"},
		{"date = 2026-01-01 # d\n", "2026-02-01T08:00:00Z", "date = 2026-02-01T08:00:00Z # d\n"},
		{"date = 2026-01-01\n", "soon", "date = \"soon\"\n"},
		{"title = \"Post\"\n", "2026-02-01", "title = \"2026-02-01\"\n"},
		{"tags = [\"a\", \"b\"]  # t\n", []any{"a"}, "tags = [\"a\"]  # t\n"},
		{"tags = [\n  \"a\",\n  \"b\",\n]\n", []any{"c"}, "tags = [\"c\"]\n"},
		{"tags = [\"a\"]\n", []any{}, "tags = []\n"},
		{"tags = [\"a\"]\n", []string{"x", "y z"}, "tags = [\"x\", \"y z\"]\n"},
		{"draft = false\n", true, "draft = true\n"},
		{"weight = 3\n", 10, "weight = 10\n"},
		{"ratio = 1.5\n", 2.0, "ratio = 2.0\n"},
		{"ratio = 1.5\n", 0.25, "ratio = 0.25\n"},
		{
			"point = { x = 1 }\n",
			map[string]any{"y": int64(2), "x": []any{"a", map[string]any{"odd key": true}}},
			"point = { x = [\"a\", { \"odd key\" = true }], y = 2 }\n",
		},
		{"point = { x = 1 }\n", map[string]any{}, "point = {}\n"},
	}
	for _, tt := range tests {
		key := strings.TrimSpace(tt.old[:strings.Index(tt.old, " =")])
		if strings.HasPrefix(tt.old, `"`) {
			key = "quoted = key"
		}
		if got := tomlSet(t, tt.old, key, tt.value); got != tt.want {
			t.Errorf("%q <- %#v:\ngot  %q\nwant %q", tt.old, tt.value, got, tt.want)
		}
	}
}

func TestTOMLNewKeyStaysAtRoot(t *testing.T) { // Review Focus 3
	tests := []struct {
		name, in string
		key      string
		value    any
		want     string
	}{
		{
			"before the first table", "+++\ntitle = \"x\"\n\n[params]\nauthor = \"sid\"\n+++\n", "draft", true,
			"+++\ntitle = \"x\"\ndraft = true\n\n[params]\nauthor = \"sid\"\n+++\n",
		},
		{
			"block starts with a table", "+++\n[params]\nauthor = \"sid\"\n+++\n", "draft", true,
			"+++\ndraft = true\n[params]\nauthor = \"sid\"\n+++\n",
		},
		{
			"no tables", "+++\ntitle = \"x\"\n# trailing\n+++\n", "tags",
			[]any{"a"},
			"+++\ntitle = \"x\"\ntags = [\"a\"]\n# trailing\n+++\n",
		},
		{"empty block", "+++\n+++\nbody\n", "title", "T", "+++\ntitle = \"T\"\n+++\nbody\n"},
		{
			"key that needs quotes",
			"+++\na = 1\n+++\n",
			"my key",
			"v",
			"+++\na = 1\n\"my key\" = \"v\"\n+++\n",
		},
		{
			"CRLF",
			"+++\r\na = 1\r\n\r\n[t]\r\nb = 2\r\n+++\r\n",
			"c",
			int64(3),
			"+++\r\na = 1\r\nc = 3\r\n\r\n[t]\r\nb = 2\r\n+++\r\n",
		},
	}
	for _, tt := range tests {
		d := mustParse(t, tt.in)
		before := d.Fields()
		if err := d.Set(tt.key, tt.value); err != nil {
			t.Errorf("%s: %v", tt.name, err)
			continue
		}
		if got := string(d.Bytes()); got != tt.want {
			t.Errorf("%s:\ngot  %q\nwant %q", tt.name, got, tt.want)
		}
		after := d.Fields()
		if !sameJSON(after[tt.key], tt.value) {
			t.Errorf("%s: %q is not a root key: %#v", tt.name, tt.key, after)
		}
		delete(after, tt.key)
		if !reflect.DeepEqual(after, before) {
			t.Errorf("%s: other fields changed: %#v", tt.name, after)
		}
	}
	d, err := New(TOML)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Set("title", "T"); err != nil || string(d.Bytes()) != "+++\ntitle = \"T\"\n+++\n" {
		t.Errorf("New(TOML): err = %v, doc = %q", err, d.Bytes())
	}
}

func TestTOMLDelete(t *testing.T) {
	d := tomlDoc(t, "a = 1\n# about b\nb = [\n  1,\n]\n\nc = 3\n[t]\nk = 1\n")
	if err := d.Delete("b"); err != nil {
		t.Fatal(err)
	}
	if got, want := string(d.Bytes()), "+++\na = 1\n# about b\n\nc = 3\n[t]\nk = 1\n+++\nbody\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTOMLUnsupported(t *testing.T) {
	src := "+++\ntitle = \"x\"\na.b = 1\n[params]\nauthor = \"sid\"\n[[menu]]\nname = \"m\"\n+++\n"
	edits := map[string]func(*Doc) error{
		"set a table":           func(d *Doc) error { return d.Set("params", map[string]any{"x": int64(1)}) },
		"delete an array table": func(d *Doc) error { return d.Delete("menu") },
		"set a dotted key":      func(d *Doc) error { return d.Set("a", int64(1)) },
		"delete a dotted key":   func(d *Doc) error { return d.Delete("a") },
		"TOML has no null":      func(d *Doc) error { return d.Set("title", nil) },
		"null inside a list":    func(d *Doc) error { return d.Set("title", []any{nil}) },
	}
	for name, edit := range edits {
		d := mustParse(t, src)
		if err := edit(d); !errors.Is(err, ErrUnsupported) {
			t.Errorf("%s: err = %v, want ErrUnsupported", name, err)
		}
		if string(d.Bytes()) != src {
			t.Errorf("%s: document changed: %q", name, d.Bytes())
		}
	}
	d := mustParse(t, src)
	if err := d.Set("title", Plain("not toml")); !errors.Is(err, ErrUnsafeEdit) ||
		string(d.Bytes()) != src {
		t.Errorf("broken plain text: err = %v, doc = %q", err, d.Bytes())
	}
}

func TestTOMLSyntaxErrors(t *testing.T) {
	for name, block := range map[string]string{
		"missing value": "a =\n", "duplicate key": "a = 1\na = 2\n", "unclosed string": "a = \"x\n", "yaml in a toml block": "a: 1\n",
	} {
		if _, err := Parse([]byte("+++\n" + block + "+++\n")); !errors.Is(err, ErrSyntax) {
			t.Errorf("%s: err = %v, want ErrSyntax", name, err)
		}
	}
}

func TestTOMLFixtureFields(t *testing.T) {
	d, err := Parse(fixtures(t)["hugo/content/posts/toml-post.md"])
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"title": "Deploying with GitHub Actions", "date": "2026-02-20T14:00:00Z", "publishDate": "2026-02-21",
		"draft": true, "description": "Build and deploy on every push.", "tags": []any{"hugo", "ci"},
		"aliases": []any{"/blog/deploy/", "/2026/deploy-actions/"}, "weight": int64(5),
		"params": map[string]any{"author": "Sid", "toc": true, "cover": "images/actions.png"},
		"menu": map[string]any{
			"main": []any{map[string]any{"name": "Deploying", "weight": int64(30)}},
		},
	}
	if got := d.Fields(); !reflect.DeepEqual(got, want) {
		t.Errorf("Fields = %#v\nwant     %#v", got, want)
	}
	z, err := Parse(fixtures(t)["zola/content/blog/first.md"])
	if err != nil {
		t.Fatal(err)
	}
	if got := z.Fields()["updated"]; got != "2026-05-10T08:15:00+02:00" {
		t.Errorf("zola updated = %#v", got)
	}
	if got := z.Fields()["extra"].(map[string]any)["lead"]; got != "A multi-line string\nwith two lines." {
		t.Errorf("zola extra.lead = %#v", got)
	}
}
