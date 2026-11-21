package schema

import (
	"errors"
	"reflect"
	"testing"
)

const relationConfig = `version: 1
collections:
  - name: posts
    path: content/posts
    fields:
      - {name: title, type: string}
      - {name: series, type: relation, to: series}
      - {name: related, type: list, of: relation, to: posts}
      - {name: author, type: ref, file: data/authors.yml}
      - {name: editors, type: list, of: ref, file: data/authors.yml, key: people}
  - name: series
    path: content/series
    fields: [{name: title, type: string}]
`

func TestParseRelationAndRefFields(t *testing.T) {
	s, err := ParsePressroom([]byte(relationConfig))
	if err != nil {
		t.Fatal(err)
	}
	f := s.Collections[0].Fields
	if f[1].Type != Relation || f[1].To != "series" {
		t.Errorf("series = %+v", f[1])
	}
	if f[2].Type != List || f[2].Of != Relation || f[2].To != "posts" {
		t.Errorf("related = %+v", f[2])
	}
	if f[3].Type != Ref || f[3].File != "data/authors.yml" || f[3].Key != "" {
		t.Errorf("author = %+v", f[3])
	}
	if f[4].Of != Ref || f[4].Key != "people" {
		t.Errorf("editors = %+v", f[4])
	}
}

func TestRelationFieldsSurviveWriting(t *testing.T) {
	s, err := ParsePressroom([]byte(relationConfig))
	if err != nil {
		t.Fatal(err)
	}
	out, err := WritePressroom(nil, s.Collections, nil)
	if err != nil {
		t.Fatal(err)
	}
	back, err := ParsePressroom(out)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !reflect.DeepEqual(back.Collections[0].Fields, s.Collections[0].Fields) {
		t.Errorf(
			"round trip:\n%s\n%+v\n%+v",
			out,
			back.Collections[0].Fields,
			s.Collections[0].Fields,
		)
	}
}

func TestRelationAndRefFieldsAreChecked(t *testing.T) {
	post := func(f Field) []Collection {
		return []Collection{
			{
				Name:   "posts",
				Path:   "content/posts",
				Fields: []Field{{Name: "title", Type: String}, f},
			},
			{
				Name:   "series",
				Path:   "content/series",
				Fields: []Field{{Name: "title", Type: String}},
			},
		}
	}
	for name, f := range map[string]Field{
		"relation without a target":    {Name: "x", Type: Relation},
		"relation to nothing":          {Name: "x", Type: Relation, To: "nope"},
		"list of relation, no target":  {Name: "x", Type: List, Of: Relation},
		"list of relation to nothing":  {Name: "x", Type: List, Of: Relation, To: "nope"},
		"ref without a file":           {Name: "x", Type: Ref},
		"list of ref without a file":   {Name: "x", Type: List, Of: Ref},
		"ref file leaving the site":    {Name: "x", Type: Ref, File: "../secret.yml"},
		"ref file with a backslash":    {Name: "x", Type: Ref, File: `data\a.yml`},
		"target on a string":           {Name: "x", Type: String, To: "series"},
		"file on a string":             {Name: "x", Type: String, File: "data/a.yml"},
		"relation nested in an object": {Name: "x", Type: Object, Fields: []Field{{Name: "y", Type: Relation, To: "nope"}}},
	} {
		err := Schema{Collections: post(f)}.Validate()
		if !errors.Is(err, ErrConfig) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	for name, f := range map[string]Field{
		"relation":  {Name: "x", Type: Relation, To: "series"},
		"to itself": {Name: "x", Type: List, Of: Relation, To: "posts"},
		"ref":       {Name: "x", Type: Ref, File: "data/a.yml"},
	} {
		if err := (Schema{Collections: post(f)}).Validate(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
