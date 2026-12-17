package frontmatter

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func mustParse(t *testing.T, src string) *Doc {
	t.Helper()
	d, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestSetScalarKeepsEverythingElse(t *testing.T) {
	d := mustParse(
		t,
		"---\ntitle: \"Post 1\"   # keep me\ndate: 2026-01-01\ntags: [a, b]\n---\nbody\n",
	)
	if err := d.Set("title", "Post 1 edited"); err != nil {
		t.Fatal(err)
	}
	want := "---\ntitle: \"Post 1 edited\"   # keep me\ndate: 2026-01-01\ntags: [a, b]\n---\nbody\n"
	if got := string(d.Bytes()); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	if got := d.Fields()["title"]; got != "Post 1 edited" {
		t.Errorf("Fields()[title] = %v", got)
	}
}

func TestSetScalarQuoting(t *testing.T) {
	tests := []struct {
		old   string
		value any
		want  string
	}{
		{`t: old`, "new", `t: new`},
		{`t: 'old'`, "it's", `t: 'it''s'`},
		{`t: "old"`, `say "hi"`, `t: "say \"hi\""`},
		{`t: old`, "true", `t: "true"`},
		{`t: old`, "2026", `t: "2026"`},
		{`t: old`, "null", `t: "null"`},
		{`t: old`, "a: b", `t: "a: b"`},
		{`t: old`, "#tag", `t: "#tag"`},
		{`t: old`, " padded ", `t: " padded "`},
		{`t: old`, "", `t: ""`},
		{`t: old`, "x # y", `t: "x # y"`},
		{`t: old`, "[x", `t: "[x"`},
		{`t: old`, "- x", `t: "- x"`},
		{`t: old`, "*x", `t: "*x"`},
		{`t: old`, "a\tb", `t: "a\tb"`},
		{`t: 'old'`, "a\tb", `t: "a\tb"`},
		{`t: old`, "2026-02-01", `t: "2026-02-01"`}, // was a string, stays a string
		{`t: old`, "yes", `t: "yes"`},               // a bool to YAML 1.1 parsers (Hugo, Jekyll)
		{`t: old`, "Off", `t: "Off"`},
		{`t: old`, "1:30", `t: "1:30"`}, // a number to YAML 1.1 parsers
		{`t: old`, "yesterday", `t: yesterday`},
		{`t: old`, "naïve café", `t: naïve café`},
		{`título: "old"  # c`, "new", `título: "new"  # c`},
		{`"quoted key": old # c`, "new", `"quoted key": new # c`},
		{`d: 2026-01-01`, "2026-02-01", `d: 2026-02-01`},
		{`d: 2026-01-01`, "not a date", `d: not a date`},
		{`d: old`, Plain("2026-02-01"), `d: 2026-02-01`},
		{`n: 3`, int64(4), `n: 4`},
		{`n: 3`, 5, `n: 5`},
		{`n: 3`, 2.5, `n: 2.5`},
		{`b: false`, true, `b: true`},
		{`e:`, "x", `e: x`},
		{`e:   # c`, "x", `e: x   # c`},
		{`e: x`, nil, `e: null`},
		{`e: ~`, nil, `e: ~`}, // already null: left as written
		{`t: old   `, "new", `t: new   `},
	}
	for _, tt := range tests {
		key, _, _ := strings.Cut(strings.Trim(tt.old, `"`), ":")
		key = strings.Trim(key, `"`)
		d := mustParse(t, "---\nfirst: 1\n"+tt.old+"\nlast: [x]\n---\nbody\n")
		if err := d.Set(key, tt.value); err != nil {
			t.Errorf("%q <- %#v: %v", tt.old, tt.value, err)
			continue
		}
		want := "---\nfirst: 1\n" + tt.want + "\nlast: [x]\n---\nbody\n"
		if got := string(d.Bytes()); got != want {
			t.Errorf("%q <- %#v:\ngot  %q\nwant %q", tt.old, tt.value, got, want)
		}
		wantValue := tt.value
		if p, ok := wantValue.(Plain); ok {
			wantValue = string(p)
		}
		if !sameJSON(d.Fields()[key], wantValue) {
			t.Errorf("%q <- %#v: reads back as %#v", tt.old, tt.value, d.Fields()[key])
		}
	}
}

// A multi-line value cannot be patched in place: the whole span is rewritten.
func TestSetScalarOverMultiLineValue(t *testing.T) {
	d := mustParse(t, "---\na: 1\ndesc: \"first\n  second\"\nz: 2\n---\n")
	if err := d.Set("desc", "short"); err != nil {
		t.Fatal(err)
	}
	if got, want := string(d.Bytes()), "---\na: 1\ndesc: \"short\"\nz: 2\n---\n"; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestSetKeepsCRLF(t *testing.T) { // Review Focus 1
	src := fixtures(t)["edge/crlf.md"]
	d, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Set("title", "Changed"); err != nil {
		t.Fatal(err)
	}
	out := d.Bytes()
	if bytes.Contains(bytes.ReplaceAll(out, []byte("\r\n"), nil), []byte("\n")) {
		t.Errorf("output has a bare \\n: %q", out)
	}
	want := bytes.Replace(src, []byte(`"Saved on Windows"`), []byte(`"Changed"`), 1)
	if !bytes.Equal(out, want) {
		t.Errorf("got  %q\nwant %q", out, want)
	}
}

func TestSetFailureLeavesDocUnchanged(t *testing.T) {
	src := "---\ntitle: old\nn: 1\n---\nbody\n"
	tests := []struct {
		name  string
		key   string
		value any
		want  error
	}{
		{"plain text that is not valid YAML", "title", Plain("[unclosed"), ErrUnsafeEdit},
		{"plain text that reads back as something else", "title", Plain("x # y"), ErrUnsafeEdit},
		{"plain text with a line break", "title", Plain("a\nb: 2"), ErrUnsafeEdit},
		{"a value type Set does not know", "title", struct{}{}, ErrUnsupported},
		{"a number JSON cannot hold", "n", math_Inf(), ErrUnsupported},
		{"an empty key", "", "x", ErrUnsupported},
	}
	for _, tt := range tests {
		d := mustParse(t, src)
		before := d.Fields()
		if err := d.Set(tt.key, tt.value); !errors.Is(err, tt.want) {
			t.Errorf("%s: err = %v, want %v", tt.name, err, tt.want)
		}
		if string(d.Bytes()) != src || !reflect.DeepEqual(d.Fields(), before) {
			t.Errorf("%s: document changed: %q", tt.name, d.Bytes())
		}
	}
}

func TestSetOnUneditableSpans(t *testing.T) {
	for _, src := range []string{
		"---\n{a: 1, b: 2}\n---\n",          // all keys on one line
		"---\nb: &b\n  a: 1\n<<: *b\n---\n", // a comes from a merge; "<<" itself
	} {
		d := mustParse(t, src)
		key := "a"
		if strings.Contains(src, "<<") {
			key = "<<"
		}
		if err := d.Set(key, "x"); !errors.Is(err, ErrUnsupported) {
			t.Errorf("%q: Set(%q) err = %v, want ErrUnsupported", src, key, err)
		}
		if string(d.Bytes()) != src {
			t.Errorf("%q: document changed", src)
		}
	}
}

// goldenOp is one step of testdata/edits/<case>/edit.json.
type goldenOp struct {
	Op    string  `json:"op"` // set, delete, body
	Key   string  `json:"key"`
	Value any     `json:"value"`
	Plain *string `json:"plain"` // set: write this text unquoted instead of Value
}

func TestGoldenEdits(t *testing.T) {
	cases, err := filepath.Glob("testdata/edits/*")
	if err != nil || len(cases) == 0 {
		t.Fatalf("no golden cases: %v", err)
	}
	for _, dir := range cases {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			read := func(name string) []byte {
				b, err := os.ReadFile(filepath.Join(dir, name))
				if err != nil {
					t.Fatal(err)
				}
				return b
			}
			var ops []goldenOp
			if err := json.Unmarshal(read("edit.json"), &ops); err != nil {
				t.Fatal(err)
			}
			d, err := Parse(read("in.md"))
			if err != nil {
				t.Fatal(err)
			}
			for _, op := range ops {
				if err := applyGoldenOp(d, op); err != nil {
					t.Fatalf("%+v: %v", op, err)
				}
			}
			if want := read("want.md"); !bytes.Equal(d.Bytes(), want) {
				t.Errorf("got:\n%s\nwant:\n%s", d.Bytes(), want)
			}
		})
	}
}

// Setting a table or dotted key to the value it has is a no-op, though it cannot be edited.
func TestSetUnchangedTOMLTable(t *testing.T) {
	src := "+++\ntitle = \"x\"\nmenu.main.weight = 1\n[params]\n  a = 1\n[[resources]]\n  src = \"a.jpg\"\n+++\nBody\n"
	d, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range d.Fields() {
		if err := d.Set(k, v); err != nil {
			t.Fatalf("Set(%q, unchanged) = %v", k, err)
		}
	}
	if string(d.Bytes()) != src {
		t.Fatalf("changed:\n%s", d.Bytes())
	}
	if err := d.Set("params", map[string]any{"a": int64(2)}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("changing a table = %v, want ErrUnsupported", err)
	}
}
