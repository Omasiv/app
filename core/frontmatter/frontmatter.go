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
	p parts
}

// Parse reads a content file. A file without frontmatter is not an error:
// its Format is None and the whole file is its body.
func Parse(src []byte) (*Doc, error) {
	// Copy, so later changes to src cannot reach the document.
	p, err := split(bytes.Clone(src))
	if err != nil {
		return nil, err
	}
	return &Doc{p: p}, nil
}

// Format reports which frontmatter syntax the file uses.
func (d *Doc) Format() Format { return d.p.format }

// Bytes returns the whole file. Until an edit succeeds it equals the parsed input.
func (d *Doc) Bytes() []byte {
	return bytes.Join([][]byte{d.p.bom, d.p.open, d.p.block, d.p.close, d.p.body}, nil)
}

// Body returns everything after the frontmatter block.
func (d *Doc) Body() []byte { return bytes.Clone(d.p.body) }
