package schema

import (
	"errors"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

type fakeAdapter struct {
	name     string
	detect   bool
	cols     []Collection
	warnings []string
	err      error
	called   *bool
}

func (a fakeAdapter) Name() string      { return a.name }
func (a fakeAdapter) Detect(fs.FS) bool { return a.detect }
func (a fakeAdapter) Collections(fs.FS) ([]Collection, []string, error) {
	if a.called != nil {
		*a.called = true
	}
	return a.cols, a.warnings, a.err
}

func TestInferWith(t *testing.T) {
	site := fstest.MapFS{"content/notes/a.md": yamlFile("title: A")}
	cCalled := false
	a := fakeAdapter{name: "a", cols: []Collection{{Name: "a", Path: "a"}}}
	b := fakeAdapter{
		name:   "b",
		detect: true,
		cols: []Collection{
			{Name: "b", Path: "stuff/", Fields: []Field{{Name: "tags", Type: List}}},
		},
		warnings: []string{"careful"},
	}
	c := fakeAdapter{
		name:   "c",
		detect: true,
		cols:   []Collection{{Name: "c", Path: "c"}},
		called: &cCalled,
	}

	s, err := InferWith(site, []Adapter{a, b, c})
	if err != nil {
		t.Fatal(err)
	}
	if s.Source != SourceInferred || s.Generator != "b" || len(s.Collections) != 1 ||
		!reflect.DeepEqual(s.Warnings, []string{"careful"}) ||
		cCalled {
		t.Fatalf("schema = %+v, c called: %v", s, cCalled)
	}
	// Collections are finished like a parsed config's.
	if got := s.Collections[0]; got.Path != "stuff" || got.Label != "B" ||
		got.Filename != "{slug}.md" ||
		got.Fields[0].Of != String {
		t.Errorf("collection = %+v", got)
	}
	if err := s.Validate(); err != nil {
		t.Error(err)
	}

	// The detected adapter finds nothing: the generic one answers.
	b.cols = nil
	s, err = InferWith(site, []Adapter{a, b, c})
	if err != nil || s.Generator != "generic" || len(s.Collections) != 1 ||
		s.Collections[0].Path != "content/notes" ||
		!reflect.DeepEqual(s.Warnings, []string{"careful"}) {
		t.Errorf("fallback: %+v, %v", s, err)
	}

	boom := errors.New("boom")
	b.err = boom
	if _, err = InferWith(site, []Adapter{a, b, c}); !errors.Is(err, boom) ||
		!strings.Contains(err.Error(), "b") {
		t.Errorf("adapter error: %v", err)
	}

	// An adapter that proposes something unusable is an error, not a broken schema.
	bad := fakeAdapter{name: "bad", detect: true, cols: []Collection{{Name: "x", Path: "../x"}}}
	if _, err = InferWith(site, []Adapter{bad}); !errors.Is(err, ErrInfer) {
		t.Errorf("invalid proposal: %v", err)
	}

	s, err = InferWith(fstest.MapFS{}, []Adapter{a})
	if err != nil || s.Source != SourceInferred || s.Generator != "generic" ||
		s.Collections == nil ||
		len(s.Collections) != 0 {
		t.Errorf("empty site: %+v, %v", s, err)
	}
	if err := s.Validate(); err != nil {
		t.Error(err)
	}
}

func TestGenericAdapter(t *testing.T) {
	post := yamlFile("title: T")
	site := fstest.MapFS{
		"content/posts/a.md": post, "_posts/2026-01-01-a.md": post, "src/content/blog/a.md": post,
		"posts/a.md": post, "blog/a.md": post, "docs/a.md": post, "other/a.md": post, "README.md": post,
	}
	s, err := Infer(site)
	if err != nil || s.Generator != "generic" {
		t.Fatalf("%+v, %v", s, err)
	}
	want := []string{
		"_posts posts {slug}.md", "blog blog {slug}.md", "content/posts content-posts {slug}.md",
		"docs docs {slug}.md", "posts posts-2 {slug}.md", "src/content/blog src-content-blog {slug}.md",
	}
	if got := describe(s.Collections); !reflect.DeepEqual(got, want) {
		t.Errorf("collections:\ngot  %q\nwant %q", got, want)
	}
	if err := s.Validate(); err != nil {
		t.Error(err)
	}
	if as := Adapters(); len(as) == 0 || as[len(as)-1].Name() != "generic" ||
		!Generic().Detect(fstest.MapFS{}) {
		t.Errorf("Adapters() must end with the generic adapter")
	}
}
