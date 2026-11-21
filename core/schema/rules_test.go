package schema

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

const rulesConfig = `version: 1
collections:
  - name: posts
    path: content/posts
    fields:
      - {name: title, type: string, required: true, min: 3, max: 80}
      - {name: slug, type: string, pattern: "^[a-z0-9-]+$", unique: true, message: "Use lower-case letters, digits and dashes, once per site"}
      - {name: rating, type: number, min: 0, max: 5.5}
      - {name: tags, type: list, max: 8}
      - name: seo
        type: object
        fields:
          - {name: description, type: text, max: 160}
`

func TestParseRules(t *testing.T) {
	s, err := ParsePressroom([]byte(rulesConfig))
	if err != nil {
		t.Fatal(err)
	}
	f := s.Collections[0].Fields
	f64 := func(v float64) *float64 { return &v }
	if f[0].Min == nil || *f[0].Min != 3 || *f[0].Max != 80 || !f[0].Required {
		t.Errorf("title = %+v", f[0])
	}
	if f[1].Pattern != "^[a-z0-9-]+$" || !f[1].Unique ||
		!strings.HasPrefix(f[1].Message, "Use lower-case") ||
		f[1].Min != nil {
		t.Errorf("slug = %+v", f[1])
	}
	if !reflect.DeepEqual(f[2].Min, f64(0)) || !reflect.DeepEqual(f[2].Max, f64(5.5)) {
		t.Errorf("rating = %+v", f[2])
	}
	if f[3].Max == nil || *f[3].Max != 8 || f[3].Min != nil {
		t.Errorf("tags = %+v", f[3])
	}
	if d := f[4].Fields[0]; d.Max == nil || *d.Max != 160 {
		t.Errorf("seo.description = %+v", d)
	}
}

func TestRulesSurviveWriting(t *testing.T) {
	s, err := ParsePressroom([]byte(rulesConfig))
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
	if strings.Contains(string(out), "min: 0\n") && !strings.Contains(string(out), "rating") {
		t.Error("odd output")
	}
}

func TestRulesAreChecked(t *testing.T) {
	n := func(v float64) *float64 { return &v }
	post := func(f Field) []Collection {
		return []Collection{
			{
				Name:   "posts",
				Path:   "content/posts",
				Fields: []Field{{Name: "title", Type: String}, f},
			},
		}
	}
	bad := map[string]Field{
		"min on a boolean":          {Name: "x", Type: Boolean, Min: n(1)},
		"max on a date":             {Name: "x", Type: Date, Max: n(1)},
		"min on a select":           {Name: "x", Type: Select, Options: []string{"a"}, Min: n(1)},
		"min above max":             {Name: "x", Type: Number, Min: n(5), Max: n(1)},
		"a negative length":         {Name: "x", Type: String, Min: n(-1)},
		"a fractional length":       {Name: "x", Type: String, Max: n(2.5)},
		"a fractional count":        {Name: "x", Type: List, Max: n(2.5)},
		"a pattern that is not RE2": {Name: "x", Type: String, Pattern: "(?<=a)b"},
		"a broken pattern":          {Name: "x", Type: String, Pattern: "[a-"},
		"a pattern on a number":     {Name: "x", Type: Number, Pattern: "^1$"},
		"unique on an object":       {Name: "x", Type: Object, Unique: true},
		"unique on a list":          {Name: "x", Type: List, Unique: true},
		"a message with no rule":    {Name: "x", Type: String, Message: "hm"},
	}
	for name, f := range bad {
		if err := (Schema{Collections: post(f)}).Validate(); !errors.Is(err, ErrConfig) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	good := map[string]Field{
		"length":            {Name: "x", Type: String, Min: n(1), Max: n(10)},
		"text length":       {Name: "x", Type: Text, Max: n(160)},
		"value":             {Name: "x", Type: Number, Min: n(-2.5), Max: n(2.5)},
		"count":             {Name: "x", Type: List, Max: n(3)},
		"pattern":           {Name: "x", Type: String, Pattern: `^\d{4}-\d{2}$`},
		"unique string":     {Name: "x", Type: String, Unique: true},
		"unique number":     {Name: "x", Type: Number, Unique: true},
		"message with rule": {Name: "x", Type: String, Max: n(3), Message: "Too long"},
		"required alone":    {Name: "x", Type: Boolean, Required: true},
		"a count of objects": {
			Name:   "x",
			Type:   List,
			Of:     Object,
			Fields: []Field{{Name: "y", Type: String}},
			Max:    n(3),
		},
	}
	for name, f := range good {
		if err := (Schema{Collections: post(f)}).Validate(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestParseRejectsARuleThatIsNotANumber(t *testing.T) {
	for _, y := range []string{
		"collections:\n  - name: a\n    path: a\n    fields: [{name: t, type: string, min: lots}]\n",
		"collections:\n  - name: a\n    path: a\n    fields: [{name: t, type: string, unique: maybe}]\n",
	} {
		if _, err := ParsePressroom([]byte(y)); err == nil {
			t.Errorf("accepted:\n%s", y)
		}
	}
}
