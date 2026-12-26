package content

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"sort"

	"github.com/Omasiv/app/core/frontmatter"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

// ErrReadOnly: the entry can be read but not edited here (JSON frontmatter, MDX).
var ErrReadOnly = errors.New("content: this entry can be read but not edited here")

// Edit is a change to one entry, as the editor sends it. Base is Entry.Base as it was opened.
type Edit struct {
	Ref    Ref
	Base   string
	Fields map[string]any
	Delete []string // fields to remove
	Body   *string  // nil leaves the body as it is
	// KeepComments refuses, with frontmatter.ErrUnsupported, to rewrite a field's value that has comments in it.
	KeepComments bool
}

// Saved says where a change went: its draft, the draft's new tip, and whether anything changed.
type Saved struct {
	Draft   string `json:"draft"`
	Rev     string `json:"rev"`
	Changed bool   `json:"changed"`
	// Path is the file a write made: the new entry of New, the copy of Duplicate, the new place of a move (ADR 0222); "" for other writes (ADR 0184).
	Path string `json:"path,omitempty"`
}

// Save records an edit to an entry in its draft, starting the draft from the publish branch when the entry
// has none. An edit that changes nothing writes nothing. A conflict (the entry or its draft changed since
// it was opened) is a *ConflictError, and nothing is written.
func Save(store Store, snap Snapshot, c schema.Collection, e Edit, author repo.Signature) (Saved, error) {
	p, err := CheckPath(c, e.Ref.Path)
	if err != nil {
		return Saved{}, err
	}
	if mdxRefused(p) {
		return Saved{}, ErrReadOnly
	}
	name, src, err := openForSave(store, snap, draftName(c.Name, Slug(p)), p, e.Base)
	if err != nil {
		return Saved{}, err
	}
	data, err := applyEdit(src, c, e)
	if err != nil {
		return Saved{}, err
	}
	if bytes.Equal(data, src) {
		return Saved{Draft: name, Rev: e.Base}, nil
	}
	rev, err := store.Save(name, []repo.Change{{Path: p, Content: data}}, author)
	if err != nil {
		return Saved{}, err
	}
	return Saved{Draft: name, Rev: rev.String(), Changed: true}, nil
}

// openForSave reads the entry as the editor opened it and decides which draft the save goes to. The draft
// the entry already has must still be at the revision opened; an entry with no draft must be unchanged on
// the publish branch since it was opened. newName is the name of the draft it then starts.
func openForSave(store Store, snap Snapshot, newName, p, base string) (name string, src []byte, err error) {
	if base == "" {
		return "", nil, fmt.Errorf("content: the entry's base revision is required; open the entry first: %w", repo.ErrInvalid)
	}
	if d, has := snap.owner(p); has {
		if deletedIn(d, p) {
			return "", nil, &ConflictError{Kind: ConflictPending, Path: p,
				Msg: p + " is deleted by draft " + d.Name + "; discard the draft first"}
		}
		if base != d.Tip.String() {
			return "", nil, &ConflictError{Kind: ConflictStale, Path: p,
				Msg: "draft " + d.Name + " changed since it was opened; reload it"}
		}
		src, err = fs.ReadFile(d.FS, p)
		return d.Name, src, err
	}
	if err := snap.Ensure(p); err != nil {
		return "", nil, err
	}
	src, err = fs.ReadFile(snap.Main, p)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil, fmt.Errorf("content: entry %s: %w", p, repo.ErrNotFound)
	}
	if err != nil {
		return "", nil, err
	}
	if err := sameAt(store, snap, base, p, src); err != nil {
		return "", nil, err
	}
	return uniqueDraftName(newName, snap.Drafts), src, nil
}

// sameAt checks that p at revision base has the bytes src, which the editor has. A base that is the
// publish revision needs no check.
func sameAt(store Store, snap Snapshot, base, p string, src []byte) error {
	if base == snap.Rev {
		return nil
	}
	then, err := store.Revision(base)
	if err != nil {
		return &ConflictError{Kind: ConflictPath, Path: p, Msg: p + " changed on the publish branch"}
	}
	old, err := fs.ReadFile(then, p)
	if err != nil || !bytes.Equal(old, src) {
		return &ConflictError{Kind: ConflictPath, Path: p, Msg: p + " changed on the publish branch"}
	}
	return nil
}

// applyEdit patches src with the edit.
func applyEdit(src []byte, c schema.Collection, e Edit) ([]byte, error) {
	doc, err := frontmatter.Parse(src)
	if err != nil {
		return nil, fmt.Errorf("content: %w", err)
	}
	if doc.Format() == frontmatter.JSON {
		return nil, ErrReadOnly
	}
	var set fieldDoc = doc
	if e.KeepComments {
		set = keepComments{doc}
	}
	if err := patchFields(set, c.Fields, e.Fields, e.Delete, true); err != nil {
		return nil, err
	}
	if e.Body != nil {
		doc.SetBody([]byte(*e.Body))
	}
	return doc.Bytes(), nil
}

// fieldDoc is a file whose top-level keys can be edited.
type fieldDoc interface {
	Fields() map[string]any
	Set(key string, v any) error
	Delete(key string) error
}

// keepComments is a file whose values with comments are not rewritten.
type keepComments struct{ *frontmatter.Doc }

func (d keepComments) Set(key string, v any) error { return d.SetPreservingComments(key, v) }

// patchFields sets the edited fields and deletes the deleted ones, skipping values unchanged as the editor
// saw them. hasBody: a markdown field named body is the file body, not a key.
func patchFields(doc fieldDoc, schemaFields []schema.Field, fields map[string]any, del []string, hasBody bool) error {
	types := map[string]schema.FieldType{}
	var order []string
	for _, f := range schemaFields {
		types[f.Name] = f.Type
		order = append(order, f.Name)
	}
	current := doc.Fields()
	for _, k := range fieldOrder(order, fields) {
		if hasBody && k == "body" && types[k] == schema.Markdown {
			continue // the body field is the file body
		}
		if old, ok := current[k]; ok && sameOverJSON(old, fields[k]) {
			continue // unchanged as the editor saw it (e.g. an integer past 2^53)
		}
		if err := doc.Set(k, fieldValue(fields[k], types[k])); err != nil {
			return fmt.Errorf("field %q: %w", k, err)
		}
	}
	for _, k := range del {
		if err := doc.Delete(k); err != nil {
			return fmt.Errorf("field %q: %w", k, err)
		}
	}
	return nil
}

// sameOverJSON reports whether a and b are equal after both cross JSON, as values do on their way to and
// from the editor.
func sameOverJSON(a, b any) bool {
	ja, err1 := json.Marshal(a)
	jb, err2 := json.Marshal(b)
	if err1 != nil || err2 != nil {
		return false
	}
	var va, vb any
	if json.Unmarshal(ja, &va) != nil || json.Unmarshal(jb, &vb) != nil {
		return false
	}
	ja, _ = json.Marshal(va)
	jb, _ = json.Marshal(vb)
	return bytes.Equal(ja, jb)
}

// fieldOrder is the schema's fields first, then any others sorted.
func fieldOrder(schemaOrder []string, fields map[string]any) []string {
	var out, rest []string
	seen := map[string]bool{}
	for _, k := range schemaOrder {
		if _, ok := fields[k]; ok && !seen[k] {
			out = append(out, k)
			seen[k] = true
		}
	}
	for k := range fields {
		if !seen[k] {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	return append(out, rest...)
}

// fieldValue turns a value from the editor into what frontmatter writes: a date field's text unquoted, a
// whole JSON number as an integer.
func fieldValue(v any, t schema.FieldType) any {
	switch x := v.(type) {
	case string:
		if t == schema.Date || t == schema.DateTime {
			return frontmatter.Plain(x)
		}
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1<<53 {
			return int64(x)
		}
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = fieldValue(e, "")
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = fieldValue(e, "")
		}
		return out
	}
	return v
}
