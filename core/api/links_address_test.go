package api

import (
	"reflect"
	"testing"

	"github.com/webxsid/pressroom/core/schema"
)

func TestNormalizeAddress(t *testing.T) {
	for _, c := range []struct{ in, addr, frag string }{
		{"/posts/hello", "/posts/hello/", ""},
		{"/posts/hello/", "/posts/hello/", ""},
		{"/posts/hello/index.html", "/posts/hello/", ""},
		{"/posts/hello.html", "/posts/hello/", ""},
		{"/posts/hello/?utm=1#top", "/posts/hello/", "top"},
		{"/posts/hello%20x/", "/posts/hello x/", ""},
		{"/", "/", ""},
		{"", "/", ""},
		{"#top", "/", "top"},
	} {
		addr, frag := normalizeAddress(c.in)
		if addr != c.addr || frag != c.frag {
			t.Errorf("normalizeAddress(%q) = %q, %q; want %q, %q", c.in, addr, frag, c.addr, c.frag)
		}
	}
}

func TestEntryAddresses(t *testing.T) {
	posts := schema.Collection{Name: "posts", Path: "content/posts", URL: "/posts/{slug}/"}
	dated := schema.Collection{Name: "blog", Path: "content/blog", URL: "/{year}/{month}/{slug}/"}
	bare := schema.Collection{Name: "pages", Path: "content/pages"}
	for name, c := range map[string]struct {
		col    schema.Collection
		path   string
		fields map[string]any
		want   []string
	}{
		"file":       {posts, "content/posts/hello.md", nil, []string{"/posts/hello/"}},
		"bundle":     {posts, "content/posts/hello/index.md", nil, []string{"/posts/hello/"}},
		"slug":       {posts, "content/posts/hello.md", map[string]any{"slug": "renamed"}, []string{"/posts/renamed/"}},
		"url":        {posts, "content/posts/hello.md", map[string]any{"url": "/custom/"}, []string{"/custom/"}},
		"aliases":    {posts, "content/posts/hello.md", map[string]any{"aliases": []any{"/old/", "/older"}}, []string{"/posts/hello/", "/old/", "/older/"}},
		"dates":      {dated, "content/blog/hello.md", map[string]any{"date": "2024-03-09"}, []string{"/2024/03/hello/"}},
		"no date":    {dated, "content/blog/hello.md", nil, nil},
		"no rule":    {bare, "content/pages/about.md", nil, nil},
		"alias only": {bare, "content/pages/about.md", map[string]any{"aliases": []any{"/about-us"}}, []string{"/about-us/"}},
	} {
		if got := entryAddresses(c.col, c.path, c.fields); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", name, got, c.want)
		}
	}
}

func TestSectionAddress(t *testing.T) {
	for rule, want := range map[string]string{
		"/posts/{slug}/":     "/posts/",
		"/{year}/{slug}/":    "",
		"/blog/2024/{slug}/": "/blog/2024/",
		"/{slug}/":           "",
		"":                   "",
	} {
		if got := sectionAddress(schema.Collection{URL: rule}); got != want {
			t.Errorf("sectionAddress(%q) = %q, want %q", rule, got, want)
		}
	}
}

// Astro names an entry by its whole file name, a leading date included: a link written that way
// reaches it, as does the undated slug.
func TestEntryAddressesAcceptTheDatedFileName(t *testing.T) {
	c := schema.Collection{Name: "notes", Path: "src/content/notes", URLGuess: "/notes/{slug}/"}
	got := entryAddresses(c, "src/content/notes/2026-10-18-221554.md", map[string]any{})
	want := []string{"/notes/221554/", "/notes/2026-10-18-221554/"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
