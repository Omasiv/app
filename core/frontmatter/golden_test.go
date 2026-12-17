package frontmatter

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixturesDir = "../../spec/fixtures"

// fixtures returns every Markdown file under spec/fixtures, keyed by its path there.
func fixtures(t testing.TB) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	err := filepath.WalkDir(fixturesDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".md") || d.Name() == "README.md" {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(fixturesDir, p)
		out[filepath.ToSlash(rel)] = b
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) < 13 {
		t.Fatalf("found %d fixture files, want at least 13: is %s missing?", len(out), fixturesDir)
	}
	return out
}

func TestFixturesRoundTripUnchanged(t *testing.T) {
	for name, src := range fixtures(t) {
		d, err := Parse(src)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if !bytes.Equal(d.Bytes(), src) {
			t.Errorf("%s: Bytes() differs from the file", name)
		}
	}
}

// The edge fixtures only test anything if they still have their odd bytes.
func TestEdgeFixturesKeepTheirBytes(t *testing.T) {
	f := fixtures(t)
	if b := f["edge/crlf.md"]; !bytes.Contains(b, []byte("\r\n")) ||
		bytes.Contains(bytes.ReplaceAll(b, []byte("\r\n"), nil), []byte("\n")) {
		t.Error("edge/crlf.md must use CRLF on every line")
	}
	if !bytes.HasPrefix(f["edge/bom.md"], []byte("\xef\xbb\xbf---")) {
		t.Error("edge/bom.md must start with a UTF-8 BOM")
	}
	formats := map[string]Format{
		"edge/shortcode-first.md":             None,
		"edge/no-frontmatter.md":              None,
		"edge/crlf.md":                        YAML,
		"edge/bom.md":                         YAML,
		"hugo/content/posts/toml-post.md":     TOML,
		"hugo/content/posts/json-post.md":     JSON,
		"zola/content/blog/first.md":          TOML,
		"jekyll/_posts/2026-01-05-welcome.md": YAML,
	}
	for name, want := range formats {
		d, err := Parse(f[name])
		if err != nil {
			t.Errorf("%s: %v", name, err)
		} else if d.Format() != want {
			t.Errorf("%s: Format = %v, want %v", name, d.Format(), want)
		}
	}
}

// Every editable key of every fixture: an edit or a delete may only touch
// that key's own lines. This is hard rule 5 ("never mangle user files")
// checked across all the real-world-shaped files at once.
func TestFixtureEditsTouchOnlyTheKeySpan(t *testing.T) {
	edits := 0
	for name, src := range fixtures(t) {
		d, err := Parse(src)
		if err != nil {
			t.Fatal(name, err)
		}
		c := codecFor(d.Format())
		if c == nil {
			continue
		}
		spans, err := c.spans(d.p.block)
		if err != nil {
			t.Fatal(name, err)
		}
		lines := splitLines(src)
		offset := len(splitLines(d.p.open)) // lines before the block
		for _, s := range spans {
			if !s.editable {
				continue
			}
			head := bytes.Join(lines[:offset+s.start], nil)
			tail := bytes.Join(lines[offset+s.end:], nil)
			check := func(op string, edit func(*Doc) error) {
				e, _ := Parse(src)
				if err := edit(e); err != nil {
					if name == "edge/anchors.md" && s.key == "base" {
						return // refused: another key aliases it
					}
					t.Errorf("%s: %s %q: %v", name, op, s.key, err)
					return
				}
				edits++
				out := e.Bytes()
				if !bytes.HasPrefix(out, head) || !bytes.HasSuffix(out, tail) ||
					len(out) < len(head)+len(tail) {
					t.Errorf("%s: %s %q changed lines outside the key:\n%s", name, op, s.key, out)
				}
			}
			check("Set", func(e *Doc) error { return e.Set(s.key, "changed") })
			check("Set list", func(e *Doc) error { return e.Set(s.key, []any{"a", "b"}) })
			check("Delete", func(e *Doc) error { return e.Delete(s.key) })
		}
	}
	if edits < 150 {
		t.Errorf("only %d edits ran: the fixtures or spans are not what this test expects", edits)
	}
}
