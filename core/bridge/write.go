package bridge

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/wire"
)

// The write operations (ADR 0044). Each changes a draft in the clone: a local commit on the draft branch. None of
// them pushes; publish and sync are the next slice (ADR 0045). Each returns a wire.Saved as JSON in Value, except
// DiscardDraft, which returns no value.
//
// Fields and deletions are passed as JSON: fieldsJSON is an object of field values, deleteJSON an array of field
// names. An empty string means none. A body is changed only when bodySet is true.

// signature is the author of a change, stamped with the current time.
func signature(name, email string) repo.Signature {
	return repo.Signature{Name: name, Email: email, When: time.Now()}
}

// decodeFields reads a JSON object of field values; "" is no fields.
func decodeFields(s string) (map[string]any, error) {
	if s == "" {
		return nil, nil
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		return nil, repo.ErrInvalid
	}
	return m, nil
}

// decodeNames reads a JSON array of field names; "" is none.
func decodeNames(s string) ([]string, error) {
	if s == "" {
		return nil, nil
	}
	var out []string
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil, repo.ErrInvalid
	}
	return out, nil
}

// savedReply turns the result of a write into its Reply.
func savedReply(s content.Saved, err error) *Reply {
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.Saved{Draft: s.Draft, Rev: s.Rev, Changed: s.Changed, Path: s.Path})}
}

// SaveEntry changes an entry in a draft. base is the entry's Base as the editor opened it.
func SaveEntry(dir, branch, prefix, username, token, collection, path, base, fieldsJSON, deleteJSON, body string, bodySet bool, name, email string) *Reply {
	st, c, err := writeTarget(dir, branch, prefix, username, token, collection)
	if err != nil {
		return failureReply(err)
	}
	fields, err := decodeFields(fieldsJSON)
	if err != nil {
		return failureReply(err)
	}
	del, err := decodeNames(deleteJSON)
	if err != nil {
		return failureReply(err)
	}
	e := content.Edit{
		Ref:    content.Ref{Collection: collection, Path: path},
		Base:   base,
		Fields: fields,
		Delete: del,
	}
	if bodySet {
		e.Body = &body
	}
	return savedReply(content.Save(st.s, st.snap, c, e, signature(name, email)))
}

// NewEntry creates an entry in a draft, named from the collection's pattern.
func NewEntry(dir, branch, prefix, username, token, collection, slug, fieldsJSON, body, name, email string) *Reply {
	st, c, err := writeTarget(dir, branch, prefix, username, token, collection)
	if err != nil {
		return failureReply(err)
	}
	fields, err := decodeFields(fieldsJSON)
	if err != nil {
		return failureReply(err)
	}
	return savedReply(content.New(st.s, st.snap, c, slug, fields, body, time.Now(), signature(name, email)))
}

// DeleteEntry deletes an entry in a draft.
func DeleteEntry(dir, branch, prefix, username, token, collection, path, base, name, email string) *Reply {
	st, c, err := writeTarget(dir, branch, prefix, username, token, collection)
	if err != nil {
		return failureReply(err)
	}
	return savedReply(content.Delete(st.s, st.snap, c, content.Ref{Collection: collection, Path: path}, base, signature(name, email)))
}

// MoveEntry renames an entry within its collection.
func MoveEntry(dir, branch, prefix, username, token, collection, from, to, base, name, email string) *Reply {
	st, c, err := writeTarget(dir, branch, prefix, username, token, collection)
	if err != nil {
		return failureReply(err)
	}
	return savedReply(content.Move(st.s, st.snap, c, from, to, base, signature(name, email)))
}

// MoveEntryTo moves an entry into another collection, named from that collection's pattern and slug. Into its own
// collection it is renamed, keeping its folder and date (ADR 0222).
func MoveEntryTo(dir, branch, prefix, username, token, fromCollection, toCollection, from, slug, base, name, email string) *Reply {
	st, src, err := writeTarget(dir, branch, prefix, username, token, fromCollection)
	if err != nil {
		return failureReply(err)
	}
	dst, err := content.CollectionNamed(st.sch.Collections, toCollection)
	if err != nil {
		return failureReply(err)
	}
	return savedReply(content.MoveTo(st.s, st.snap, src, dst, from, slug, base, time.Now(), signature(name, email)))
}

// DuplicateEntry copies an entry to a new slug in the same collection.
func DuplicateEntry(dir, branch, prefix, username, token, collection, path, slug, name, email string) *Reply {
	st, c, err := writeTarget(dir, branch, prefix, username, token, collection)
	if err != nil {
		return failureReply(err)
	}
	return savedReply(content.Duplicate(st.s, st.snap, c, path, slug, time.Now(), signature(name, email)))
}

// RestoreEntry makes an entry in a draft as it was at revision rev, a commit of the publish branch.
func RestoreEntry(dir, branch, prefix, username, token, collection, path, rev, base, name, email string) *Reply {
	st, c, err := writeTarget(dir, branch, prefix, username, token, collection)
	if err != nil {
		return failureReply(err)
	}
	return savedReply(content.Restore(context.Background(), st.s, st.snap, c, path, rev, base, signature(name, email)))
}

// DiscardDraft drops a draft: its local branch and, when the origin has it, the origin's branch too.
func DiscardDraft(dir, branch, prefix, username, token, draft string) *Reply {
	s, err := openRead(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	return failureReply(s.Discard(context.Background(), draft))
}

// writeTarget opens the site and finds the collection a write names.
func writeTarget(dir, branch, prefix, username, token, collection string) (readState, schema.Collection, error) {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return readState{}, schema.Collection{}, err
	}
	c, err := content.CollectionNamed(st.sch.Collections, collection)
	if err != nil {
		return readState{}, schema.Collection{}, err
	}
	return st, c, nil
}
