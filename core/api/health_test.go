package api

import (
	"testing"
	"testing/fstest"
	"time"

	"github.com/webxsid/pressroom/core/schema"
)

func TestOldDrafts(t *testing.T) {
	now := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	ago := func(d int) time.Time { return now.Add(-time.Duration(d) * 24 * time.Hour) }
	mk := func(name string, at time.Time, coll string) DraftSummary {
		return DraftSummary{Draft: DraftRef{Name: name, Rev: "r", Entry: EntryRef{Collection: coll, Path: name + ".md"}}, Title: "T " + name, Collection: coll, UpdatedAt: at}
	}
	ds := []DraftSummary{
		mk("d29", ago(29), "posts"), mk("d30", ago(30), "posts"), mk("d31", ago(31), "posts"),
		mk("d90", ago(90), "posts"), mk("zero", time.Time{}, "posts"), mk("loose", ago(40), ""),
	}
	got := oldDrafts(ds, now)
	if len(got) != 3 {
		t.Fatalf("got %d issues: %+v", len(got), got)
	}
	// oldest first: d90, loose (40), d31
	order := []string{"d90", "loose", "d31"}
	details := []string{"Last saved 90 days ago", "Last saved 40 days ago", "Last saved 31 days ago"}
	for i, g := range got {
		if g.Check != "draft" || g.Draft == nil || g.Draft.Name != order[i] || g.Detail != details[i] || g.Title != "T "+order[i] {
			t.Errorf("issue %d = %+v", i, g)
		}
	}
	if got[0].Ref == nil || got[0].Ref.Collection != "posts" {
		t.Errorf("collection draft ref = %+v", got[0].Ref)
	}
	if got[1].Ref != nil {
		t.Errorf("loose draft ref = %+v, want nil", got[1].Ref)
	}
	if e := oldDrafts(nil, now); e == nil || len(e) != 0 {
		t.Errorf("empty = %#v, want non-nil empty", e)
	}
}

func postsCollection(fields ...schema.Field) schema.Collection {
	return schema.Collection{Name: "posts", Path: "content/posts", Format: "yaml", Fields: fields}
}

func TestDescriptionField(t *testing.T) {
	f := func(names ...string) schema.Collection {
		var fs []schema.Field
		for _, n := range names {
			fs = append(fs, schema.Field{Name: n, Type: schema.String})
		}
		return postsCollection(fs...)
	}
	for _, c := range []struct {
		c    schema.Collection
		want string
	}{
		{f("title", "summary", "description"), "description"},
		{f("summary", "excerpt"), "summary"},
		{f("excerpt"), "excerpt"},
		{f("title"), ""},
	} {
		if got := descriptionField(c.c); got != c.want {
			t.Errorf("descriptionField = %q, want %q", got, c.want)
		}
	}
}

func TestMissingDescriptions(t *testing.T) {
	site := fstest.MapFS{
		"content/posts/a.md": {Data: []byte("---\ntitle: A\ndescription: fine\n---\nbody\n")},
		"content/posts/b.md": {Data: []byte("---\ntitle: B\ndescription: \"   \"\n---\nbody\n")},
		"content/posts/c.md": {Data: []byte("---\ntitle: C\n---\nbody\n")},
	}
	c := postsCollection(schema.Field{Name: "title", Type: schema.String}, schema.Field{Name: "description", Type: schema.Text})
	got, entries, trunc, err := missingDescriptions(site, c)
	if err != nil || trunc || entries != 3 || len(got) != 2 {
		t.Fatalf("got %+v entries=%d trunc=%v err=%v", got, entries, trunc, err)
	}
	paths := map[string]HealthIssue{}
	for _, g := range got {
		paths[g.Ref.Path] = g
	}
	for _, p := range []string{"content/posts/b.md", "content/posts/c.md"} {
		g, ok := paths[p]
		if !ok || g.Check != "seo" || g.Detail != "No description" || g.Ref.Collection != "posts" {
			t.Errorf("%s = %+v", p, g)
		}
	}
	if paths["content/posts/c.md"].Title != "C" {
		t.Errorf("title = %q", paths["content/posts/c.md"].Title)
	}
}

func TestMissingDescriptionsSkipsCollectionWithoutField(t *testing.T) {
	site := fstest.MapFS{"content/posts/a.md": {Data: []byte("no front matter\n")}}
	got, entries, _, err := missingDescriptions(site, postsCollection(schema.Field{Name: "title", Type: schema.String}))
	if err != nil || len(got) != 0 || entries != 1 {
		t.Fatalf("got %+v entries=%d err=%v", got, entries, err)
	}
}
