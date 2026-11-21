package frontmatter

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// C1: yaml.v3 counts a bare \r, U+0085, U+2028 and U+2029 as line breaks.
// Spans must use the same lines, and nothing may panic.
func TestYAMLUnusualLineBreaks(t *testing.T) {
	for _, src := range []string{
		"---\r\r\ntitle: x\r\r\ndate: y\r\r\ntags: z\r\r\n---\r\r\nbody\r\r\n",
		"---\na: 1\r\rb: 2\n---\n",
		"---\na: \"x\u2028\u2028y\"\nb: 1\n---\n",
		"---\na: \"x\u0085y\"\nb: 1\nc: 2\n---\n",
		"---\n0:\r\r \n---",
	} {
		d, err := Parse([]byte(src))
		if err != nil {
			if !errors.Is(err, ErrSyntax) {
				t.Errorf("%q: err = %v, want nil or ErrSyntax", src, err)
			}
			continue
		}
		for _, k := range append(d.Keys(), "title", "new") {
			e := mustParse(t, src)
			if err := e.Set(k, "changed"); err != nil {
				if string(e.Bytes()) != src {
					t.Errorf("%q: failed Set(%q) changed the document", src, k)
				}
				continue
			}
			if got := mustParse(t, string(e.Bytes())).Fields()[k]; got != "changed" {
				t.Errorf("%q: Set(%q) reads back as %#v", src, k, got)
			}
		}
	}
	// With the right lines, an edit next to a value holding U+2028 works and touches one line.
	d := mustParse(t, "---\na: \"x\u2028y\"\nb: 1\nc: 2\n---\n")
	if err := d.Set("b", 5); err != nil {
		t.Fatal(err)
	}
	if got, want := string(d.Bytes()), "---\na: \"x\u2028y\"\nb: 5\nc: 2\n---\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// C2: a file that ends right after the closing delimiter has no line ending there.
func TestSetBodyAfterUnterminatedDelimiter(t *testing.T) {
	tests := []struct{ src, body, want string }{
		{"---\na: 1\n---", "hello\n", "---\na: 1\n---\nhello\n"},
		{"+++\na = 1\n+++", "hello\n", "+++\na = 1\n+++\nhello\n"},
		{"---\r\na: 1\r\n---", "hello\r\n", "---\r\na: 1\r\n---\r\nhello\r\n"},
		{"{\"a\":1}", "hello\n", "{\"a\":1}\nhello\n"},
		{"---\na: 1\n---", "", "---\na: 1\n---"},
		{"---\na: 1\n---\n", "hello", "---\na: 1\n---\nhello"},
	}
	for _, tt := range tests {
		d := mustParse(t, tt.src)
		before := d.Fields()
		d.SetBody([]byte(tt.body))
		if got := string(d.Bytes()); got != tt.want {
			t.Errorf("%q + body %q:\ngot  %q\nwant %q", tt.src, tt.body, got, tt.want)
			continue
		}
		re, err := Parse(d.Bytes())
		if err != nil {
			t.Errorf("%q: result does not parse: %v", tt.src, err)
		} else if string(re.Body()) != tt.body || !reflect.DeepEqual(re.Fields(), before) {
			t.Errorf("%q: reads back with Body %q, Fields %v", tt.src, re.Body(), re.Fields())
		}
	}
}

// C3, C4, I4: where a key's lines end, written out by hand. These are the
// oracle for the span code: the fixture property test trusts spans, so
// something else has to check them.
func TestSpanEndsByHand(t *testing.T) {
	type want struct {
		key        string
		start, end int
	}
	tests := []struct {
		name  string
		codec codec
		lines []string
		want  []want
	}{
		{"toml: multi-line string whose last line looks like a comment", tomlCodec{}, []string{
			`desc = """`, `hello`, `# heading"""`, `title = "x"`,
		}, []want{{"desc", 0, 3}, {"title", 3, 4}}},
		{
			"toml: literal multi-line string, indented comment-like last line, then real comments",
			tomlCodec{},
			[]string{
				`desc = '''`, `  # heading'''`, ``, `# real comment`, `title = "x"`,
			},
			[]want{{"desc", 0, 2}, {"title", 4, 5}},
		},
		{"toml: array whose last line carries a comment", tomlCodec{}, []string{
			`tags = [`, `  "a",`, `] # done`, `# next`, `n = 1`,
		}, []want{{"tags", 0, 3}, {"n", 4, 5}}},
		{
			"yaml: quoted scalar continued on an unindented line that looks like a comment",
			yamlCodec{},
			[]string{
				`title: "one`, `# two"`, `next: 1`,
			},
			[]want{{"title", 0, 2}, {"next", 2, 3}},
		},
		{"yaml: single-quoted scalar with a blank line, then a real comment", yamlCodec{}, []string{
			`title: 'one`, ``, `# it''s two'`, `# real`, `next: 1`,
		}, []want{{"title", 0, 3}, {"next", 4, 5}}},
		{"yaml: nested quoted scalar ending on a comment-like line", yamlCodec{}, []string{
			`a:`, `  b: "x`, `# y"`, `c: 1`,
		}, []want{{"a", 0, 3}, {"c", 3, 4}}},
		{"yaml: indented comment after a one-line value is not the value's", yamlCodec{}, []string{
			`t: old`, `  # note`, `n: 1`,
		}, []want{{"t", 0, 1}, {"n", 2, 3}}},
		{"yaml: indented block, comment about the next key", yamlCodec{}, []string{
			`  t: old`, `  # about n`, `  n: 1`,
		}, []want{{"t", 0, 1}, {"n", 2, 3}}},
		{"yaml: trailing comment after a list", yamlCodec{}, []string{
			`tags:`, `  - a`, `  # - b`, `  - c`, `  # trailing`, `n: 1`,
		}, []want{{"tags", 0, 4}, {"n", 5, 6}}},
		{
			"yaml: block scalar keeps deeper comment-like text, not a comment at the key's indent",
			yamlCodec{},
			[]string{
				`  d: |`, `    text`, `    # still text`, `  # about n`, `  n: 1`,
			},
			[]want{{"d", 0, 3}, {"n", 4, 5}},
		},
		{"yaml: nested block scalar last in a map", yamlCodec{}, []string{
			`a:`, `  b: |`, `    text`, `    # text`, `  # comment`, `c: 1`,
		}, []want{{"a", 0, 4}, {"c", 5, 6}}},
		{"yaml: block scalar as the last list item", yamlCodec{}, []string{
			`l:`, `  - |`, `    text`, `    # text`, `# comment`, `c: 1`,
		}, []want{{"l", 0, 4}, {"c", 5, 6}}},
	}
	for _, tt := range tests {
		spans, err := tt.codec.spans([]byte(strings.Join(tt.lines, "\n") + "\n"))
		if err != nil {
			t.Errorf("%s: %v", tt.name, err)
			continue
		}
		var got []want
		for _, s := range spans {
			got = append(got, want{s.key, s.start, s.end})
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s:\nspans = %+v\nwant    %+v", tt.name, got, tt.want)
		}
	}
}

// C3, C4: the edits themselves must leave no piece of the old value behind.
func TestEditsLeaveNoOrphanLines(t *testing.T) {
	tests := []struct {
		src      string
		set, del string // result after Set(key, "new") and after Delete(key)
		key      string
	}{
		{
			"+++\ndesc = \"\"\"\nhello\n# heading\"\"\"\ntitle = \"x\"\n+++\nbody\n",
			"+++\ndesc = \"new\"\ntitle = \"x\"\n+++\nbody\n", "+++\ntitle = \"x\"\n+++\nbody\n", "desc",
		},
		{
			"---\ntitle: \"one\n# two\"\nnext: 1\n---\nbody\n",
			"---\ntitle: \"new\"\nnext: 1\n---\nbody\n", "---\nnext: 1\n---\nbody\n", "title",
		},
		{
			"---\nt: old\n  # note\nn: 1\n---\n",
			"---\nt: new\n  # note\nn: 1\n---\n", "---\n  # note\nn: 1\n---\n", "t",
		},
		{
			"---\n  t: old\n  # about n\n  n: 1\n---\n",
			"---\n  t: new\n  # about n\n  n: 1\n---\n", "---\n  # about n\n  n: 1\n---\n", "t",
		},
	}
	for _, tt := range tests {
		d := mustParse(t, tt.src)
		if err := d.Set(tt.key, "new"); err != nil {
			t.Errorf("%q: Set: %v", tt.src, err)
		} else if got := string(d.Bytes()); got != tt.set {
			t.Errorf("Set on %q:\ngot  %q\nwant %q", tt.src, got, tt.set)
		}
		d = mustParse(t, tt.src)
		if err := d.Delete(tt.key); err != nil {
			t.Errorf("%q: Delete: %v", tt.src, err)
		} else if got := string(d.Bytes()); got != tt.del {
			t.Errorf("Delete on %q:\ngot  %q\nwant %q", tt.src, got, tt.del)
		}
	}
}

// I1: numbers from a JavaScript front end arrive as float64.
func TestFloatsAreWrittenPlainly(t *testing.T) {
	tests := []struct {
		src   string
		value any
		want  string
	}{
		{"---\nviews: 10\n---\n", float64(1000000), "---\nviews: 1000000\n---\n"},
		{"---\nviews: 10\n---\n", float64(1234567), "---\nviews: 1234567\n---\n"},
		{"---\nviews: 10\n---\n", 0.00001, "---\nviews: 0.00001\n---\n"},
		{"---\nviews: 10\n---\n", -2.5, "---\nviews: -2.5\n---\n"},
		{"---\nrating: 4.5\n---\n", float64(5), "---\nrating: 5.0\n---\n"},
		{"---\nl: [1]\n---\n", []any{float64(1000000), 0.5}, "---\nl: [1000000, 0.5]\n---\n"},
		{
			"---\nm: x\n---\n",
			map[string]any{"views": float64(3000000), "f": 0.25},
			"---\nm:\n  f: 0.25\n  views: 3000000\n---\n",
		},
		{"---\na: 1\n---\n", 1e300, ""},
		{"+++\nweight = 3\n+++\n", float64(4), "+++\nweight = 4\n+++\n"},
		{"+++\nweight = 3\n+++\n", float64(1000000), "+++\nweight = 1000000\n+++\n"},
		{"+++\nratio = 1.5\n+++\n", float64(2), "+++\nratio = 2.0\n+++\n"},
		{"+++\nratio = 1.5\n+++\n", 0.00001, "+++\nratio = 0.00001\n+++\n"},
		{"+++\nl = [1]\n+++\n", []any{float64(2), 0.5}, "+++\nl = [2, 0.5]\n+++\n"},
	}
	for _, tt := range tests {
		d := mustParse(t, tt.src)
		key := d.Keys()[0]
		if err := d.Set(key, tt.value); err != nil {
			t.Errorf("%q <- %v: %v", tt.src, tt.value, err)
			continue
		}
		got := string(d.Bytes())
		if tt.want != "" && got != tt.want {
			t.Errorf("%q <- %v:\ngot  %q\nwant %q", tt.src, tt.value, got, tt.want)
		}
		if strings.Contains(got, "e+0") || strings.Contains(got, "e-0") {
			t.Errorf("%q <- %v: exponent form written: %q", tt.src, tt.value, got)
		}
		if !sameJSON(d.Fields()[key], tt.value) {
			t.Errorf("%q <- %v: reads back as %#v", tt.src, tt.value, d.Fields()[key])
		}
	}
}

// I2: Ruby's YAML (Jekyll) and other YAML 1.1 parsers read these as numbers,
// booleans, null or symbols. As values and as keys they must be quoted.
func TestStringsOtherParsersMisreadAreQuoted(t *testing.T) {
	for _, s := range []string{"1,000", "1,5", "1,000.5", "-1,000", "1_000", ":sym", "nO", "oN", "yEs", "tRue", "fALSE", "nULL", "~", "Y", "n"} {
		d := mustParse(t, "---\nt: old\n---\n")
		if err := d.Set("t", s); err != nil {
			t.Errorf("Set(t, %q): %v", s, err)
		} else if got, want := string(d.Bytes()), "---\nt: \""+s+"\"\n---\n"; got != want {
			t.Errorf("value %q: got %q, want %q", s, got, want)
		}
		d = mustParse(t, "---\nt: old\n---\n")
		if err := d.Set(s, "v"); err != nil {
			t.Errorf("Set(%q, v): %v", s, err)
		} else if got, want := string(d.Bytes()), "---\nt: old\n\""+s+"\": v\n---\n"; got != want {
			t.Errorf("key %q: got %q, want %q", s, got, want)
		}
	}
	for _, s := range []string{"1000 words", "a, b", "now", "yesterday", "note: x"[:4], "v1.2", "3 things"} {
		d := mustParse(t, "---\nt: old\n---\n")
		if err := d.Set("t", s); err != nil || string(d.Bytes()) != "---\nt: "+s+"\n---\n" {
			t.Errorf("ordinary text %q should stay unquoted: err = %v, doc = %q", s, err, d.Bytes())
		}
	}
}

// I5: TOML dates come back as written, and can be edited in the same form.
func TestTOMLDatesAsWritten(t *testing.T) {
	d := tomlDoc(
		t,
		"date = 2026-01-01 10:00:00Z\nfrac = 2026-01-01T10:00:00.50+05:30\nlower = 2026-01-01t10:00:00z\nday = 2026-01-01\n[extra]\nwhen = 2026-02-02 08:00:00\n[extra.deep]\nat = 08:00:00.250\n[[list]]\nd = 2026-03-03 09:00:00Z\n",
	)
	want := map[string]any{
		"date": "2026-01-01 10:00:00Z", "frac": "2026-01-01T10:00:00.50+05:30", "lower": "2026-01-01t10:00:00z", "day": "2026-01-01",
		"extra": map[string]any{
			"when": "2026-02-02 08:00:00",
			"deep": map[string]any{"at": "08:00:00.250"},
		},
		"list": []any{
			map[string]any{"d": "2026-03-03T09:00:00Z"},
		}, // inside an array table: normalised
	}
	if got := d.Fields(); !reflect.DeepEqual(got, want) {
		t.Errorf("Fields = %#v\nwant     %#v", got, want)
	}
	if err := d.Set("date", "2026-03-01 10:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(d.Bytes()), "\ndate = 2026-03-01 10:00:00Z\n") ||
		d.Fields()["date"] != "2026-03-01 10:00:00Z" {
		t.Errorf("after Set: %q", d.Bytes())
	}
}
