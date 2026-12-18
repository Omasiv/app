package bridge

import (
	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/wire"
)

// ValidateEntry returns the field rules an entry breaks, as the entry would be after an edit (ADR 0080). path is the entry's
// path, "" for a new entry; fieldsJSON is its values as JSON, and "" is no values. A unique field is checked against the
// collection's entries in the clone. It makes no network calls, and an empty list is returned rather than null.
func ValidateEntry(dir, branch, prefix, username, token, collection, path, fieldsJSON string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	c, err := content.CollectionNamed(st.sch.Collections, collection)
	if err != nil {
		return failureReply(err)
	}
	fields, err := decodeFields(fieldsJSON)
	if err != nil {
		return failureReply(err)
	}
	issues, err := content.ValidateEntry(st.snap, c, path, fields)
	if err != nil {
		return failureReply(err)
	}
	out := []wire.ValidationIssue{}
	for _, is := range issues {
		out = append(out, wire.ValidationIssue{Field: is.Field, Rule: is.Rule, Message: is.Message})
	}
	return &Reply{Value: encode(out)}
}
