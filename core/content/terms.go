package content

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/Omasiv/app/core/frontmatter"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

// Term is one tag, category or other value of a field, as written, and the entries that have it (ADR 0232).
type Term struct {
	Value string
	Paths []string
}

// Terms are the values of a field over a collection, with drafts applied, by name.
type Terms struct {
	Terms []Term
	// Unreadable counts the entries that could not be read, so they may have more.
	Unreadable int
	// Truncated: the collection has more entries than a listing reads.
	Truncated bool
}

// ListTerms reads the values of a field: a list of text, or text. "Go" and "go" are two. An entry that a draft deletes is
// left out.
func ListTerms(snap Snapshot, c schema.Collection, field string) (Terms, error) {
	if err := checkTermField(c, field); err != nil {
		return Terms{}, err
	}
	list, err := Entries(snap, c, 0)
	if err != nil {
		return Terms{}, err
	}
	var paths []string
	for _, e := range list.Entries {
		if e.Pending == "" {
			paths = append(paths, e.Ref.Path)
		}
	}
	if err := snap.Ensure(paths...); err != nil {
		return Terms{}, err
	}
	out := Terms{Terms: []Term{}, Truncated: list.Truncated}
	at := map[string]int{}
	for _, p := range paths {
		e, err := Open(snap, c, p)
		if err != nil {
			out.Unreadable++
			continue
		}
		for _, v := range termsOf(e.Fields[field]) {
			i, ok := at[v]
			if !ok {
				i = len(out.Terms)
				at[v] = i
				out.Terms = append(out.Terms, Term{Value: v})
			}
			out.Terms[i].Paths = append(out.Terms[i].Paths, p)
		}
	}
	slices.SortFunc(out.Terms, func(a, b Term) int {
		if n := strings.Compare(strings.ToLower(a.Value), strings.ToLower(b.Value)); n != 0 {
			return n
		}
		return strings.Compare(a.Value, b.Value)
	})
	return out, nil
}

// TermChange puts To in the place of each of From.
type TermChange struct {
	Field string
	From  []string
	To    string
}

// Clean checks the change, and takes To out of From.
func (t TermChange) Clean(c schema.Collection) (TermChange, error) {
	if err := checkTermField(c, t.Field); err != nil {
		return t, err
	}
	t.To = strings.TrimSpace(t.To)
	if t.To == "" || strings.IndexFunc(t.To, unicode.IsControl) >= 0 {
		return t, fmt.Errorf("content: %w: the new name is empty or has a line break in it", repo.ErrInvalid)
	}
	var from []string
	for _, v := range t.From {
		if v != t.To {
			from = append(from, v)
		}
	}
	if len(from) == 0 {
		return t, fmt.Errorf("content: %w: there is nothing to change", repo.ErrInvalid)
	}
	t.From = from
	return t, nil
}

// ChangeTerms makes a cleaned change in entry p, in its draft. An entry that cannot take it is left as it is, and skipped
// says why.
func ChangeTerms(store Store, snap Snapshot, c schema.Collection, p string, t TermChange, author repo.Signature) (e Entry, skipped string, err error) {
	e, err = Open(snap, c, p)
	if err != nil {
		return e, "", err
	}
	old := e.Fields[t.Field]
	if !slices.ContainsFunc(termsOf(old), func(v string) bool { return slices.Contains(t.From, v) }) {
		return e, "no longer has it", nil
	}
	if e.ReadOnly {
		return e, "can't be edited here: " + e.ReadOnlyReason, nil
	}
	_, err = Save(store, snap, c, Edit{
		Ref: e.Ref, Base: e.Base, Fields: map[string]any{t.Field: t.apply(old)}, KeepComments: true,
	}, author)
	if errors.Is(err, frontmatter.ErrUnsupported) || errors.Is(err, frontmatter.ErrUnsafeEdit) {
		return e, t.Field + " has a comment in it, or is written in a way the app can't change", nil
	}
	return e, "", err
}

// apply is the field's value after the change. To stays where it is when the list has it, else it takes the first place
// of From. The other items stay as they are.
func (t TermChange) apply(v any) any {
	list, ok := v.([]any)
	if !ok {
		return t.To
	}
	has := slices.ContainsFunc(list, func(it any) bool { s, ok := termText(it); return ok && s == t.To })
	out := make([]any, 0, len(list))
	placed := false
	for _, it := range list {
		s, ok := termText(it)
		switch {
		case !ok || s != t.To && !slices.Contains(t.From, s):
			out = append(out, it)
		case placed || has && s != t.To:
		case s == t.To:
			out = append(out, it) // as it is written
			placed = true
		default:
			out = append(out, t.To)
			placed = true
		}
	}
	return out
}

// checkTermField reports whether the field holds terms: text, or a list of text.
func checkTermField(c schema.Collection, field string) error {
	for _, f := range c.Fields {
		if f.Name == field && (f.Type == schema.String || f.Type == schema.List && (f.Of == "" || f.Of == schema.String)) {
			return nil
		}
	}
	return fmt.Errorf("content: %w: %q is not a text field or a list of text in %s", repo.ErrInvalid, field, c.Name)
}

// termsOf is each different term of a field's value.
func termsOf(v any) []string {
	list, ok := v.([]any)
	if !ok {
		list = []any{v}
	}
	var out []string
	for _, it := range list {
		if s, ok := termText(it); ok && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

// termText is an item as text: a tag such as 2024 is a number in the file.
func termText(v any) (string, bool) {
	switch x := v.(type) {
	case string:
		return x, strings.TrimSpace(x) != ""
	case bool, int, int64, uint64, float64:
		return fmt.Sprint(x), true
	}
	return "", false
}
