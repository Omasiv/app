// Package datafile edits YAML, TOML and JSON data and config files, or one
// section of one (Hugo's [params], Zola's [extra]), without mangling them:
// only the changed keys' lines change, and every edit is checked by reading
// the whole file back (hard rule 5).
//
// YAML and TOML go through the frontmatter line patcher: the file, or the
// section's lines, are wrapped as a frontmatter block. JSON is edited only
// when re-encoding the file reproduces it byte for byte, so its formatting
// is known.
package datafile

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/Omasiv/app/core/frontmatter"
)

// Kind is a data file's syntax, from its extension.
type Kind string

const (
	YAML Kind = "yaml"
	TOML Kind = "toml"
	JSON Kind = "json"
)

// KindOf returns the kind for a file name, or "" if it is not a data file.
func KindOf(name string) Kind {
	switch strings.ToLower(path.Ext(name)) {
	case ".yml", ".yaml":
		return YAML
	case ".toml":
		return TOML
	case ".json":
		return JSON
	}
	return ""
}

// ErrReadOnly: the file (or section) can be read but not edited safely.
var ErrReadOnly = errors.New("datafile: read-only")

// File is one data file, or one section of it, open for editing.
type File struct {
	name, section string
	kind          Kind
	fields        map[string]any
	keys          []string
	readOnly      string // why it can't be edited; "" if it can
	notes         []string

	// YAML and TOML: the file is head + block + tail; block is the edited
	// part (the whole file without a BOM, or a section's lines).
	doc        *frontmatter.Doc
	head, tail []byte
	open, cls  string // delimiter lines wrapped around the block
	indent     string // YAML section: the indent removed from each line
	addedEOL   bool   // the block had no final line ending; one was added
	whole      map[string]any

	js *jsonFile

	// pristine: a section not in the file yet is added on the first edit;
	// until then Bytes is the file as it was.
	pristine []byte
	dirty    bool
}

// Open reads a data file. section is "" for the whole file, or the
// top-level key whose table (TOML) or mapping (YAML) is edited; a section
// the file doesn't have yet is added on the first edit. Open fails only when
// the file can't be read at all; one that can't be edited safely opens
// read-only with the reason.
func Open(name string, src []byte, section string) (*File, error) {
	f := &File{name: name, section: section, kind: KindOf(name)}
	switch f.kind {
	case JSON:
		if section != "" {
			return nil, fmt.Errorf("datafile: %s: sections of JSON files are not supported", name)
		}
		return f, f.openJSON(src)
	case YAML, TOML:
	default:
		return nil, fmt.Errorf("datafile: %s is not a YAML, TOML or JSON file", name)
	}
	whole, err := decodeWhole(f.kind, src)
	if err != nil {
		return nil, fmt.Errorf("datafile: %s: %w", name, err)
	}
	f.whole = whole
	if section == "" {
		f.head = nil
		body := src
		if bytes.HasPrefix(body, utf8BOM) {
			f.head, body = utf8BOM, body[len(utf8BOM):]
		}
		return f, f.wrap(body)
	}
	return f, f.openSection(src)
}

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

func delimOf(k Kind) string {
	if k == TOML {
		return "+++"
	}
	return "---"
}

// wrap parses block as a frontmatter block. A block holding a line that
// reads as a delimiter can't be wrapped: read-only.
func (f *File) wrap(block []byte) error {
	delim := delimOf(f.kind)
	eol := "\n"
	if bytes.Contains(block, []byte("\r\n")) {
		eol = "\r\n"
	}
	body := string(block)
	f.addedEOL = false
	if body != "" && !strings.HasSuffix(body, "\n") {
		body += eol
		f.addedEOL = true
	}
	lines := strings.SplitAfter(body, "\n")
	firstIsDelim := f.kind == YAML && f.section == "" && len(lines) > 0 &&
		strings.TrimRight(lines[0], " \t\r\n") == "---"
	for i, l := range lines {
		t := strings.TrimRight(l, " \t\r\n")
		if (t == "---" || t == "..." || t == "+++") && (i != 0 || !firstIsDelim) {
			return f.fallback(
				fmt.Sprintf("%s has a %q line, which the app doesn't edit around", f.where(), t),
			)
		}
	}
	f.open, f.cls = "", delim+eol
	if !firstIsDelim {
		f.open = delim + eol
	}
	doc, err := frontmatter.Parse([]byte(f.open + body + f.cls))
	if err != nil {
		return f.fallback(fmt.Sprintf("%s can't be edited safely: %v", f.where(), err))
	}
	if doc.Format() == frontmatter.None {
		return f.fallback(f.where() + " can't be edited safely")
	}
	f.doc = doc
	f.fields, f.keys = doc.Fields(), doc.Keys()
	return nil
}

// fallback marks the file read-only, showing what the whole-file decoder read.
func (f *File) fallback(why string) error {
	f.doc, f.readOnly = nil, why
	f.fields = map[string]any{}
	src := f.whole
	if f.section != "" {
		m, _ := src[f.section].(map[string]any)
		src = m
	}
	for k, v := range src {
		f.fields[k] = v
	}
	f.keys = sortedKeys(f.fields)
	return nil
}

func (f *File) where() string {
	if f.section == "" {
		return f.name
	}
	return f.name + " [" + f.section + "]"
}

// Kind is the file's syntax.
func (f *File) Kind() Kind { return f.kind }

// Fields are the values, JSON-shaped as in frontmatter.Doc.Fields. A copy.
func (f *File) Fields() map[string]any {
	out := make(map[string]any, len(f.fields))
	for k, v := range f.fields {
		out[k] = v
	}
	return out
}

// Keys are the top-level keys in file order.
func (f *File) Keys() []string { return append([]string{}, f.keys...) }

// ReadOnly is why the file can't be edited, or "".
func (f *File) ReadOnly() string { return f.readOnly }

// Notes are things the editor should know, e.g. sub-tables left out of a section.
func (f *File) Notes() []string { return append([]string{}, f.notes...) }

// Set writes one top-level key (of the section), changing only its lines.
func (f *File) Set(key string, v any) error {
	if f.readOnly != "" {
		return fmt.Errorf("%w: %s", ErrReadOnly, f.readOnly)
	}
	if f.js != nil {
		return f.js.set(key, v, f)
	}
	return f.edit(func(d *frontmatter.Doc) error { return d.Set(key, v) })
}

// SetPreservingComments is Set, but it refuses a value whose lines have comments in them, which a rewrite would drop.
func (f *File) SetPreservingComments(key string, v any) error {
	if f.readOnly != "" || f.js != nil {
		return f.Set(key, v) // JSON has no comments
	}
	return f.edit(func(d *frontmatter.Doc) error { return d.SetPreservingComments(key, v) })
}

// Locked says which top-level lists and mappings can't be edited with SetPreservingComments, and why.
func (f *File) Locked() map[string]string {
	if f.readOnly != "" {
		return map[string]string{}
	}
	return frontmatter.Locked(f.fields, func(key string, v any, keepComments bool) error {
		c := *f // each edit is made to a copy and thrown away
		if f.js != nil {
			js := *f.js
			c.js = &js
		}
		if keepComments {
			return c.SetPreservingComments(key, v)
		}
		return c.Set(key, v)
	})
}

// Delete removes one top-level key (of the section).
func (f *File) Delete(key string) error {
	if f.readOnly != "" {
		return fmt.Errorf("%w: %s", ErrReadOnly, f.readOnly)
	}
	if f.js != nil {
		return f.js.del(key, f)
	}
	return f.edit(func(d *frontmatter.Doc) error { return d.Delete(key) })
}

// edit applies op to a copy of the block and keeps it only if the whole
// file reads back as expected.
func (f *File) edit(op func(*frontmatter.Doc) error) error {
	d, err := frontmatter.Parse(f.doc.Bytes())
	if err != nil {
		return err
	}
	if err := op(d); err != nil {
		return fmt.Errorf("datafile: %s: %w", f.where(), err)
	}
	out := f.join(d)
	if err := f.check(out, d.Fields()); err != nil {
		return fmt.Errorf(
			"datafile: %s: the edit didn't read back as written; nothing was changed: %w",
			f.where(),
			err,
		)
	}
	f.doc, f.fields, f.keys, f.dirty = d, d.Fields(), d.Keys(), true
	return nil
}

// join puts the edited block back into the file.
func (f *File) join(d *frontmatter.Doc) []byte {
	b := string(d.Bytes())
	b = strings.TrimPrefix(b, f.open)
	b = strings.TrimSuffix(b, f.cls)
	if f.addedEOL {
		b = strings.TrimSuffix(strings.TrimSuffix(b, "\n"), "\r")
	}
	if f.indent != "" {
		b = reindent(b, f.indent)
	}
	return bytes.Join([][]byte{f.head, []byte(b), f.tail}, nil)
}

// Bytes is the file as it now stands.
func (f *File) Bytes() []byte {
	if f.js != nil {
		return f.js.bytes()
	}
	if f.doc == nil {
		return nil
	}
	if f.pristine != nil && !f.dirty {
		return append([]byte{}, f.pristine...)
	}
	return f.join(f.doc)
}

// check reads out back whole: it must parse, everything outside the section
// must be as before, and the section must hold want.
func (f *File) check(out []byte, want map[string]any) error {
	after, err := decodeWhole(f.kind, out)
	if err != nil {
		return err
	}
	if f.section == "" {
		got, err := reread(f.kind, out)
		if err != nil {
			return err
		}
		if !sameJSON(got, want) {
			return errors.New("values differ")
		}
		return nil
	}
	before := f.whole
	for k := range union(before, after) {
		if k == f.section {
			continue
		}
		if !sameJSON(before[k], after[k]) {
			return fmt.Errorf("key %q outside the section changed", k)
		}
	}
	g, err := Open(f.name, out, f.section)
	if err != nil {
		return err
	}
	if g.readOnly != "" {
		return errors.New(g.readOnly)
	}
	if !sameJSON(g.fields, want) {
		return errors.New("the section's values differ")
	}
	// The section's sub-tables (TOML [a.b]) live outside its lines: unchanged.
	bs, _ := before[f.section].(map[string]any)
	as, _ := after[f.section].(map[string]any)
	for k := range union(bs, as) {
		if _, own := want[k]; own {
			continue
		}
		if _, was := f.fields[k]; was {
			continue
		}
		if !sameJSON(bs[k], as[k]) {
			return fmt.Errorf("%s.%s changed", f.section, k)
		}
	}
	return nil
}

// reread parses a whole file the way Open does, for check.
func reread(k Kind, src []byte) (map[string]any, error) {
	g, err := Open("x."+string(k), src, "")
	if err != nil {
		return nil, err
	}
	if g.readOnly != "" {
		return nil, errors.New(g.readOnly)
	}
	return g.fields, nil
}

func union(a, b map[string]any) map[string]bool {
	out := map[string]bool{}
	for k := range a {
		out[k] = true
	}
	for k := range b {
		out[k] = true
	}
	return out
}
