package frontmatter

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"
)

// setIn puts span between two other keys, sets key and returns the new span.
func setIn(t *testing.T, span, key string, value any) string {
	t.Helper()
	const head, tail = "---\nfirst: 1\n", "last: [x]\n---\nbody\n"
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

func TestSetList(t *testing.T) {
	tests := []struct {
		old   string
		value any
		want  string
	}{
		{"tags: [a, b]  # c\n", []any{"a", "b", "x y"}, "tags: [a, b, x y]  # c\n"},
		{"tags:\n  - a\n  - b\n", []any{"a"}, "tags:\n  - a\n"},
		{"tags:\n- a\n- b\n", []any{"a", "c"}, "tags:\n- a\n- c\n"},
		{"tags: [a]\n", []any{}, "tags: []\n"},
		{"tags: [a]\n", []any{"a, b", "true"}, "tags: [\"a, b\", \"true\"]\n"},
		{"tags: x\n", []any{"a", "b"}, "tags:\n  - a\n  - b\n"},
		// Items that stay keep their exact text; new ones follow the first item's quoting.
		{
			"tags: [hugo, 'static sites', \"how-to\"]\n",
			[]string{"how-to", "new", "hugo"},
			"tags: [\"how-to\", new, hugo]\n",
		},
		{
			"tags: [\"astro\", \"blogging\"]\n",
			[]any{"astro", "new"},
			"tags: [\"astro\", \"new\"]\n",
		},
		{"tags: ['astro']\n", []any{"it's"}, "tags: ['it''s']\n"},
		{
			"tags: [a]\n",
			[]any{"x]y", "p,q", "k: v", "#c"},
			"tags: [\"x]y\", \"p,q\", \"k: v\", \"#c\"]\n",
		},
		{"tags: []\n", []any{"a"}, "tags: [a]\n"},
		{"tags: [a]\n", []any{"a", "yes"}, "tags: [a, \"yes\"]\n"},
		{"tags:\n  - a\n", []any{"a", "on"}, "tags:\n  - a\n  - \"on\"\n"},
		{"nums: [1, 2]\n", []any{int64(1), int64(3), true, 2.5}, "nums: [1, 3, true, 2.5]\n"},
		{
			"tags:\n  - a  # first\n  - \"b\"\n",
			[]any{"b", "c", "a"},
			"tags:\n  - \"b\"\n  - c\n  - a  # first\n",
		},
		{"tags:\n    - 'a'\n", []any{"a", "b"}, "tags:\n    - 'a'\n    - 'b'\n"},
		{"tags:   # the tags\n  - a\n", []any{"z"}, "tags:   # the tags\n  - z\n"},
		{"tags:\n  - a\n", []any{}, "tags: []\n"},
		{
			"dates: [2026-01-01]\n",
			[]any{Plain("2026-01-01"), Plain("2026-02-02")},
			"dates: [2026-01-01, 2026-02-02]\n",
		},
	}
	for _, tt := range tests {
		key, _, _ := strings.Cut(tt.old, ":")
		if got := setIn(t, tt.old, key, tt.value); got != tt.want {
			t.Errorf("%q <- %#v:\ngot  %q\nwant %q", tt.old, tt.value, got, tt.want)
		}
	}
}

func TestSetMapReplacesSpan(t *testing.T) {
	got := setIn(
		t,
		"nested:\n  author: sid\n  draft: false\n",
		"nested",
		map[string]any{"author": "amy"},
	)
	if want := "nested:\n  author: amy\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	got = setIn(t, "nested: x\n", "nested", map[string]any{
		"b": []any{
			"x",
			map[string]any{"k": int64(1)},
		}, "a": Plain("2026-01-01"), "c": "2026-01-01", "d": map[string]any{},
	})
	want := "nested:\n  a: 2026-01-01\n  b:\n    - x\n    - k: 1\n  c: \"2026-01-01\"\n  d: {}\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSetMultiLineString(t *testing.T) {
	got := setIn(t, "desc: old\n", "desc", "line 1\nline 2\n")
	if want := "desc: |\n  line 1\n  line 2\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSetBlockScalarRemovesAllOldLines(t *testing.T) { // Review Focus 2
	src := fixtures(t)["edge/block-scalar.md"]
	d, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Set("description", "short"); err != nil {
		t.Fatal(err)
	}
	old := "description: |\n  First paragraph of the description.\n\n  # This line is text, not a comment.\n  Last line.\n"
	if !bytes.Contains(src, []byte(old)) {
		t.Fatal("fixture changed: update this test")
	}
	want := bytes.Replace(src, []byte(old), []byte("description: short\n"), 1)
	if !bytes.Equal(d.Bytes(), want) {
		t.Errorf("got:\n%s\nwant:\n%s", d.Bytes(), want)
	}
}

func TestSetAnchoredValueIsRefused(t *testing.T) { // Review Focus 5
	src := fixtures(t)["edge/anchors.md"]
	d, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Set("base", "y"); !errors.Is(err, ErrUnsafeEdit) {
		t.Fatalf("Set(base): err = %v, want ErrUnsafeEdit", err)
	}
	if err := d.Delete("base"); !errors.Is(err, ErrUnsafeEdit) {
		t.Fatalf("Delete(base): err = %v, want ErrUnsafeEdit", err)
	}
	if !bytes.Equal(d.Bytes(), src) {
		t.Fatalf("document changed by a refused edit:\n%s", d.Bytes())
	}
	if err := d.Set("copy", "y"); err != nil {
		t.Fatal(err)
	}
	want := bytes.Replace(
		src,
		[]byte("copy: *b\n"),
		[]byte("copy: \"y\"\n"),
		1,
	) // y is a bool to YAML 1.1 parsers
	if !bytes.Equal(d.Bytes(), want) {
		t.Errorf("got:\n%s\nwant:\n%s", d.Bytes(), want)
	}
}

func TestSetNewKey(t *testing.T) {
	tests := []struct {
		name, in string
		key      string
		value    any
		want     string
	}{
		{
			"after trailing comments",
			"---\na: 1\n\n# trailing\n---\n",
			"b",
			"x",
			"---\na: 1\n\n# trailing\nb: x\n---\n",
		},
		{"into an empty block", "---\n---\n", "b", "x", "---\nb: x\n---\n"},
		{"no frontmatter yet", "# Title\n", "title", "T", "---\ntitle: T\n---\n# Title\n"},
		{"empty file", "", "title", "T", "---\ntitle: T\n---\n"},
		{
			"no frontmatter, CRLF",
			"# Title\r\ntext\r\n",
			"title",
			"T",
			"---\r\ntitle: T\r\n---\r\n# Title\r\ntext\r\n",
		},
		{
			"no frontmatter, BOM stays first",
			"\xef\xbb\xbf# Title\n",
			"title",
			"T",
			"\xef\xbb\xbf---\ntitle: T\n---\n# Title\n",
		},
		{
			"CRLF block",
			"---\r\na: 1\r\n---\r\n",
			"tags",
			[]any{"x", "no"},
			"---\r\na: 1\r\ntags:\r\n  - x\r\n  - \"no\"\r\n---\r\n",
		},
		{"key that needs quotes", "---\na: 1\n---\n", "a: b", "x", "---\na: 1\n\"a: b\": x\n---\n"},
		{
			"string that looks like a date",
			"---\na: 1\n---\n",
			"date",
			"2026-01-01",
			"---\na: 1\ndate: \"2026-01-01\"\n---\n",
		},
		{
			"plain date",
			"---\na: 1\n---\n",
			"date",
			Plain("2026-01-01"),
			"---\na: 1\ndate: 2026-01-01\n---\n",
		},
		{
			"key that a merge brings in gets its own line",
			"---\nb: &b\n  a: 1\n<<: *b\n---\n",
			"a",
			int64(2),
			"---\nb: &b\n  a: 1\n<<: *b\na: 2\n---\n",
		},
	}
	for _, tt := range tests {
		d := mustParse(t, tt.in)
		if err := d.Set(tt.key, tt.value); err != nil {
			t.Errorf("%s: %v", tt.name, err)
			continue
		}
		if got := string(d.Bytes()); got != tt.want {
			t.Errorf("%s:\ngot  %q\nwant %q", tt.name, got, tt.want)
		}
		if d.Format() != YAML {
			t.Errorf("%s: Format = %v, want YAML", tt.name, d.Format())
		}
	}
}

func TestNew(t *testing.T) {
	d, err := New(YAML)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Set("title", "T"); err != nil {
		t.Fatal(err)
	}
	d.SetBody([]byte("hi\n"))
	if got, want := string(d.Bytes()), "---\ntitle: T\n---\nhi\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	for _, f := range []Format{None, JSON, Format(99)} {
		if _, err := New(f); !errors.Is(err, ErrUnsupported) {
			t.Errorf("New(%v): err = %v, want ErrUnsupported", f, err)
		}
	}
}

func TestDelete(t *testing.T) {
	d := mustParse(t, "---\na: 1\n# about b\nb:\n  - x\n\nc: 3\n---\nbody\n")
	if err := d.Delete("b"); err != nil {
		t.Fatal(err)
	}
	if got, want := string(d.Bytes()), "---\na: 1\n# about b\n\nc: 3\n---\nbody\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if _, ok := d.Fields()["b"]; ok || !reflect.DeepEqual(d.Keys(), []string{"a", "c"}) {
		t.Errorf("after Delete: Fields = %v, Keys = %v", d.Fields(), d.Keys())
	}
	before := string(d.Bytes())
	if err := d.Delete("missing"); err != nil || string(d.Bytes()) != before {
		t.Errorf("Delete(missing): err = %v, doc = %q", err, d.Bytes())
	}
	for _, k := range []string{"a", "c"} {
		if err := d.Delete(k); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := string(d.Bytes()), "---\n# about b\n\n---\nbody\n"; got != want {
		t.Errorf("after deleting every key: %q, want %q", got, want)
	}

	// A key that only a merge provides has no lines of its own to delete.
	m := mustParse(t, "---\nb: &b\n  a: 1\n<<: *b\n---\n")
	for _, k := range []string{"a", "<<"} {
		if err := m.Delete(k); !errors.Is(err, ErrUnsupported) {
			t.Errorf("Delete(%q): err = %v, want ErrUnsupported", k, err)
		}
	}
	n := mustParse(t, "# none\n")
	if err := n.Delete("x"); err != nil || string(n.Bytes()) != "# none\n" {
		t.Errorf("Delete on a file without frontmatter: err = %v, doc = %q", err, n.Bytes())
	}
}

func TestSetBody(t *testing.T) {
	d := mustParse(t, "---\ntitle: \"x\"  # c\n---\nold\n")
	body := []byte("new body\n\n---\n\nmore\n")
	d.SetBody(body)
	body[0] = 'X' // the document keeps its own copy
	if got, want := string(d.Bytes()), "---\ntitle: \"x\"  # c\n---\nnew body\n\n---\n\nmore\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if string(d.Body()) != "new body\n\n---\n\nmore\n" || d.Fields()["title"] != "x" {
		t.Errorf("Body = %q, Fields = %v", d.Body(), d.Fields())
	}
}

func TestSetNestedPlainAndBadValues(t *testing.T) {
	d := mustParse(t, "---\na: 1\n---\n")
	for _, v := range []any{[]any{struct{}{}}, map[string]any{"k": []any{make(chan int)}}, []int{1}} {
		if err := d.Set("a", v); !errors.Is(err, ErrUnsupported) {
			t.Errorf("Set(%#v): err = %v, want ErrUnsupported", v, err)
		}
	}
	if err := d.Set("a", []any{Plain("[oops")}); !errors.Is(err, ErrUnsafeEdit) {
		t.Errorf("list with broken plain text: err = %v, want ErrUnsafeEdit", err)
	}
	if got := string(d.Bytes()); got != "---\na: 1\n---\n" {
		t.Errorf("document changed: %q", got)
	}
}
