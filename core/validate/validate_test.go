package validate

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/schema"
)

func f64(v float64) *float64 { return &v }

var posts = []schema.Field{
	{Name: "title", Type: schema.String, Required: true, Min: f64(3), Max: f64(10)},
	{Name: "slug", Type: schema.String, Pattern: "^[a-z0-9-]+$", Unique: true},
	{Name: "rating", Type: schema.Number, Min: f64(0), Max: f64(5.5)},
	{Name: "tags", Type: schema.List, Max: f64(2)},
	{Name: "seo", Type: schema.Object, Fields: []schema.Field{
		{Name: "description", Type: schema.Text, Max: f64(20)},
	}},
}

func rulesOf(issues []Issue) []string {
	var out []string
	for _, is := range issues {
		out = append(out, is.Field+":"+is.Rule)
	}
	return out
}

func TestEachRuleAndItsWording(t *testing.T) {
	got, err := Entry(posts, map[string]any{
		"title":  "Hi",
		"slug":   "Not Valid",
		"rating": 6.0,
		"tags":   []any{"a", "b", "c"},
		"seo":    map[string]any{"description": strings.Repeat("x", 21)},
	}, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"title:min", "slug:pattern", "rating:max", "tags:max", "seo.description:max"}
	if !reflect.DeepEqual(rulesOf(got), want) {
		t.Fatalf("issues = %v, want %v", rulesOf(got), want)
	}
	msgs := map[string]string{
		"title:min":           "Title is 2 characters; 3 at least",
		"slug:pattern":        "Slug does not match the pattern ^[a-z0-9-]+$",
		"rating:max":          "Rating is 6; 5.5 at most",
		"tags:max":            "Tags has 3 items; 2 at most",
		"seo.description:max": "Description is 21 characters; 20 at most",
	}
	for _, is := range got {
		if w := msgs[is.Field+":"+is.Rule]; is.Message != w {
			t.Errorf("%s: message = %q, want %q", is.Field, is.Message, w)
		}
	}
}

func TestRequiredAndEmptyValues(t *testing.T) {
	got, err := Entry(posts, map[string]any{"title": "   ", "rating": nil, "tags": []any{}}, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"title:required"}; !reflect.DeepEqual(rulesOf(got), want) {
		t.Fatalf("issues = %v, want %v (empty values pass all rules but required)", rulesOf(got), want)
	}
	if got[0].Message != "Title is required" {
		t.Fatalf("message = %q", got[0].Message)
	}
}

func TestRequiredMessageOverride(t *testing.T) {
	fields := []schema.Field{{Name: "title", Type: schema.String, Required: true, Message: "Give it a name"}}
	got, _ := Entry(fields, nil, nil, "")
	if len(got) != 1 || got[0].Message != "Give it a name" {
		t.Fatalf("issues = %+v", got)
	}
}

func TestPatternMustMatchTheWholeValue(t *testing.T) {
	fields := []schema.Field{{Name: "code", Type: schema.String, Pattern: "[a-z]+"}}
	for v, bad := range map[string]bool{"abc": false, "abc1": true, "x abc": true} {
		got, err := Entry(fields, map[string]any{"code": v}, nil, "")
		if err != nil {
			t.Fatal(err)
		}
		if (len(got) == 1) != bad {
			t.Errorf("%q: issues = %v, want bad=%v", v, rulesOf(got), bad)
		}
	}
}

func TestAPatternThatDoesNotCompileIsAnError(t *testing.T) {
	fields := []schema.Field{{Name: "code", Type: schema.String, Pattern: "(["}}
	if _, err := Entry(fields, map[string]any{"code": "x"}, nil, ""); err == nil {
		t.Fatal("want an error for a pattern that does not compile")
	}
}

func TestUniqueAcrossEntries(t *testing.T) {
	ix := NewIndex()
	ix.Add("posts/a.md", posts, map[string]any{"slug": "hello"})
	ix.Add("posts/b.md", posts, map[string]any{"slug": " world "})
	ix.Add("posts/c.md", posts, map[string]any{"slug": ""})

	// A new entry with a used slug is a duplicate of the first holder, in path order.
	got, _ := Entry(posts, map[string]any{"title": "New post", "slug": "hello"}, ix, "posts/new.md")
	if want := []string{"slug:unique"}; !reflect.DeepEqual(rulesOf(got), want) {
		t.Fatalf("issues = %v, want %v", rulesOf(got), want)
	}
	if got[0].Message != "Slug is already used by posts/a.md" {
		t.Fatalf("message = %q", got[0].Message)
	}
	// Trimmed before comparing.
	if got, _ := Entry(posts, map[string]any{"title": "New post", "slug": "world"}, ix, "posts/new.md"); len(got) != 1 {
		t.Fatalf("trimmed duplicate not found: %v", rulesOf(got))
	}
	// An entry is never a duplicate of itself.
	if got, _ := Entry(posts, map[string]any{"title": "Hello", "slug": "hello"}, ix, "posts/a.md"); len(got) != 0 {
		t.Fatalf("an entry was a duplicate of itself: %v", rulesOf(got))
	}
	// An empty value is never a duplicate.
	if got, _ := Entry(posts, map[string]any{"title": "Hello", "slug": ""}, ix, "posts/new.md"); len(got) != 0 {
		t.Fatalf("an empty value was a duplicate: %v", rulesOf(got))
	}
}

func TestNilIndexChecksNoUniqueness(t *testing.T) {
	got, err := Entry(posts, map[string]any{"title": "Hello", "slug": "hello"}, nil, "")
	if err != nil || len(got) != 0 {
		t.Fatalf("issues = %v, %v", rulesOf(got), err)
	}
	if !HasUnique(posts) || HasUnique(posts[:1]) {
		t.Fatal("HasUnique gave the wrong answer")
	}
}

func TestPartialPatternMatchesAnywhere(t *testing.T) {
	whole := []schema.Field{{Name: "code", Type: schema.String, Pattern: "[a-z]+"}}
	partial := []schema.Field{{Name: "code", Type: schema.String, Pattern: "[a-z]+", Partial: true}}
	text := []schema.Field{{Name: "bio", Type: schema.Text, Pattern: "[A-Z][a-z ]+"}}
	cases := []struct {
		fields []schema.Field
		value  string
		bad    bool
	}{
		{whole, "abc1", true},    // whole value only
		{partial, "abc1", false}, // a match anywhere passes
		{partial, "123", true},   // no match anywhere fails
		{text, "Hello there", false},
		{text, "hello there", true}, // a text field takes a pattern too
	}
	for _, c := range cases {
		got, err := Entry(c.fields, map[string]any{c.fields[0].Name: c.value}, nil, "")
		if err != nil {
			t.Fatal(err)
		}
		if (len(got) == 1) != c.bad {
			t.Errorf("%q with %+v: issues = %v, want bad=%v", c.value, c.fields[0], rulesOf(got), c.bad)
		}
	}
}
