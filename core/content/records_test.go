package content

import (
	"errors"
	"reflect"
	"testing"
	"testing/fstest"
)

func TestRecordsOfADataFile(t *testing.T) {
	site := fstest.MapFS{
		"data/authors.yml": {Data: []byte("sid:\n  name: Sid\nana:\n  title: Ana B\nlee: {}\n")},
		"data/people.yml":  {Data: []byte("people:\n  - id: p1\n    name: Pat\n  - slug: p2\n    title: Quinn\n  - plain\n  - name: no id\n")},
		"data/teams.json":  {Data: []byte(`{"teams": {"b": {"label": "Beta"}, "a": {"name": "Alpha"}}}`)},
		"data/langs.toml":  {Data: []byte("count = 3\nde = \"Deutsch\"\n")},
		"content/x.md":     {Data: []byte("---\ntitle: X\n---\n")},
	}
	for _, c := range []struct {
		file, key string
		want      []Record
	}{
		{"data/authors.yml", "", []Record{{"sid", "Sid"}, {"ana", "Ana B"}, {"lee", "lee"}}}, // file order
		{"data/people.yml", "people", []Record{{"p1", "Pat"}, {"p2", "Quinn"}, {"plain", "plain"}}},
		{"data/teams.json", "teams", []Record{{"a", "Alpha"}, {"b", "Beta"}}}, // sorted
		{"data/langs.toml", "", []Record{{"de", "Deutsch"}}},
		{"data/langs.toml", "count", []Record{}},
		{"data/authors.yml", "missing", []Record{}},
	} {
		got, err := Records(site, c.file, c.key)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s %q = %+v, %v; want %+v", c.file, c.key, got, err, c.want)
		}
	}
	if _, err := Records(site, "data/none.yml", ""); !errors.Is(err, ErrNoDataFile) {
		t.Errorf("a missing file: %v", err)
	}
	if _, err := Records(site, "content/x.md", ""); err == nil {
		t.Error("a post was read as a data file")
	}
}
