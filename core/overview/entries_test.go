package overview

import (
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/schema"
)

const rulesSiteConfig = `version: 1
media:
  - name: default
    input: static/images
    output: /images
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    fields:
      - {name: title, type: string, required: true}
      - {name: slug, type: string, pattern: "^[a-z0-9-]+$", unique: true}
      - {name: cover, type: image}
`

func rulesSite(t *testing.T) []Issue {
	t.Helper()
	s := open(t, seed(t, map[string][]byte{
		"omasiv.yml":               []byte(rulesSiteConfig),
		"static/images/hero.png":   []byte("png"),
		"content/posts/inline.png": []byte("png"),
		"content/posts/hello.md":   []byte("---\ntitle: Hello\nslug: hello\ncover: /images/hero.png\n---\n![a](/images/hero.png?v=2) ![b](inline.png) ![c](/images/gone.png)\n<img alt=\"d\" src=\"https://cdn.example/x.png\"> ![e](https://cdn.example/y.png)\n"),
		"content/posts/other.md":   []byte("---\nslug: hello\ncover: /images/missing.png\n---\nText.\n"),
	}))
	o, err := Build(s, snapOf(t, s), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return o.Issues
}

func byCheck(issues []Issue, check string) []Issue {
	var out []Issue
	for _, is := range issues {
		if is.Check == check {
			out = append(out, is)
		}
	}
	return out
}

func TestOverviewReportsRuleIssuesWithTheirField(t *testing.T) {
	v := byCheck(rulesSite(t), CheckValidation)
	type want struct{ path, field, detail string }
	// Both entries that share a slug are reported, each on its own entry.
	expect := []want{
		{"content/posts/hello.md", "slug", "Slug is already used by content/posts/other.md"},
		{"content/posts/other.md", "title", "Title is required"},
		{"content/posts/other.md", "slug", "Slug is already used by content/posts/hello.md"},
	}
	if len(v) != len(expect) {
		t.Fatalf("validation issues = %+v, want %d", v, len(expect))
	}
	for i, w := range expect {
		if v[i].Ref.Path != w.path || v[i].Field != w.field || v[i].Detail != w.detail {
			t.Errorf("validation %d = %+v, want %+v", i, v[i], w)
		}
	}
}

func TestOverviewReportsImagesThatAreNotInTheSite(t *testing.T) {
	m := byCheck(rulesSite(t), CheckMissingImage)
	if len(m) != 2 {
		t.Fatalf("missing images = %+v, want 2: the body's gone.png and other.md's cover", m)
	}
	found := map[string]Issue{}
	for _, is := range m {
		found[is.Ref.Path+"|"+is.File] = is
	}
	body, ok := found["content/posts/hello.md|/images/gone.png"]
	if !ok || body.Field != "" || body.Detail != "/images/gone.png is not in the site" {
		t.Errorf("body image = %+v (found %v)", body, ok)
	}
	cover, ok := found["content/posts/other.md|/images/missing.png"]
	if !ok || cover.Field != "cover" {
		t.Errorf("cover image = %+v (found %v)", cover, ok)
	}
}

func TestResolvesFindsImagesWhereThePageWouldLookForThem(t *testing.T) {
	s := open(t, seed(t, map[string][]byte{
		"omasiv.yml":                    []byte(rulesSiteConfig),
		"static/images/a b.png":         []byte("x"),
		"public/logo.svg":               []byte("x"),
		"content/posts/bundle/index.md": []byte("---\ntitle: B\n---\n"),
		"content/posts/bundle/pic.jpg":  []byte("x"),
	}))
	snap := snapOf(t, s)
	targets := []schema.Media{{Name: "default", Input: "static/images", Output: "/images", Storage: schema.StorageRepo}}
	cases := map[string]bool{
		"/images/a%20b.png":          true,  // the media output path, URL-decoded
		"/logo.svg":                  true,  // public/
		"pic.jpg":                    true,  // relative to the bundle's folder
		"../posts/pic.jpg":           false, // climbs out of the bundle and finds nothing
		"/images/none.png":           false,
		"https://cdn.example/a.png":  true, // external: not checked
		"data:image/png;base64,AAAA": true,
		"{{ .Site.Logo }}":           true,  // templated: not checked
		"/images/%zz.png":            false, // not a valid escape
	}
	for src, want := range cases {
		got, err := resolves(snap.Main, targets, "public", "content/posts/bundle/index.md", src)
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		if got != want {
			t.Errorf("%q resolves = %v, want %v", src, got, want)
		}
	}
}

func TestOverviewChecksTheBodyOfAMarkdownBodyField(t *testing.T) {
	const cfg = `version: 1
media:
  - name: default
    input: static/images
    output: /images
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    fields:
      - {name: title, type: string}
      - {name: body, type: markdown, required: true}
`
	s := open(t, seed(t, map[string][]byte{
		"omasiv.yml":             []byte(cfg),
		"content/posts/full.md":  []byte("---\ntitle: Full\n---\nSome body text.\n"),
		"content/posts/empty.md": []byte("---\ntitle: Empty\n---\n\n"),
	}))
	o, err := Build(s, snapOf(t, s), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	v := byCheck(o.Issues, CheckValidation)
	if len(v) != 1 || v[0].Ref.Path != "content/posts/empty.md" || v[0].Field != "body" || v[0].Detail != "Body is required" {
		t.Fatalf("validation issues = %+v, want one Body is required on empty.md only", v)
	}
}

func TestAnImagePathInAngleBracketsKeepsItsSpaces(t *testing.T) {
	s := open(t, seed(t, map[string][]byte{
		"omasiv.yml":                    []byte(rulesSiteConfig),
		"static/images/Two Words/a.png": []byte("x"),
		"content/posts/a.md": []byte("---\ntitle: A\n---\n" +
			"![](</images/Two Words/a.png>)\n![](</images/Two Words/gone.png>)\n" +
			"![alt](/images/titled.png \"A title\")\n![](</images/plain.png>)\n![](/images/a<b.png)\n"),
	}))
	o, err := Build(s, snapOf(t, s), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, is := range byCheck(o.Issues, CheckMissingImage) {
		got = append(got, is.File)
	}
	want := []string{"/images/Two Words/gone.png", "/images/titled.png", "/images/plain.png", "/images/a<b.png"}
	if !slices.Equal(got, want) {
		t.Fatalf("missing images = %q, want %q", got, want)
	}
}

func TestOverviewReportsRelationsToEntriesThatAreGone(t *testing.T) {
	s := open(t, seed(t, map[string][]byte{
		"omasiv.yml": []byte(`version: 1
collections:
  - name: posts
    path: content/posts
    fields:
      - {name: title, type: string}
      - {name: series, type: relation, to: series}
      - {name: related, type: list, of: relation, to: posts}
      - name: extra
        type: object
        fields:
          - {name: part, type: relation, to: series}
  - name: series
    path: content/series
    fields:
      - {name: title, type: string}
`),
		"content/series/go.md": []byte("---\ntitle: Go\n---\n"),
		"content/posts/a.md":   []byte("---\ntitle: A\nseries: content/series/go.md\nrelated:\n  - content/posts/b.md\n  - content/posts/gone.md\nextra:\n  part: content/series/old.md\n---\n"),
		"content/posts/b.md":   []byte("---\ntitle: B\nseries: content/posts/a.md\n---\n"),
		"content/posts/c.md":   []byte("---\ntitle: C\nseries: \"\"\n---\n"),
	}))
	o, err := Build(s, snapOf(t, s), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, is := range byCheck(o.Issues, CheckRelation) {
		got[is.Title+" "+is.Field] = is.Detail
	}
	want := map[string]string{
		"A related":    "content/posts/gone.md is not in posts",
		"A extra.part": "content/series/old.md is not in series",
		// An entry of another collection is not what the field asks for.
		"B series": "content/posts/a.md is not in series",
	}
	if !maps.Equal(got, want) {
		t.Errorf("relations = %v, want %v", got, want)
	}
}

func TestARelationToAListThatWasCutShortIsNotReported(t *testing.T) {
	c := schema.Collection{Fields: []schema.Field{{Name: "series", Type: schema.Relation, To: "series"}}}
	e := content.Entry{Fields: map[string]any{"series": "content/series/x.md"}}
	if got := brokenRelations(map[string]map[string]bool{}, c, e); len(got) != 0 {
		t.Errorf("reported %+v with no full list of the collection", got)
	}
}
