package frontmatter

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Plain is a value written unquoted, exactly as given. Use it for dates:
// Set("date", Plain("2026-01-01")) writes date: 2026-01-01, where a string
// would be quoted to keep it a string.
type Plain string

var (
	// ErrUnsafeEdit: the edit was not applied because the result would not
	// read back as the old fields plus the change.
	ErrUnsafeEdit = errors.New("frontmatter: edit would change other content")
	// ErrReadOnly: JSON frontmatter can be read but not edited.
	ErrReadOnly = errors.New("frontmatter: format is read-only")
	// ErrUnsupported: this key or value cannot be edited (see ADR 0006).
	ErrUnsupported = errors.New("frontmatter: unsupported edit")
)

// keySpan locates one top-level key inside the block.
type keySpan struct {
	key        string
	start, end int  // line indexes into the block, end exclusive
	editable   bool // false: written in a way Set cannot rewrite line by line
	table      bool // TOML: a [table] header, not a key/value pair
}

// codec is one frontmatter syntax. It never rewrites a block: it decodes
// values, says which lines each top-level key occupies, and encodes single keys.
type codec interface {
	decode(block []byte) (map[string]any, error)
	spans(block []byte) ([]keySpan, error)
	// encode returns the lines for key = v, each ending in eol. old is the
	// key's current lines (nil for a new key) so its style can be kept.
	encode(key string, v any, old []byte, eol string) ([]byte, error)
	// insertLine is the line index where a new key's lines go.
	insertLine(block []byte) int
	// lines cuts the block into the lines that span indexes refer to.
	lines(block []byte) [][]byte
}

// codecFor returns the codec for a format, or nil if it has none (yet).
func codecFor(f Format) codec {
	switch f {
	case YAML:
		return yamlCodec{}
	case TOML:
		return tomlCodec{}
	}
	return nil
}

// Set writes one top-level key, changing only that key's lines, or adds the
// key if the file does not have it. Setting a key to the value it already
// has changes nothing, so a caller may set every field of a form on save. value may be a string, Plain, bool, int,
// int64, float64, nil, []any, []string or map[string]any (of the same). A
// file without frontmatter gets a YAML block. On any error the document is
// unchanged.
func (d *Doc) Set(key string, value any) error {
	return d.set(key, value, false)
}

// SetPreservingComments refuses a multiline value that has comments. A "#" that is part of the value is not one.
func (d *Doc) SetPreservingComments(key string, value any) error {
	return d.set(key, value, true)
}

func (d *Doc) set(key string, value any, preserveComments bool) error {
	if d.p.format == JSON {
		return ErrReadOnly
	}
	if key == "" {
		return fmt.Errorf("%w: empty key", ErrUnsupported)
	}
	v, err := normalize(value)
	if err != nil {
		return err
	}
	if old, ok := d.fields[key]; ok && sameJSON(old, unplain(v)) {
		// Already there, however it is written (a TOML table, a dotted key).
		// Rewriting it could only lose comments and style.
		return nil
	}
	if d.p.format == None {
		return d.createBlock(key, v)
	}
	c := codecFor(d.p.format)
	if c == nil {
		return fmt.Errorf("%w: %s frontmatter", ErrUnsupported, d.p.format)
	}
	spans, err := c.spans(d.p.block)
	if err != nil {
		return err
	}
	lines := c.lines(d.p.block)
	start, end := -1, -1
	var old []byte
	for _, s := range spans {
		if s.key != key {
			continue
		}
		if !s.editable {
			return fmt.Errorf(
				"%w: %q is not written as a key on its own lines",
				ErrUnsupported,
				key,
			)
		}
		start, end = s.start, s.end
		old = bytes.Join(lines[start:end], nil)
		if preserveComments && end-start > 1 && bytes.Count(old, []byte("#")) != hashes(d.fields[key]) {
			return fmt.Errorf(
				"%w: %q has a multiline value that may contain comments",
				ErrUnsupported,
				key,
			)
		}
		break
	}
	if start < 0 {
		start = c.insertLine(d.p.block)
		end = start
	}
	enc, err := c.encode(key, v, old, d.p.eol)
	if err != nil {
		return err
	}
	want := d.Fields()
	want[key] = unplain(v)
	return d.commit(d.p, splice(lines, start, end, enc), want)
}

// hashes counts the "#" in a value's own text.
func hashes(v any) int {
	switch x := v.(type) {
	case string:
		return strings.Count(x, "#")
	case []any:
		n := 0
		for _, it := range x {
			n += hashes(it)
		}
		return n
	case map[string]any:
		n := 0
		for k, it := range x {
			n += strings.Count(k, "#") + hashes(it)
		}
		return n
	}
	return 0
}

// Delete removes one top-level key and its lines. Deleting a key the file
// does not have is not an error.
func (d *Doc) Delete(key string) error {
	if _, ok := d.fields[key]; !ok && !d.hasSpan(key) {
		return nil
	}
	if d.p.format == JSON {
		return ErrReadOnly
	}
	c := codecFor(d.p.format)
	if c == nil {
		return fmt.Errorf("%w: %s frontmatter", ErrUnsupported, d.p.format)
	}
	spans, err := c.spans(d.p.block)
	if err != nil {
		return err
	}
	for _, s := range spans {
		if s.key != key {
			continue
		}
		if !s.editable {
			break
		}
		want := d.Fields()
		delete(want, key)
		return d.commit(d.p, splice(c.lines(d.p.block), s.start, s.end, nil), want)
	}
	return fmt.Errorf("%w: %q is not written as a key on its own lines", ErrUnsupported, key)
}

func (d *Doc) hasSpan(key string) bool {
	c := codecFor(d.p.format)
	if c == nil {
		return false
	}
	spans, _ := c.spans(d.p.block)
	for _, s := range spans {
		if s.key == key {
			return true
		}
	}
	return false
}

// SetBody replaces everything after the frontmatter block.
func (d *Doc) SetBody(body []byte) {
	// A file that ended right after the closing delimiter has no line ending
	// there. Without one the body would run into the delimiter.
	if len(body) > 0 && d.p.format != None && !bytes.HasSuffix(d.p.close, []byte("\n")) {
		d.p.close = append(bytes.Clone(d.p.close), d.p.eol...)
	}
	d.p.body = bytes.Clone(body)
}

// New returns an empty document with a YAML or TOML block, for a new entry.
func New(format Format) (*Doc, error) {
	delim := map[Format]string{YAML: "---\n", TOML: "+++\n"}[format]
	if delim == "" || codecFor(format) == nil {
		return nil, fmt.Errorf("%w: cannot create %s frontmatter", ErrUnsupported, format)
	}
	p := parts{open: []byte(delim), close: []byte(delim), eol: "\n", format: format}
	return &Doc{p: p, fields: map[string]any{}}, nil
}

// createBlock gives a file without frontmatter a YAML block holding key.
func (d *Doc) createBlock(key string, v any) error {
	p := d.p
	p.format = YAML
	p.open, p.close = []byte("---"+p.eol), []byte("---"+p.eol)
	enc, err := yamlCodec{}.encode(key, v, nil, p.eol)
	if err != nil {
		return err
	}
	return d.commit(p, enc, map[string]any{key: unplain(v)})
}

// splice returns the block with lines[start:end] replaced by repl.
func splice(lines [][]byte, start, end int, repl []byte) []byte {
	return bytes.Join(
		[][]byte{bytes.Join(lines[:start], nil), repl, bytes.Join(lines[end:], nil)},
		nil,
	)
}

// commit swaps in a new block, but only if the resulting file reads back as
// want, with the delimiters and body untouched. This is the safety net under
// every edit: whatever the encoder got wrong, the file is not written wrong.
func (d *Doc) commit(p parts, block []byte, want map[string]any) error {
	p.block = block
	next := &Doc{p: p}
	re, err := Parse(next.Bytes())
	if err != nil {
		return fmt.Errorf("%w: result does not parse: %v", ErrUnsafeEdit, err)
	}
	if re.p.format != p.format || !bytes.Equal(re.p.block, block) ||
		!bytes.Equal(re.p.open, p.open) ||
		!bytes.Equal(re.p.close, p.close) ||
		!bytes.Equal(re.p.body, p.body) {
		return fmt.Errorf("%w: the frontmatter block would end somewhere else", ErrUnsafeEdit)
	}
	if !sameJSON(re.fields, want) {
		return fmt.Errorf("%w: fields would not read back as expected", ErrUnsafeEdit)
	}
	*d = *re
	return nil
}

// normalize checks that v is a value Set can write and returns it built from
// the canonical types: string, Plain, bool, int64, float64, nil, []any and
// map[string]any.
func normalize(v any) (any, error) {
	switch v := v.(type) {
	case nil, string, Plain, bool, int64:
		return v, nil
	case int:
		return int64(v), nil
	case float64:
		if _, err := json.Marshal(v); err != nil {
			return nil, fmt.Errorf("%w: %v cannot be written", ErrUnsupported, v)
		}
		return v, nil
	case []string:
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = e
		}
		return out, nil
	case []any:
		out := make([]any, len(v))
		for i, e := range v {
			n, err := normalize(e)
			if err != nil {
				return nil, err
			}
			out[i] = n
		}
		return out, nil
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, e := range v {
			n, err := normalize(e)
			if err != nil {
				return nil, err
			}
			out[k] = n
		}
		return out, nil
	}
	return nil, fmt.Errorf("%w: value of type %T", ErrUnsupported, v)
}

// unplain replaces Plain values with the strings they read back as.
func unplain(v any) any {
	switch v := v.(type) {
	case Plain:
		return string(v)
	case []any:
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = unplain(e)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, e := range v {
			out[k] = unplain(e)
		}
		return out
	}
	return v
}

// sameJSON compares two values the way the API sees them: as JSON.
func sameJSON(a, b any) bool {
	x, err1 := json.Marshal(a)
	y, err2 := json.Marshal(b)
	return err1 == nil && err2 == nil && bytes.Equal(x, y)
}

// cloneValue deep-copies a decoded value so callers cannot reach the document's own.
func cloneValue(v any) any {
	switch v := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, e := range v {
			out[k] = cloneValue(e)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = cloneValue(e)
		}
		return out
	}
	return v
}
