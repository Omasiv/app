package validate

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/schema"
)

func n(v float64) *float64 { return &v }

func rules(fields ...schema.Field) []schema.Field { return fields }

func rulesOf(issues []Issue) []string {
	var out []string
	for _, i := range issues {
		out = append(out, i.Field+":"+i.Rule)
	}
	return out
}

func TestRequired(t *testing.T) {
	fields := rules(
		schema.Field{Name: "title", Label: "Title", Type: schema.String, Required: true},
		schema.Field{Name: "draft", Type: schema.Boolean, Required: true},
		schema.Field{Name: "count", Type: schema.Number, Required: true},
		schema.Field{Name: "tags", Type: schema.List, Required: true},
	)
	got := Entry(fields, map[string]any{"title": "   ", "tags": []any{}}, "a.md", nil)
	if !reflect.DeepEqual(
		rulesOf(got),
		[]string{"title:required", "draft:required", "count:required", "tags:required"},
	) {
		t.Fatalf("issues = %+v", got)
	}
	if got[0].Message != "Title is required" {
		t.Errorf("message = %q", got[0].Message)
	}
	// false and 0 are values.
	ok := Entry(
		fields,
		map[string]any{"title": "x", "draft": false, "count": 0.0, "tags": []any{"a"}},
		"a.md",
		nil,
	)
	if len(ok) != 0 {
		t.Errorf("false and 0 count as present: %+v", ok)
	}
}

func TestMinMaxPerType(t *testing.T) {
	fields := rules(
		schema.Field{Name: "title", Label: "Title", Type: schema.String, Min: n(3), Max: n(5)},
		schema.Field{Name: "rating", Type: schema.Number, Min: n(1), Max: n(5)},
		schema.Field{Name: "tags", Type: schema.List, Min: n(1), Max: n(2)},
	)
	got := Entry(
		fields,
		map[string]any{"title": "ab", "rating": 6.0, "tags": []any{"a", "b", "c"}},
		"a.md",
		nil,
	)
	want := map[string]string{
		"title:min":  "Title is 2 characters; at least 3",
		"rating:max": "rating is 6; at most 5",
		"tags:max":   "tags has 3 items; at most 2",
	}
	if len(got) != 3 {
		t.Fatalf("issues = %+v", got)
	}
	for _, i := range got {
		if want[i.Field+":"+i.Rule] != i.Message {
			t.Errorf("%s:%s = %q", i.Field, i.Rule, i.Message)
		}
	}
	if got := Entry(fields, map[string]any{"title": "abcdef", "rating": 0.0}, "a.md", nil); !reflect.DeepEqual(
		rulesOf(got),
		[]string{"title:max", "rating:min"},
	) {
		t.Errorf("%+v", got)
	}
	if got := Entry(fields, map[string]any{"title": "abcd", "rating": 3.0, "tags": []any{"a"}}, "a.md", nil); len(
		got,
	) != 0 {
		t.Errorf("within the limits: %+v", got)
	}
}

func TestLengthCountsCharactersNotBytes(t *testing.T) {
	f := rules(schema.Field{Name: "t", Type: schema.String, Max: n(4)})
	if got := Entry(f, map[string]any{"t": "héllo"}, "a.md", nil); len(got) != 1 ||
		!strings.Contains(got[0].Message, "5 characters") {
		t.Errorf("%+v", got)
	}
	if got := Entry(f, map[string]any{"t": "日本語日"}, "a.md", nil); len(got) != 0 {
		t.Errorf("4 characters: %+v", got)
	}
}

func TestNumbersOfEveryShape(t *testing.T) {
	f := rules(schema.Field{Name: "r", Type: schema.Number, Max: n(5)})
	for _, v := range []any{6, int64(6), uint64(6), 6.0, json.Number("6")} {
		if got := Entry(f, map[string]any{"r": v}, "a.md", nil); len(got) != 1 {
			t.Errorf("%T: %+v", v, got)
		}
	}
	// Not a number at all: another rule's business (the form), not a crash.
	if got := Entry(f, map[string]any{"r": "six"}, "a.md", nil); len(got) != 0 {
		t.Errorf("%+v", got)
	}
}

func TestPatternMatchesTheWholeValue(t *testing.T) {
	f := rules(schema.Field{Name: "slug", Label: "Slug", Type: schema.String, Pattern: `[a-z]+`})
	if got := Entry(f, map[string]any{"slug": "abc"}, "a.md", nil); len(got) != 0 {
		t.Errorf("%+v", got)
	}
	got := Entry(f, map[string]any{"slug": "abc1"}, "a.md", nil)
	if len(got) != 1 || got[0].Rule != "pattern" ||
		got[0].Message != "Slug doesn't match the pattern [a-z]+" {
		t.Errorf("a partial match is not a match: %+v", got)
	}
	if got := Entry(f, map[string]any{"slug": ""}, "a.md", nil); len(got) != 0 {
		t.Errorf("an empty value passes: %+v", got)
	}
}

func TestACustomMessageReplacesTheWording(t *testing.T) {
	f := rules(
		schema.Field{
			Name:     "slug",
			Type:     schema.String,
			Required: true,
			Pattern:  `[a-z]+`,
			Message:  "Use lower-case letters",
		},
	)
	for _, vals := range []map[string]any{{}, {"slug": "A1"}} {
		got := Entry(f, vals, "a.md", nil)
		if len(got) != 1 || got[0].Message != "Use lower-case letters" {
			t.Errorf("%v: %+v", vals, got)
		}
	}
}

func TestUnique(t *testing.T) {
	f := rules(
		schema.Field{Name: "slug", Label: "Slug", Type: schema.String, Unique: true},
		schema.Field{Name: "n", Type: schema.Number, Unique: true},
	)
	idx := NewIndex(f)
	idx.Add("content/posts/a.md", map[string]any{"slug": "hello", "n": 1.0})
	idx.Add("content/posts/b.md", map[string]any{"slug": " world ", "n": 2.0})
	idx.Add("content/posts/c.md", map[string]any{"slug": "", "n": 3.0})
	idx.Add("content/posts/d.md", map[string]any{"slug": ""})

	got := Entry(f, map[string]any{"slug": "hello", "n": 2.0}, "content/posts/e.md", idx)
	if !reflect.DeepEqual(rulesOf(got), []string{"slug:unique", "n:unique"}) {
		t.Fatalf("%+v", got)
	}
	if got[0].Message != "Slug is already used by content/posts/a.md" {
		t.Errorf("message = %q", got[0].Message)
	}
	// Trimmed, so " world" clashes with "world ".
	if got := Entry(f, map[string]any{"slug": "world"}, "content/posts/e.md", idx); len(got) != 1 {
		t.Errorf("trimmed comparison: %+v", got)
	}
	// An entry is not a duplicate of itself, and empty values never clash.
	if got := Entry(f, map[string]any{"slug": "hello", "n": 1.0}, "content/posts/a.md", idx); len(
		got,
	) != 0 {
		t.Errorf("itself: %+v", got)
	}
	if got := Entry(f, map[string]any{"slug": ""}, "content/posts/e.md", idx); len(got) != 0 {
		t.Errorf("empty: %+v", got)
	}
	// Case-sensitive.
	if got := Entry(f, map[string]any{"slug": "Hello"}, "content/posts/e.md", idx); len(got) != 0 {
		t.Errorf("case: %+v", got)
	}
	// Nil index: nothing to compare with.
	if got := Entry(f, map[string]any{"slug": "hello"}, "x.md", nil); len(got) != 0 {
		t.Errorf("no index: %+v", got)
	}
}

func TestUniqueReportsEachEntryOfAClashOnce(t *testing.T) {
	f := rules(schema.Field{Name: "slug", Type: schema.String, Unique: true})
	idx := NewIndex(f)
	idx.Add("a.md", map[string]any{"slug": "x"})
	idx.Add("b.md", map[string]any{"slug": "x"})
	idx.Add("c.md", map[string]any{"slug": "x"})
	// Each of the three sees another one using the value; the message names the first other.
	for path, other := range map[string]string{"a.md": "b.md", "b.md": "a.md", "c.md": "a.md"} {
		got := Entry(f, map[string]any{"slug": "x"}, path, idx)
		if len(got) != 1 || !strings.HasSuffix(got[0].Message, "by "+other) {
			t.Errorf("%s: %+v", path, got)
		}
	}
}

func TestNestedObjectFields(t *testing.T) {
	f := rules(schema.Field{Name: "seo", Type: schema.Object, Fields: []schema.Field{
		{Name: "description", Label: "Description", Type: schema.Text, Required: true, Max: n(10)},
	}})
	got := Entry(
		f,
		map[string]any{"seo": map[string]any{"description": "far too long for this"}},
		"a.md",
		nil,
	)
	if len(got) != 1 || got[0].Field != "seo.description" || got[0].Rule != "max" {
		t.Fatalf("%+v", got)
	}
	if got := Entry(f, map[string]any{}, "a.md", nil); len(got) != 1 ||
		got[0].Field != "seo.description" ||
		got[0].Rule != "required" {
		t.Errorf("a missing object still has a required field: %+v", got)
	}
	if got := Entry(f, map[string]any{"seo": "not an object"}, "a.md", nil); len(got) != 1 {
		t.Errorf("%+v", got)
	}
}

func TestFieldsWithoutRulesAndSkippedTypes(t *testing.T) {
	f := rules(
		schema.Field{Name: "a", Type: schema.String},
		schema.Field{
			Name:   "links",
			Type:   schema.List,
			Of:     schema.Object,
			Fields: []schema.Field{{Name: "url", Type: schema.String, Required: true}},
		},
	)
	if got := Entry(f, map[string]any{"links": []any{map[string]any{}}}, "a.md", nil); len(
		got,
	) != 0 {
		t.Errorf("fields inside lists of objects are not checked yet: %+v", got)
	}
}

func TestIssuesCarryTheFieldsLabelOrName(t *testing.T) {
	got := Entry(
		rules(schema.Field{Name: "title", Type: schema.String, Required: true}),
		map[string]any{},
		"a.md",
		nil,
	)
	if got[0].Message != "title is required" {
		t.Errorf("%q", got[0].Message)
	}
}
