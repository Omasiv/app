package bridge

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/wire"
)

// BulkEntries does one action to each entry of refsJSON (a JSON array of wire.EntryRef), one at a time and in order,
// with the single-entry writes: each entry is changed in its own draft, and nothing is undone when a later one fails
// (ADR 0183). An entry that cannot take the action is skipped with a reason; an error fails that entry only. Value is
// a JSON array of wire.BulkOutcome, one per ref, in order. A bad action or ref list fails the whole call.
func BulkEntries(dir, branch, prefix, username, token, actionJSON, refsJSON, name, email string) *Reply {
	var action wire.BulkAction
	if err := json.Unmarshal([]byte(actionJSON), &action); err != nil {
		return failureReply(repo.ErrInvalid)
	}
	var refs []wire.EntryRef
	if err := json.Unmarshal([]byte(refsJSON), &refs); err != nil {
		return failureReply(repo.ErrInvalid)
	}
	switch action.Kind {
	case "tag", "set":
		if action.Field == "" {
			return failureReply(fmt.Errorf("a %s needs a field: %w", action.Kind, repo.ErrInvalid))
		}
	case "move":
		if action.Collection == "" {
			return failureReply(fmt.Errorf("a move needs a collection: %w", repo.ErrInvalid))
		}
	case "delete":
	default:
		return failureReply(fmt.Errorf("unknown bulk action %q: %w", action.Kind, repo.ErrInvalid))
	}
	out := make([]wire.BulkOutcome, 0, len(refs))
	for _, r := range refs {
		o := wire.BulkOutcome{Path: r.Path, Title: content.Slug(r.Path), Result: "done"}
		if err := bulkOne(dir, branch, prefix, username, token, action, r, name, email, &o); err != nil {
			f := failureReply(err)
			o.Result, o.Detail, o.Code = "failed", f.Message, f.Code
		}
		out = append(out, o)
	}
	return &Reply{Value: encode(out)}
}

// bulkOne does the action to one entry. The site is read again for each, so each write starts from the last one's.
func bulkOne(dir, branch, prefix, username, token string, action wire.BulkAction, r wire.EntryRef, name, email string, o *wire.BulkOutcome) error {
	skip := func(why string) error {
		o.Result, o.Detail = "skipped", why
		return nil
	}
	if action.Kind == "move" && action.Collection == r.Collection {
		return skip("already in that collection")
	}
	st, c, err := writeTarget(dir, branch, prefix, username, token, r.Collection)
	if err != nil {
		return err
	}
	e, err := content.Open(st.snap, c, r.Path)
	if err != nil {
		return err
	}
	o.Title = content.TitleOf(e.Fields, e.Slug)
	if e.Pending != "" {
		return skip("waiting on a delete or move")
	}
	if e.ReadOnly {
		return skip("read-only")
	}
	ref := content.Ref{Collection: r.Collection, Path: r.Path}
	sig := signature(name, email)
	switch action.Kind {
	case "tag":
		var list []any
		switch cur := e.Fields[action.Field].(type) {
		case nil: // missing, or an empty YAML list
		case []any:
			list = cur
		default:
			return skip(action.Field + " is not a list")
		}
		if slices.ContainsFunc(list, func(x any) bool { return fmt.Sprint(x) == action.Value }) {
			return skip("already had it")
		}
		edit := content.Edit{Ref: ref, Base: e.Base, Fields: map[string]any{action.Field: append(list, action.Value)}}
		_, err = content.Save(st.s, st.snap, c, edit, sig)
	case "set":
		v, err := fieldValue(c, action.Field, action.Value)
		if err != nil {
			return skip(err.Error())
		}
		edit := content.Edit{Ref: ref, Base: e.Base, Fields: map[string]any{action.Field: v}}
		_, err = content.Save(st.s, st.snap, c, edit, sig)
		return err
	case "move":
		dst, err := content.CollectionNamed(st.sch.Collections, action.Collection)
		if err != nil {
			return err
		}
		_, err = content.MoveTo(st.s, st.snap, c, dst, r.Path, e.Slug, e.Base, time.Now(), sig)
		return err
	case "delete":
		_, err = content.Delete(st.s, st.snap, c, ref, e.Base, sig)
	}
	return err
}

// fieldValue reads text as the value the collection's field stores: a number or a boolean as such, text otherwise.
// The error is a sentence for the outcome.
func fieldValue(c schema.Collection, field, text string) (any, error) {
	i := slices.IndexFunc(c.Fields, func(f schema.Field) bool { return f.Name == field })
	if i < 0 {
		return nil, fmt.Errorf("%s is not a field of this collection", field)
	}
	switch c.Fields[i].Type {
	case schema.Number:
		t := strings.TrimSpace(text)
		if n, err := strconv.ParseInt(t, 10, 64); err == nil {
			return n, nil
		}
		n, err := strconv.ParseFloat(t, 64)
		if err != nil {
			return nil, fmt.Errorf("%q is not a number", text)
		}
		return n, nil
	case schema.Boolean:
		switch strings.ToLower(strings.TrimSpace(text)) {
		case "true":
			return true, nil
		case "false":
			return false, nil
		}
		return nil, fmt.Errorf("%q is not true or false", text)
	case schema.List, schema.Object, schema.Markdown, schema.Raw:
		return nil, fmt.Errorf("%s can't be set to one value", field)
	}
	return text, nil
}
