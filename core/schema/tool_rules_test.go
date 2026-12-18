package schema

import (
	"strings"
	"testing"
)

func fieldNamed(t *testing.T, fields []Field, name string) Field {
	t.Helper()
	for _, f := range fields {
		if f.Name == name {
			return f
		}
	}
	t.Fatalf("no field %q in %+v", name, fields)
	return Field{}
}

func warned(warnings []string, part string) bool {
	for _, w := range warnings {
		if strings.Contains(w, part) {
			return true
		}
	}
	return false
}

const decapRulesConfig = `collections:
  - name: posts
    label: Posts
    folder: content/posts
    create: true
    fields:
      - {label: Title, name: title, widget: string, pattern: ['^[A-Za-z ]+$', 'Letters and spaces only']}
      - {label: Bio, name: bio, widget: text, pattern: ['(?<=a)b', 'x']}
      - {label: Rating, name: rating, widget: number, min: 0, max: 5}
      - {label: Tags, name: tags, widget: list, min: 1, max: 3, field: {label: Tag, name: tag, widget: string}}
      - {label: Stars, name: stars, widget: list, min: 1, field: {label: Star, name: star, widget: string}}
      - {label: Count, name: count, widget: string, min: 2}
      - {label: Opt, name: opt, widget: string, required: false}
`

func TestDecapRulesAreRead(t *testing.T) {
	s, err := ParseDecap([]byte(decapRulesConfig))
	if err != nil {
		t.Fatal(err)
	}
	fs := s.Collections[0].Fields

	title := fieldNamed(t, fs, "title")
	if title.Pattern != "^[A-Za-z ]+$" || title.Message != "Letters and spaces only" || !title.Partial || !title.Required {
		t.Errorf("title = %+v", title)
	}
	if bio := fieldNamed(t, fs, "bio"); bio.Pattern != "" || bio.Partial {
		t.Errorf("bio kept a pattern Go cannot compile: %+v", bio)
	}
	if rating := fieldNamed(t, fs, "rating"); rating.Type != Number || *rating.Min != 0 || *rating.Max != 5 {
		t.Errorf("rating = %+v", rating)
	}
	if tags := fieldNamed(t, fs, "tags"); tags.Type != List || *tags.Min != 1 || *tags.Max != 3 {
		t.Errorf("tags = %+v", tags)
	}
	if stars := fieldNamed(t, fs, "stars"); stars.Min != nil || stars.Max != nil {
		t.Errorf("stars with one bound kept it: %+v", stars)
	}
	if count := fieldNamed(t, fs, "count"); count.Min != nil {
		t.Errorf("min on a string widget was kept: %+v", count)
	}
	if opt := fieldNamed(t, fs, "opt"); opt.Required {
		t.Errorf("required: false was not read: %+v", opt)
	}
	for _, part := range []string{"cannot be checked here", "only together", "does not apply min and max"} {
		if !warned(s.Warnings, part) {
			t.Errorf("no warning containing %q in %v", part, s.Warnings)
		}
	}
}

const pagesRulesConfig = `content:
  - name: posts
    type: collection
    path: content/posts
    fields:
      - {name: title, type: string, required: true, pattern: '^[A-Za-z ]+$'}
      - {name: slug, type: string, pattern: {regex: '^[a-z-]+$', message: 'Lower case only'}}
      - {name: summary, type: text, options: {minlength: 10, maxlength: 160}}
      - {name: rating, type: number, options: {min: 0, max: 5}}
      - {name: tags, type: string, list: {min: 1, max: 3}}
      - {name: note, type: string, list: true, options: {maxlength: 5}}
      - {name: count, type: number, pattern: '^[0-9]+$'}
`

func TestPagesCMSRulesAreRead(t *testing.T) {
	s, err := ParsePagesCMS([]byte(pagesRulesConfig))
	if err != nil {
		t.Fatal(err)
	}
	fs := s.Collections[0].Fields

	title := fieldNamed(t, fs, "title")
	if title.Pattern != "^[A-Za-z ]+$" || !title.Partial || !title.Required {
		t.Errorf("title = %+v", title)
	}
	slug := fieldNamed(t, fs, "slug")
	if slug.Pattern != "^[a-z-]+$" || slug.Message != "Lower case only" || !slug.Partial || slug.Required {
		t.Errorf("slug = %+v", slug)
	}
	summary := fieldNamed(t, fs, "summary")
	if summary.Type != Text || *summary.Min != 10 || *summary.Max != 160 {
		t.Errorf("summary = %+v", summary)
	}
	if rating := fieldNamed(t, fs, "rating"); rating.Type != Number || *rating.Min != 0 || *rating.Max != 5 {
		t.Errorf("rating = %+v", rating)
	}
	if tags := fieldNamed(t, fs, "tags"); tags.Type != List || *tags.Min != 1 || *tags.Max != 3 {
		t.Errorf("tags = %+v", tags)
	}
	if note := fieldNamed(t, fs, "note"); note.Type != List || note.Min != nil || note.Max != nil {
		t.Errorf("a list kept item bounds it does not check: %+v", note)
	}
	if count := fieldNamed(t, fs, "count"); count.Pattern != "" {
		t.Errorf("a pattern on a number was kept: %+v", count)
	}
	for _, part := range []string{"items of a list", "applies a pattern to strings and text"} {
		if !warned(s.Warnings, part) {
			t.Errorf("no warning containing %q in %v", part, s.Warnings)
		}
	}
}
