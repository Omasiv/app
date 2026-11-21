package frontmatter

import (
	"errors"
	"testing"
)

func TestSplit(t *testing.T) {
	tests := []struct {
		name, in    string
		format      Format
		block, body string
		bom, eol    string
		wantErr     bool
	}{
		{
			name:   "yaml",
			in:     "---\na: 1\n---\nhi\n",
			format: YAML,
			block:  "a: 1\n",
			body:   "hi\n",
			eol:    "\n",
		},
		{
			name:   "toml",
			in:     "+++\na = 1\n+++\nhi\n",
			format: TOML,
			block:  "a = 1\n",
			body:   "hi\n",
			eol:    "\n",
		},
		{
			name:   "crlf",
			in:     "---\r\na: 1\r\n---\r\nhi\r\n",
			format: YAML,
			block:  "a: 1\r\n",
			body:   "hi\r\n",
			eol:    "\r\n",
		},
		{
			name:   "bom",
			in:     "\xef\xbb\xbf---\na: 1\n---\n",
			format: YAML,
			block:  "a: 1\n",
			body:   "",
			bom:    "\xef\xbb\xbf",
			eol:    "\n",
		},
		{
			name:   "empty block",
			in:     "---\n---\nhi\n",
			format: YAML,
			block:  "",
			body:   "hi\n",
			eol:    "\n",
		},
		{
			name:   "json",
			in:     "{\"a\": {\"b\": \"}\"}}\nhi\n",
			format: JSON,
			block:  "{\"a\": {\"b\": \"}\"}}",
			body:   "hi\n",
			eol:    "\n",
		},
		{
			name:   "json multi-line",
			in:     "{\n  \"a\": \"\\\"}\"\n}\n\nhi\n",
			format: JSON,
			block:  "{\n  \"a\": \"\\\"}\"\n}",
			body:   "\nhi\n",
			eol:    "\n",
		},
		{
			name:   "none",
			in:     "# Title\n\ntext\n",
			format: None,
			block:  "",
			body:   "# Title\n\ntext\n",
			eol:    "\n",
		},
		{name: "empty file", in: "", format: None, block: "", body: "", eol: "\n"},
		{
			name:   "trailing space on delimiter",
			in:     "--- \na: 1\n---\n",
			format: YAML,
			block:  "a: 1\n",
			body:   "",
			eol:    "\n",
		},
		{
			name:   "close at end of file without newline",
			in:     "---\na: 1\n---",
			format: YAML,
			block:  "a: 1\n",
			body:   "",
			eol:    "\n",
		},
		{
			name:   "four dashes is not a delimiter",
			in:     "----\na: 1\n",
			format: None,
			block:  "",
			body:   "----\na: 1\n",
			eol:    "\n",
		},
		{
			name:   "shortcode is not json",
			in:     "{{< figure >}}\ntext\n",
			format: None,
			block:  "",
			body:   "{{< figure >}}\ntext\n",
			eol:    "\n",
		},
		{
			name:   "liquid tag is not json",
			in:     "{% include x %}\n",
			format: None,
			block:  "",
			body:   "{% include x %}\n",
			eol:    "\n",
		},
		{name: "empty json", in: "{}\nhi\n", format: JSON, block: "{}", body: "hi\n", eol: "\n"},
		{name: "toml not closed by yaml delimiter", in: "+++\na = 1\n---\n", wantErr: true},
		{name: "unclosed yaml", in: "---\na: 1\n", wantErr: true},
		{name: "unclosed json", in: "{\"a\": 1\n", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := split([]byte(tt.in))
			if tt.wantErr {
				if !errors.Is(err, ErrSyntax) {
					t.Fatalf("err = %v, want ErrSyntax", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if p.format != tt.format {
				t.Errorf("format = %v, want %v", p.format, tt.format)
			}
			if string(p.block) != tt.block {
				t.Errorf("block = %q, want %q", p.block, tt.block)
			}
			if string(p.body) != tt.body {
				t.Errorf("body = %q, want %q", p.body, tt.body)
			}
			if string(p.bom) != tt.bom {
				t.Errorf("bom = %q, want %q", p.bom, tt.bom)
			}
			if p.eol != tt.eol {
				t.Errorf("eol = %q, want %q", p.eol, tt.eol)
			}
			joined := string(
				p.bom,
			) + string(
				p.open,
			) + string(
				p.block,
			) + string(
				p.close,
			) + string(
				p.body,
			)
			if joined != tt.in {
				t.Errorf("parts join to %q, want the input %q", joined, tt.in)
			}
		})
	}
}

func TestParseBodyAndFormat(t *testing.T) {
	d, err := Parse([]byte("---\na: 1\n---\n\nhello\n"))
	if err != nil {
		t.Fatal(err)
	}
	if d.Format() != YAML || string(d.Body()) != "\nhello\n" {
		t.Fatalf("Format = %v, Body = %q", d.Format(), d.Body())
	}
	if _, err := Parse([]byte("---\na: 1\n")); !errors.Is(err, ErrSyntax) {
		t.Fatalf("unclosed block: err = %v, want ErrSyntax", err)
	}
}

// Callers must not be able to change the document through returned slices.
func TestParseCopiesItsInput(t *testing.T) {
	src := []byte("---\na: 1\n---\nhi\n")
	d, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	src[4] = 'z'
	d.Bytes()[5] = 'z'
	d.Body()[0] = 'z'
	if got := string(d.Bytes()); got != "---\na: 1\n---\nhi\n" {
		t.Fatalf("Bytes = %q after callers wrote to shared slices", got)
	}
}
