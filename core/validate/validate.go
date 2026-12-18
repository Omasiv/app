// Package validate evaluates a collection's field rules (ADR 0080): required, min, max, pattern and unique. It is pure: the
// caller passes the fields, one entry's values and an index of the other entries' unique values, and gets the issues back.
package validate

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Omasiv/app/core/schema"
)

// Rule names, as Issue.Rule says.
const (
	Required = "required"
	Min      = "min"
	Max      = "max"
	Pattern  = "pattern"
	Unique   = "unique"
)

// Issue is one rule an entry breaks. Field is the dotted path of the field: "title", or "seo.description" inside an object.
type Issue struct {
	Field   string `json:"field"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

// Index holds, for each unique field path, the entries that use each value. Build it once per collection and reuse it for
// every entry, so checking the collection reads each entry once.
type Index struct {
	values map[string]map[string]map[string]bool // field path -> value -> entry paths
}

// NewIndex returns an empty index.
func NewIndex() *Index { return &Index{values: map[string]map[string]map[string]bool{}} }

// Add records the unique values of entry, which is at path entry in the site.
func (ix *Index) Add(entry string, fields []schema.Field, values map[string]any) {
	visit(fields, values, "", func(f schema.Field, path string, v any) {
		if !f.Unique {
			return
		}
		key, ok := uniqueKey(f, v)
		if !ok {
			return
		}
		byValue := ix.values[path]
		if byValue == nil {
			byValue = map[string]map[string]bool{}
			ix.values[path] = byValue
		}
		if byValue[key] == nil {
			byValue[key] = map[string]bool{}
		}
		byValue[key][entry] = true
	})
}

// other returns the first entry, in path order, other than self that uses value at path. ok is false when there is none.
func (ix *Index) other(path, key, self string) (string, bool) {
	var names []string
	for name := range ix.values[path][key] {
		if name != self {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return "", false
	}
	sort.Strings(names)
	return names[0], true
}

// HasUnique reports whether any field, or a field of an object, is unique.
func HasUnique(fields []schema.Field) bool {
	for _, f := range fields {
		if f.Unique || (f.Type == schema.Object && HasUnique(f.Fields)) {
			return true
		}
	}
	return false
}

// Entry returns the issues of one entry: its values against fields. For unique fields it checks ix, which holds the values of
// the other entries (nil checks no uniqueness). self is the entry's own path, so an entry is never a duplicate of itself.
// An error is a rule that cannot be evaluated, such as a pattern that does not compile.
func Entry(fields []schema.Field, values map[string]any, ix *Index, self string) ([]Issue, error) {
	out := []Issue{}
	var err error
	visit(fields, values, "", func(f schema.Field, path string, v any) {
		if err != nil {
			return
		}
		var is []Issue
		is, err = check(f, path, v, ix, self)
		out = append(out, is...)
	})
	return out, err
}

// visit calls fn for each field and each field of an object, with the field's dotted path and its value (nil when absent).
func visit(fields []schema.Field, values map[string]any, prefix string, fn func(f schema.Field, path string, v any)) {
	for _, f := range fields {
		path := prefix + f.Name
		v := values[f.Name]
		fn(f, path, v)
		if f.Type == schema.Object {
			sub, _ := v.(map[string]any)
			visit(f.Fields, sub, path+".", fn)
		}
	}
}

// check returns the issues of one field's value.
func check(f schema.Field, path string, v any, ix *Index, self string) ([]Issue, error) {
	label := labelOf(f)
	var out []Issue
	add := func(rule, def string) {
		msg := def
		if f.Message != "" {
			msg = f.Message
		}
		out = append(out, Issue{Field: path, Rule: rule, Message: msg})
	}
	if isEmpty(v) {
		if f.Required {
			add(Required, label+" is required")
		}
		return out, nil // an empty value passes every other rule
	}

	switch f.Type {
	case schema.String, schema.Text:
		if s, ok := v.(string); ok {
			length(f, label, float64(utf8.RuneCountInString(s)), "characters", add)
		}
	case schema.Number:
		if n, ok := number(v); ok {
			length(f, label, n, "", add)
		}
	case schema.List:
		if items, ok := v.([]any); ok {
			length(f, label, float64(len(items)), "items", add)
		}
	}

	if f.Pattern != "" && (f.Type == schema.String || f.Type == schema.Text) {
		s, _ := v.(string)
		src := `\A(?:` + f.Pattern + `)\z` // the whole value, as omasiv.yml's rules mean it
		if f.Partial {
			src = f.Pattern // a match anywhere, as Decap and Pages CMS apply it (ADR 0081)
		}
		re, err := regexp.Compile(src)
		if err != nil {
			return nil, fmt.Errorf("validate: pattern of %s: %w", path, err)
		}
		if !re.MatchString(s) {
			add(Pattern, fmt.Sprintf("%s does not match the pattern %s", label, f.Pattern))
		}
	}

	if f.Unique && ix != nil {
		if key, ok := uniqueKey(f, v); ok {
			if other, dup := ix.other(path, key, self); dup {
				add(Unique, fmt.Sprintf("%s is already used by %s", label, other))
			}
		}
	}
	return out, nil
}

// length checks Min and Max against n, the number of characters, items or the number's value (unit "" for a number).
func length(f schema.Field, label string, n float64, unit string, add func(rule, def string)) {
	verb := "is"
	if unit == "items" {
		verb = "has"
	}
	phrase := formatNum(n)
	if unit != "" {
		phrase += " " + unit
	}
	if f.Min != nil && n < *f.Min {
		add(Min, fmt.Sprintf("%s %s %s; %s at least", label, verb, phrase, formatNum(*f.Min)))
	}
	if f.Max != nil && n > *f.Max {
		add(Max, fmt.Sprintf("%s %s %s; %s at most", label, verb, phrase, formatNum(*f.Max)))
	}
}

// labelOf is the field's label, or its name with the first letter capitalised.
func labelOf(f schema.Field) string {
	if f.Label != "" {
		return f.Label
	}
	if f.Name == "" {
		return f.Name
	}
	r, size := utf8.DecodeRuneInString(f.Name)
	return string(unicode.ToUpper(r)) + f.Name[size:]
}

// isEmpty is a missing value, a blank string or an empty list.
func isEmpty(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(x) == ""
	case []any:
		return len(x) == 0
	}
	return false
}

// number returns a numeric value as a float64.
func number(v any) (float64, bool) {
	switch x := v.(type) {
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case float64:
		return x, true
	}
	return 0, false
}

// uniqueKey is the value a unique field is compared by: a string trimmed of white space, or a number. ok is false for an
// empty value, which is never a duplicate, and for other types.
func uniqueKey(f schema.Field, v any) (string, bool) {
	if isEmpty(v) {
		return "", false
	}
	switch f.Type {
	case schema.String, schema.Text:
		if s, ok := v.(string); ok {
			return strings.TrimSpace(s), true
		}
	case schema.Number:
		if n, ok := number(v); ok {
			return strconv.FormatFloat(n, 'g', -1, 64), true
		}
	}
	return "", false
}

// formatNum writes a number without a trailing ".0", for messages.
func formatNum(n float64) string { return strconv.FormatFloat(n, 'f', -1, 64) }
