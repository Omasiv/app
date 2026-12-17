package frontmatter

import "testing"

// Saving a form sets every field, changed or not. A value that is already
// there must not be rewritten: rewriting would drop comments and restyle it.
func TestSetSameValueChangesNothing(t *testing.T) {
	tests := []struct {
		src, key string
		value    any
	}{
		{
			"---\nauthor:\n  name: Sid  # me\n  x: 1\nn: 1\n---\n",
			"author",
			map[string]any{"name": "Sid", "x": int64(1)},
		},
		{"---\ntags: [a,\n  b]  # two\nn: 1\n---\n", "tags", []any{"a", "b"}},
		{"---\ntags:\n  # why\n  - a\n\n  - b\n---\n", "tags", []string{"a", "b"}},
		{"---\ndesc: >-\n  folded\n  text\n---\n", "desc", "folded text"},
		{"---\ntitle:   'x'   # c\n---\n", "title", "x"},
		{"---\nn: 0x1F\n---\n", "n", 31},
		{"---\ndate: 2026-01-01\n---\n", "date", "2026-01-01"},
		{"---\ndate: \"2026-01-01\"\n---\n", "date", Plain("2026-01-01")},
		{"---\ne:\n---\n", "e", nil},
		{"+++\ntags = [\n  \"a\",  # first\n]\n+++\n", "tags", []any{"a"}},
		{"+++\nn = 1_000\n+++\n", "n", 1000},
	}
	for _, tt := range tests {
		d := mustParse(t, tt.src)
		if err := d.Set(tt.key, tt.value); err != nil {
			t.Errorf("%q: Set(%q, %#v): %v", tt.src, tt.key, tt.value, err)
		}
		if got := string(d.Bytes()); got != tt.src {
			t.Errorf(
				"Set(%q, %#v) with the value already there rewrote the file:\ngot  %q\nwant %q",
				tt.key,
				tt.value,
				got,
				tt.src,
			)
		}
	}
}

// "..." ends a YAML document. It is not part of the last key.
func TestYAMLDocumentEndMarkerIsKept(t *testing.T) {
	const src = "---\ntitle: a\ntags:\n  - x\n...\n---\nbody\n"
	d := mustParse(t, src)
	if err := d.Set("tags", []any{"z"}); err != nil {
		t.Fatal(err)
	}
	if got, want := string(d.Bytes()), "---\ntitle: a\ntags:\n  - z\n...\n---\nbody\n"; got != want {
		t.Errorf("Set: got %q, want %q", got, want)
	}
	if err := d.Set("new", "v"); err != nil {
		t.Fatal(err)
	}
	if got, want := string(d.Bytes()), "---\ntitle: a\ntags:\n  - z\nnew: v\n...\n---\nbody\n"; got != want {
		t.Errorf("new key: got %q, want %q", got, want)
	}
	if err := d.Delete("new"); err != nil {
		t.Fatal(err)
	}
	if err := d.Delete("tags"); err != nil {
		t.Fatal(err)
	}
	if got, want := string(d.Bytes()), "---\ntitle: a\n...\n---\nbody\n"; got != want {
		t.Errorf("Delete: got %q, want %q", got, want)
	}
}
