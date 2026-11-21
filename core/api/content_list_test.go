package api

import (
	"strings"
	"testing"
	"time"
)

func rowOf(t *testing.T, s *Service, siteID, path string) EntrySummary {
	t.Helper()
	l, err := s.ListEntries(siteID, "posts")
	if err != nil {
		t.Fatalf("ListEntries: %v", err)
	}
	for _, e := range l.Entries {
		if e.Ref.Path == path {
			return e
		}
	}
	t.Fatalf("%s is not listed", path)
	return EntrySummary{}
}

func TestListEntriesFieldsAndWords(t *testing.T) {
	_, _, s, site := contentSite(t)
	e := rowOf(t, s, site.ID, helloPath)
	tags, _ := e.Fields["tags"].([]any)
	if len(tags) != 2 || tags[0] != "a" || tags[1] != "b" {
		t.Fatalf("tags = %#v", e.Fields["tags"])
	}
	if e.Fields["title"] != "Hello" {
		t.Fatalf("title = %#v", e.Fields["title"])
	}
	if _, ok := e.Fields["body"]; ok {
		t.Fatal("the markdown body is in fields")
	}
	if e.Words != 2 || e.EditedAt != "" {
		t.Fatalf(
			"words = %d, editedAt = %q; want 2 and none for a published row",
			e.Words,
			e.EditedAt,
		)
	}
	if u := rowOf(t, s, site.ID, "content/posts/nodate.md"); len(u.Fields) != 1 ||
		u.Fields["title"] != "Undated" {
		t.Fatalf("undated fields = %#v", u.Fields)
	}
}

func TestListEntriesDraftRowReadsTheDraft(t *testing.T) {
	_, _, s, site := contentSite(t)
	e := open(t, s, site.ID, "posts", helloPath)
	long := strings.Repeat("x", 500)
	save(
		t,
		s,
		site.ID,
		EntryEdit{
			Ref:    e.Ref,
			Base:   e.Base,
			Fields: map[string]any{"title": long},
			Body:   strp("one two three four\n"),
		},
	)
	row := rowOf(t, s, site.ID, helloPath)
	if !row.HasDraft || row.Words != 4 {
		t.Fatalf("row = %+v; want a draft row of 4 words", row)
	}
	if got, _ := row.Fields["title"].(string); len(got) != 200 {
		t.Fatalf("title in fields is %d characters, want it cut at 200", len(got))
	}
	if _, err := time.Parse(time.RFC3339, row.EditedAt); err != nil {
		t.Fatalf("editedAt = %q: %v", row.EditedAt, err)
	}
}

func TestCutValueLeavesEmptyValuesOut(t *testing.T) {
	if _, ok := cutValue(nil); ok {
		t.Fatal("an empty YAML value is listed")
	}
	got, ok := cutValue([]any{nil, "a", []any{"nested"}, "b"})
	list, _ := got.([]any)
	if !ok || len(list) != 2 || list[0] != "a" || list[1] != "b" {
		t.Fatalf("cutValue(list with nil and nested) = %#v", got)
	}
}
