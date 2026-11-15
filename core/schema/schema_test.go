package schema

import (
	"errors"
	"strings"
	"testing"
)

func TestLabelFor(t *testing.T) {
	tests := map[string]string{
		"pubDate": "Pub Date", "x_legacy_id": "X Legacy Id", "title": "Title", "heroImage": "Hero Image",
		"seo-title": "Seo Title", "URL": "URL", "ogImageURL": "Og Image URL", "": "", "_posts": "Posts", "a__b": "A B",
	}
	for in, want := range tests {
		if got := labelFor(in); got != want {
			t.Errorf("labelFor(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestValidate(t *testing.T) {
	ok := Collection{Name: "posts", Path: "content/posts", Filename: "{slug}.md", Format: YAMLFrontmatter,
		Fields: []Field{{Name: "title", Type: String}}}
	with := func(change func(*Collection)) Schema {
		c := ok
		c.Fields = append([]Field{}, ok.Fields...)
		change(&c)
		return Schema{Collections: []Collection{c}}
	}
	deep := Field{Name: "f", Type: String}
	for range 6 {
		deep = Field{Name: "f", Type: Object, Fields: []Field{deep}}
	}
	bad := map[string]Schema{
		"name":    with(func(c *Collection) { c.Name = "" }),
		"posts":   {Collections: []Collection{ok, ok}},
		"path":    with(func(c *Collection) { c.Path = "" }),
		"path ":   with(func(c *Collection) { c.Path = "/abs" }),
		"path  ":  with(func(c *Collection) { c.Path = "a/../../b" }),
		"format":  with(func(c *Collection) { c.Format = "xml" }),
		"colour":  with(func(c *Collection) { c.Fields = []Field{{Name: "x", Type: "colour"}} }),
		"title":   with(func(c *Collection) { c.Fields = append(c.Fields, Field{Name: "title", Type: Text}) }),
		"name ":   with(func(c *Collection) { c.Fields = []Field{{Type: String}} }),
		"options": with(func(c *Collection) { c.Fields = []Field{{Name: "s", Type: Select}} }),
		"of":      with(func(c *Collection) { c.Fields = []Field{{Name: "s", Type: String, Of: String}} }),
		"of ":     with(func(c *Collection) { c.Fields = []Field{{Name: "s", Type: List, Of: "colour"}} }),
		"deep":    with(func(c *Collection) { c.Fields = []Field{deep} }),
		"inner": with(func(c *Collection) {
			c.Fields = []Field{{Name: "o", Type: Object, Fields: []Field{{Name: "inner", Type: "nope"}}}}
		}),
	}
	for want, s := range bad {
		err := s.Validate()
		if !errors.Is(err, ErrConfig) || !strings.Contains(err.Error(), strings.TrimSpace(want)) {
			t.Errorf("%q: err = %v, want ErrConfig mentioning it", want, err)
		}
	}
	good := with(func(c *Collection) {
		c.Fields = append(c.Fields, Field{Name: "tags", Type: List, Of: String},
			Field{Name: "o", Type: Object, Fields: []Field{{Name: "title", Type: String}}}, // same name, other parent
			Field{Name: "s", Type: Select, Options: []string{"a"}})
	})
	if err := good.Validate(); err != nil {
		t.Errorf("valid schema: %v", err)
	}
	if err := (Schema{}).Validate(); err != nil {
		t.Errorf("empty schema: %v", err)
	}
}
