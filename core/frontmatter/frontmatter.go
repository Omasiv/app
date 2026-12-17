// Package frontmatter parses YAML/TOML frontmatter and writes edits back by patching only changed lines, so files stay byte-identical apart from the edit.
package frontmatter

import (
	"bytes"
	"errors"
)

// Format is the syntax of a file's frontmatter block.
type Format int

const (
	None Format = iota // no frontmatter: the whole file is body
	YAML               // between --- lines
	TOML               // between +++ lines
	JSON               // a {...} object at the top of the file
)

func (f Format) String() string {
	switch f {
	case YAML:
		return "YAML"
	case TOML:
		return "TOML"
	case JSON:
		return "JSON"
	}
	return "None"
}

// ErrSyntax: the frontmatter block cannot be read, e.g. it opens but never closes.
var ErrSyntax = errors.New("frontmatter: syntax error")

// Doc is one content file: a frontmatter block and a body.
type Doc struct {
	p      parts
	fields map[string]any
	keys   []string
}

// Parse reads a content file. A file without frontmatter is not an error:
// its Format is None and the whole file is its body.
func Parse(src []byte) (*Doc, error) {
	// Copy, so later changes to src cannot reach the document.
	p, err := split(bytes.Clone(src))
	if err != nil {
		return nil, err
	}
	d := &Doc{p: p, fields: map[string]any{}}
	if err := d.decode(); err != nil {
		return nil, err
	}
	return d, nil
}

// decode fills fields and keys from the block.
func (d *Doc) decode() error {
	if d.p.format == JSON {
		fields, keys, err := decodeJSON(d.p.block)
		d.fields, d.keys = fields, keys
		return err
	}
	c := codecFor(d.p.format)
	if c == nil {
		return nil
	}
	fields, err := c.decode(d.p.block)
	if err != nil {
		return err
	}
	spans, err := c.spans(d.p.block)
	if err != nil {
		return err
	}
	d.fields, d.keys = fields, nil
	for _, s := range spans {
		if _, ok := fields[s.key]; ok {
			d.keys = append(d.keys, s.key)
		}
	}
	return nil
}

// Fields returns the frontmatter values by key, as JSON-shaped data: string,
// bool, int64, float64, nil, []any and map[string]any. Dates and times are
// returned as written ("2026-01-01"), not parsed. The result is a copy.
func (d *Doc) Fields() map[string]any {
	return cloneValue(d.fields).(map[string]any)
}

// Keys returns the top-level keys written in the file, in file order.
func (d *Doc) Keys() []string {
	return append([]string{}, d.keys...)
}

// Format reports which frontmatter syntax the file uses.
func (d *Doc) Format() Format { return d.p.format }

// Bytes returns the whole file. Until an edit succeeds it equals the parsed input.
func (d *Doc) Bytes() []byte {
	return bytes.Join([][]byte{d.p.bom, d.p.open, d.p.block, d.p.close, d.p.body}, nil)
}

// Body returns everything after the frontmatter block.
func (d *Doc) Body() []byte { return bytes.Clone(d.p.body) }
