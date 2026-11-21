// Package validate checks an entry's values against the rules of its schema's
// fields (ADR 0033): required, min, max, pattern and unique. It is pure: the
// caller reads the entries and hands over their values. Rules inform; nothing
// here refuses a save.
package validate

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/webxsid/pressroom/core/schema"
)

// Rule names, as in Issue.Rule.
const (
	Required = "required"
	Min      = "min"
	Max      = "max"
	Pattern  = "pattern"
	Unique   = "unique"
)

// Issue is one rule an entry's value breaks.
type Issue struct {
	Field   string `json:"field"` // the field's name; "seo.description" inside an object
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

// Index remembers the values of the unique fields of a collection's entries,
// so an entry can be checked against the others.
type Index struct {
	fields []schema.Field
	seen   map[string]map[string][]string // field path -> value -> owners, in the order added
}

// NewIndex returns an Index for the unique fields of fields.
func NewIndex(fields []schema.Field) *Index {
	return &Index{fields: fields, seen: map[string]map[string][]string{}}
}

// Add records the unique values of one entry, named by owner (its path).
func (x *Index) Add(owner string, values map[string]any) {
	walk(x.fields, values, "", func(path string, f schema.Field, v any) {
		if !f.Unique {
			return
		}
		if key, ok := uniqueKey(v); ok {
			m := x.seen[path]
			if m == nil {
				m = map[string][]string{}
				x.seen[path] = m
			}
			m[key] = append(m[key], owner)
		}
	})
}

// other is an owner of value other than self, if any.
func (x *Index) other(path, key, self string) (string, bool) {
	if x == nil {
		return "", false
	}
	for _, o := range x.seen[path][key] {
		if o != self {
			return o, true
		}
	}
	return "", false
}

// Entry checks one entry's values against fields. self names the entry (its
// path) so it is not a duplicate of itself; idx may be nil, which skips the
// unique rule.
func Entry(fields []schema.Field, values map[string]any, self string, idx *Index) []Issue {
	var out []Issue
	walk(fields, values, "", func(path string, f schema.Field, v any) {
		out = append(out, check(path, f, v, self, idx)...)
	})
	return out
}

// walk visits every field with rules in mind: top-level fields and the fields
// of objects (a missing object is walked as an empty one). Fields inside
// lists of objects are not visited.
func walk(
	fields []schema.Field,
	values map[string]any,
	prefix string,
	visit func(path string, f schema.Field, v any),
) {
	for _, f := range fields {
		path := prefix + f.Name
		v := values[f.Name]
		if f.Type == schema.Object {
			obj, _ := v.(map[string]any)
			walk(f.Fields, obj, path+".", visit)
			continue
		}
		visit(path, f, v)
	}
}

func label(f schema.Field) string {
	if f.Label != "" {
		return f.Label
	}
	return f.Name
}

func check(path string, f schema.Field, v any, self string, idx *Index) []Issue {
	var out []Issue
	add := func(rule, msg string) {
		if f.Message != "" {
			msg = f.Message
		}
		out = append(out, Issue{Field: path, Rule: rule, Message: msg})
	}
	l := label(f)
	if f.Required && empty(f, v) {
		add(Required, l+" is required")
		return out
	}
	if empty(f, v) {
		return out // an empty value passes every other rule
	}
	switch f.Type {
	case schema.String, schema.Text:
		s, ok := v.(string)
		if !ok {
			break
		}
		n := float64(utf8.RuneCountInString(s))
		if f.Min != nil && n < *f.Min {
			add(Min, fmt.Sprintf("%s is %s; at least %s", l, plural(n, "character"), num(*f.Min)))
		}
		if f.Max != nil && n > *f.Max {
			add(Max, fmt.Sprintf("%s is %s; at most %s", l, plural(n, "character"), num(*f.Max)))
		}
		if f.Pattern != "" {
			if re, err := regexp.Compile(`^(?:` + f.Pattern + `)$`); err == nil &&
				!re.MatchString(s) {
				add(Pattern, fmt.Sprintf("%s doesn't match the pattern %s", l, f.Pattern))
			}
		}
	case schema.Number:
		x, ok := number(v)
		if !ok {
			break
		}
		if f.Min != nil && x < *f.Min {
			add(Min, fmt.Sprintf("%s is %s; at least %s", l, num(x), num(*f.Min)))
		}
		if f.Max != nil && x > *f.Max {
			add(Max, fmt.Sprintf("%s is %s; at most %s", l, num(x), num(*f.Max)))
		}
	case schema.List:
		items, ok := v.([]any)
		if !ok {
			break
		}
		n := float64(len(items))
		if f.Min != nil && n < *f.Min {
			add(Min, fmt.Sprintf("%s has %s; at least %s", l, plural(n, "item"), num(*f.Min)))
		}
		if f.Max != nil && n > *f.Max {
			add(Max, fmt.Sprintf("%s has %s; at most %s", l, plural(n, "item"), num(*f.Max)))
		}
	}
	if f.Unique {
		if key, ok := uniqueKey(v); ok {
			if o, dup := idx.other(path, key, self); dup {
				add(Unique, fmt.Sprintf("%s is already used by %s", l, o))
			}
		}
	}
	return out
}

func plural(n float64, one string) string {
	if n == 1 {
		return "1 " + one
	}
	return num(n) + " " + one + "s"
}

func num(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// number reads a number from the shapes frontmatter values take.
func number(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case uint64:
		return float64(x), true
	case json.Number:
		f, err := x.Float64()
		return f, err == nil
	}
	return 0, false
}

// empty says whether a field has no value: missing, null, blank text, an empty
// list or object. false and 0 are values.
func empty(f schema.Field, v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(x) == ""
	case []any:
		return len(x) == 0
	case map[string]any:
		return len(x) == 0
	}
	return false
}

// uniqueKey is the value as compared by the unique rule: text trimmed,
// numbers by value; blank values never clash.
func uniqueKey(v any) (string, bool) {
	if s, ok := v.(string); ok {
		s = strings.TrimSpace(s)
		return s, s != ""
	}
	if x, ok := number(v); ok {
		return "#" + num(x), true
	}
	return "", false
}
