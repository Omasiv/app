package content

import (
	"fmt"
	"io/fs"
	"strings"

	"github.com/Omasiv/app/core/frontmatter"
	"github.com/Omasiv/app/core/schema"
)

// Summary is one row of a collection's entry list.
type Summary struct {
	Ref   Ref    `json:"ref"`
	Slug  string `json:"slug"`
	Title string `json:"title"`
	Date  string `json:"date"` // as written in the file; "" if none
	// HasDraft: a draft changes this entry. DraftOnly: the entry exists only in a draft so far.
	HasDraft  bool `json:"hasDraft"`
	DraftOnly bool `json:"draftOnly"`
	// Pending is "delete" when a draft deletes the entry; the row then shows the publish branch's version.
	Pending  string `json:"pending,omitempty"`
	EditedAt string `json:"editedAt"` // RFC 3339 time of the draft's last save; "" when there is no draft
	// Fields holds the entry's scalar and list values the collection's schema declares (not markdown,
	// object or raw fields), strings cut at 200 characters and lists at 20 items, for filtering the list.
	Fields map[string]any `json:"fields"`
	Words  int            `json:"words"` // words in the body
}

const (
	maxFieldText  = 200
	maxFieldItems = 20
)

// summarise reads an entry file's title, date and listed fields. A file that cannot be read or parsed is
// still listed, titled by its slug.
func summarise(site fs.FS, p string, fields []schema.Field) Summary {
	s := Summary{Ref: Ref{Path: p}, Slug: Slug(p), Fields: map[string]any{}}
	s.Title = s.Slug
	data, err := fs.ReadFile(site, p)
	if err != nil {
		return s
	}
	doc, err := frontmatter.Parse(data)
	if err != nil {
		return s
	}
	f := doc.Fields()
	s.Title = TitleOf(f, s.Slug)
	s.Date = firstText(f, "date", "pubDate", "published", "publishDate")
	s.Words = len(strings.Fields(string(doc.Body())))
	for _, sf := range fields {
		if v, ok := f[sf.Name]; ok && listable(sf) {
			if cut, ok := cutValue(v); ok {
				s.Fields[sf.Name] = cut
			}
		}
	}
	return s
}

// TitleOf is an entry's title: its title, name or heading field, else its slug. The same rule titles every list row.
func TitleOf(fields map[string]any, slug string) string {
	if t := firstText(fields, "title", "name", "heading"); t != "" {
		return t
	}
	return slug
}

// listable says whether a field's value is shown in list rows: scalars and lists of scalars.
func listable(f schema.Field) bool {
	switch f.Type {
	case schema.String, schema.Text, schema.Number, schema.Boolean, schema.Date, schema.DateTime,
		schema.Select, schema.Image, schema.Relation, schema.Ref:
		return true
	case schema.List:
		return f.Of != schema.Object && f.Of != schema.Markdown && f.Of != schema.Raw && f.Of != schema.List
	}
	return false
}

// cutValue shortens strings and lists for a list row; values that are not scalars or lists of scalars are
// left out.
func cutValue(v any) (any, bool) {
	switch x := v.(type) {
	case nil:
		return nil, false // an empty YAML value
	case string:
		if r := []rune(x); len(r) > maxFieldText {
			return string(r[:maxFieldText]), true
		}
		return x, true
	case bool, int, int64, float64, uint64:
		return x, true
	case []any:
		out := make([]any, 0, len(x))
		for _, it := range x {
			if len(out) == maxFieldItems {
				break
			}
			c, ok := cutValue(it)
			if _, nested := it.([]any); !ok || nested || it == nil {
				continue
			}
			out = append(out, c)
		}
		return out, true
	}
	return fmt.Sprint(v), true
}

// firstText is the first of keys present with a scalar value, as text.
func firstText(f map[string]any, keys ...string) string {
	for _, k := range keys {
		switch v := f[k].(type) {
		case string:
			if v != "" {
				return v
			}
		case nil, map[string]any, []any:
		default:
			return fmt.Sprint(v)
		}
	}
	return ""
}
