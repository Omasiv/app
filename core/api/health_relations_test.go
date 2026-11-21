package api

import (
	"testing"
	"testing/fstest"

	"github.com/webxsid/pressroom/core/schema"
)

func relationTestSchema() schema.Schema {
	return schema.Schema{Collections: []schema.Collection{
		{
			Name:   "posts",
			Path:   "content/posts",
			Format: schema.YAMLFrontmatter,
			Fields: []schema.Field{
				{Name: "title", Type: schema.String},
				{Name: "series", Label: "Series", Type: schema.Relation, To: "series"},
				{
					Name:  "related",
					Label: "Related",
					Type:  schema.List,
					Of:    schema.Relation,
					To:    "posts",
				},
			},
		},
		{
			Name:   "series",
			Path:   "content/series",
			Format: schema.YAMLFrontmatter,
			Fields: []schema.Field{{Name: "title", Type: schema.String}},
		},
	}}
}

func relationLists(site fstest.MapFS, sch schema.Schema) []EntryList {
	var lists []EntryList
	for _, c := range sch.Collections {
		l, _ := listEntries(site, c, nil, maxEntries)
		lists = append(lists, l)
	}
	return lists
}

func TestBrokenRelations(t *testing.T) {
	site := fstest.MapFS{
		"content/posts/a.md": entryFile(
			"Alpha",
			"series: content/series/go.md\nrelated: [content/posts/b.md, content/posts/gone.md]\n",
		),
		"content/posts/b.md": entryFile("Beta", "series: content/series/missing.md\n"),
		"content/posts/c.md": entryFile(
			"Gamma",
			"series: content/posts/a.md\n",
		), // right path, wrong collection
		"content/posts/d.md":   entryFile("Delta", "series: \"\"\nrelated: []\n"),
		"content/posts/e.md":   entryFile("Echo", ""),
		"content/series/go.md": entryFile("Go", ""),
	}
	sch := relationTestSchema()
	got := brokenRelations(sch, relationLists(site, sch))
	want := map[string]string{
		"content/posts/a.md": "Related: content/posts/gone.md not found",
		"content/posts/b.md": "Series: content/series/missing.md not found",
		"content/posts/c.md": "Series: content/posts/a.md not found",
	}
	if len(got) != len(want) {
		t.Fatalf("issues = %+v", got)
	}
	for _, is := range got {
		if is.Check != "relation" || is.Ref == nil || want[is.Ref.Path] != is.Detail {
			t.Errorf("issue = %+v", is)
		}
		delete(want, is.Ref.Path)
	}
	if len(want) != 0 {
		t.Errorf("missing %v", want)
	}
}

func TestBrokenRelationsNone(t *testing.T) {
	sch := schema.Schema{
		Collections: []schema.Collection{
			{
				Name:   "posts",
				Path:   "content/posts",
				Fields: []schema.Field{{Name: "title", Type: schema.String}},
			},
		},
	}
	site := fstest.MapFS{"content/posts/a.md": entryFile("Alpha", "")}
	if got := brokenRelations(sch, relationLists(site, sch)); got == nil || len(got) != 0 {
		t.Errorf("got %#v", got)
	}
}
