package schema

import (
	"strings"
	"testing"
)

func TestGuessURL(t *testing.T) {
	for path, want := range map[string]string{
		"content/posts":     "/posts/{slug}/",
		"content/blog/2024": "/blog/2024/{slug}/",
		"content":           "/{slug}/",
		"src/content/blog":  "/blog/{slug}/",
		"_posts":            "/{year}/{month}/{day}/{slug}/",
	} {
		if got := guessURL(Collection{Path: path}); got != want {
			t.Errorf("guessURL(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestPressroomURLRoundTrip(t *testing.T) {
	s, err := ParsePressroom([]byte(`version: 1
collections:
  - name: notes
    path: content/notes
    url: /notes/{slug}/
    fields: [{name: title, type: string}]
  - name: posts
    path: content/posts
    fields: [{name: title, type: string}]
`))
	if err != nil {
		t.Fatal(err)
	}
	n := s.Collections[0]
	if n.URL != "/notes/{slug}/" || n.URLGuess != "" || n.PageURL() != "/notes/{slug}/" {
		t.Errorf("notes: %+v", n)
	}
	// Parsing alone does not guess; Load does.
	p := s.Collections[1]
	if p.URL != "" || p.PageURL() != "" {
		t.Errorf("posts parsed: %+v", p)
	}
	s.finishURLs()
	p = s.Collections[1]
	if p.URL != "" || p.URLGuess != "/posts/{slug}/" || p.PageURL() != "/posts/{slug}/" {
		t.Errorf("posts guessed: %+v", p)
	}
	if s.Collections[0].URLGuess != "" {
		t.Errorf("a set rule is not guessed over: %+v", s.Collections[0])
	}
}

func TestWritePressroomURL(t *testing.T) {
	s, err := ParsePressroom([]byte(writeBase))
	if err != nil {
		t.Fatal(err)
	}
	// A guess is never written, and leaves the file byte-identical.
	cs := s.Collections
	cs[0].URLGuess = "/posts/{slug}/"
	out, err := WritePressroom([]byte(writeBase), cs, s.Media)
	if err != nil || string(out) != writeBase {
		t.Fatalf("guess written:\n%s\n%v", out, err)
	}
	cs[0].URL = "/blog/{slug}/"
	out, err = WritePressroom([]byte(writeBase), cs, s.Media)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(
		writeBase,
		"    path: content/posts\n",
		"    path: content/posts\n    url: /blog/{slug}/\n",
		1,
	)
	if !strings.Contains(string(out), "    path: content/posts\n    url: /blog/{slug}/\n") {
		t.Fatalf("url not after path:\n%s", out)
	}
	_ = want
	back, err := ParsePressroom(out)
	if err != nil || back.Collections[0].URL != "/blog/{slug}/" {
		t.Fatalf("read back: %+v %v", back.Collections, err)
	}
	if strings.Contains(string(out), "urlGuess") {
		t.Fatalf("guess leaked:\n%s", out)
	}
}
