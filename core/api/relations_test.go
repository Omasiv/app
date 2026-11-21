package api

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/webxsid/pressroom/core/secrets"
)

const relationsConfig = `version: 1
collections:
  - name: posts
    path: content/posts
    fields:
      - {name: title, type: string}
      - {name: series, type: relation, to: series}
      - {name: related, type: list, of: relation, to: posts}
      - {name: author, type: ref, file: data/authors.yml}
  - name: series
    path: content/series
    fields: [{name: title, type: string}]
`

func relationsSite(t *testing.T, files map[string]string) (*Service, SiteSummary) {
	t.Helper()
	files["pressroom.yml"] = relationsConfig
	_, url := seedFiles(t, files)
	s, err := New(t.TempDir(), secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	return s, site
}

func TestRelationOptions(t *testing.T) {
	s, site := relationsSite(t, map[string]string{
		"content/series/go.md":   "---\ntitle: Go series\n---\n",
		"content/series/rust.md": "---\ntitle: Rust series\n---\n",
		"content/series/ada.md":  "---\ntitle: Ada series\n---\n",
	})
	got, err := s.RelationOptions(site.ID, "series")
	if err != nil {
		t.Fatal(err)
	}
	want := []Option{
		{Value: "content/series/ada.md", Label: "Ada series"},
		{Value: "content/series/go.md", Label: "Go series"},
		{Value: "content/series/rust.md", Label: "Rust series"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("options = %+v", got)
	}
	empty, err := s.RelationOptions(site.ID, "posts")
	if err != nil || empty == nil || len(empty) != 0 {
		t.Errorf("empty = %#v, %v", empty, err)
	}
	if _, err := s.RelationOptions(site.ID, "nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown collection: %v", err)
	}
	if _, err := s.RelationOptions("nope", "series"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown site: %v", err)
	}
}

func TestDataRefOptions(t *testing.T) {
	s, site := relationsSite(t, map[string]string{
		"data/authors.yml": "sid:\n  name: Sid\nana:\n  title: Ana B\nlee: {}\n",
		"data/people.yml":  "people:\n  - id: p1\n    name: Pat\n  - slug: p2\n    title: Quinn\n  - plain\n  - name: no id\n",
		"data/teams.json":  `{"teams": {"b": {"label": "Beta"}, "a": {"name": "Alpha"}}}`,
		"data/scalars.yml": "count: 3\nde: Deutsch\n",
	})
	cases := []struct {
		file, key string
		want      []Option
	}{
		{
			"data/authors.yml",
			"",
			[]Option{{"sid", "Sid"}, {"ana", "Ana B"}, {"lee", "lee"}},
		}, // file order
		{"data/people.yml", "people", []Option{{"p1", "Pat"}, {"p2", "Quinn"}, {"plain", "plain"}}},
		{
			"data/teams.json",
			"teams",
			[]Option{{"a", "Alpha"}, {"b", "Beta"}},
		}, // no order inside: sorted
	}
	for _, c := range cases {
		got, err := s.DataRefOptions(site.ID, c.file, c.key)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s %q = %+v, %v; want %+v", c.file, c.key, got, err, c.want)
		}
	}
	if got, err := s.DataRefOptions(site.ID, "data/scalars.yml", "count"); err != nil ||
		got == nil ||
		len(got) != 0 {
		t.Errorf("not a list of records: %#v %v", got, err)
	}
	if got, err := s.DataRefOptions(site.ID, "data/scalars.yml", ""); err != nil ||
		!reflect.DeepEqual(got, []Option{{"de", "Deutsch"}}) {
		t.Errorf("id to label: %#v %v", got, err)
	}
	if got, err := s.DataRefOptions(site.ID, "data/authors.yml", "missing"); err != nil ||
		len(got) != 0 {
		t.Errorf("missing key: %#v %v", got, err)
	}
	for _, bad := range []string{"../x.yml", "/etc/passwd", `data\a.yml`, ""} {
		if _, err := s.DataRefOptions(site.ID, bad, ""); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	if _, err := s.DataRefOptions(site.ID, "data/none.yml", ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing file: %v", err)
	}
	if _, err := s.DataRefOptions(site.ID, "content/series/x.md", ""); err == nil {
		t.Errorf("a markdown file is not a data file")
	}
}
