package frontmatter

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// Plain is a value written unquoted, exactly as given. Use it for dates:
// Set("date", Plain("2026-01-01")) writes date: 2026-01-01, where a string
// would be quoted to keep it a string.
type Plain string

var (
	// ErrUnsafeEdit: the edit was not applied because the result would not
	// read back as the old fields plus the change.
	ErrUnsafeEdit = errors.New("frontmatter: edit would change other content")
	// ErrUnsupported: this key or value cannot be edited (see ADR 0006).
	ErrUnsupported = errors.New("frontmatter: unsupported edit")
)

// keySpan locates one top-level key inside the block.
type keySpan struct {
	key        string
	start, end int  // line indexes into the block, end exclusive
	editable   bool // false: written in a way Set cannot rewrite line by line
}

// codec is one frontmatter syntax. It never rewrites a block: it decodes
// values, says which lines each top-level key occupies, and encodes single keys.
type codec interface {
	decode(block []byte) (map[string]any, error)
	spans(block []byte) ([]keySpan, error)
	// encode returns the lines for key = v, each ending in eol. old is the
	// key's current lines (nil for a new key) so its style can be kept.
	encode(key string, v any, old []byte, eol string) ([]byte, error)
}

// codecFor returns the codec for a format, or nil if it has none (yet).
func codecFor(f Format) codec {
	switch f {
	case YAML:
		return yamlCodec{}
	}
	return nil
}

// Set writes one top-level key, changing only that key's lines. value may be
// a string, Plain, bool, int, int64, float64 or nil. On any error the
// document is unchanged.
func (d *Doc) Set(key string, value any) error {
	if key == "" {
		return fmt.Errorf("%w: empty key", ErrUnsupported)
	}
	v, err := normalize(value)
	if err != nil {
		return err
	}
	c := codecFor(d.p.format)
	if c == nil {
		return fmt.Errorf("%w: %s frontmatter", ErrUnsupported, d.p.format)
	}
	spans, err := c.spans(d.p.block)
	if err != nil {
		return err
	}
	lines := splitLines(d.p.block)
	for _, s := range spans {
		if s.key != key {
			continue
		}
		if !s.editable {
			return fmt.Errorf("%w: %q is not written as a key on its own lines", ErrUnsupported, key)
		}
		enc, err := c.encode(key, v, bytes.Join(lines[s.start:s.end], nil), d.p.eol)
		if err != nil {
			return err
		}
		block := bytes.Join([][]byte{bytes.Join(lines[:s.start], nil), enc, bytes.Join(lines[s.end:], nil)}, nil)
		want := d.Fields()
		want[key] = unplain(v)
		return d.commit(block, want)
	}
	return fmt.Errorf("%w: key %q does not exist", ErrUnsupported, key)
}

// commit swaps in a new block, but only if the resulting file reads back as
// want, with the delimiters and body untouched. This is the safety net under
// every edit: whatever the encoder got wrong, the file is not written wrong.
func (d *Doc) commit(block []byte, want map[string]any) error {
	p := d.p
	p.block = block
	next := &Doc{p: p}
	re, err := Parse(next.Bytes())
	if err != nil {
		return fmt.Errorf("%w: result does not parse: %v", ErrUnsafeEdit, err)
	}
	if re.p.format != p.format || !bytes.Equal(re.p.block, block) || !bytes.Equal(re.p.open, p.open) ||
		!bytes.Equal(re.p.close, p.close) || !bytes.Equal(re.p.body, p.body) {
		return fmt.Errorf("%w: the frontmatter block would end somewhere else", ErrUnsafeEdit)
	}
	if !sameJSON(re.fields, want) {
		return fmt.Errorf("%w: fields would not read back as expected", ErrUnsafeEdit)
	}
	*d = *re
	return nil
}

// normalize checks that v is a value Set can write and returns it in one of
// the canonical types: string, Plain, bool, int64, float64, nil.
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
