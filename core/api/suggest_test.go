package api

import (
	"reflect"
	"testing"
)

func TestSuggestValues(t *testing.T) {
	_, url := seedFiles(t, map[string]string{
		"pressroom.yml": "version: 1\ncollections:\n  - name: posts\n    path: posts\n    fields:\n      - {name: title, type: string}\n      - {name: author, type: string}\n      - {name: tags, type: list}\n",
		"posts/a.md":    "---\ntitle: A\nauthor: Sid\ntags: [go, Git]\n---\n",
		"posts/b.md":    "---\ntitle: B\nauthor: Sid\ntags: [git]\n---\n",
		"posts/c.md":    "---\ntitle: C\nauthor: Sam\ntags: rust\n---\n",
	})
	s, site := siteOn(t, url)
	got, err := s.SuggestValues(site.ID, "posts")
	if err != nil {
		t.Fatal(err)
	}
	want := []FieldValues{
		{Field: "author", Values: []string{"Sid"}},
		{Field: "tags", Values: []string{"Git", "go", "rust"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}
