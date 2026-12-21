package content

import (
	"errors"
	"testing"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

func TestSlug(t *testing.T) {
	for in, want := range map[string]string{
		"content/posts/2026-01-05-hello.md": "hello",
		"content/posts/trip/index.md":       "trip",
		"content/posts/trip/_index.md":      "trip",
		"content/posts/Hello World.md":      "hello-world",
		"content/posts/.md":                 "entry",
		"content/posts/a..b.markdown":       "a-b",
		"content/posts/Ünïcode Title!.mdx":  "n-code-title",
		"content/posts/--x--.md":            "x",
		"content/posts/2026-01-05.md":       "2026-01-05",
	} {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCheckPath(t *testing.T) { // Review Focus 2
	posts := schema.Collection{Name: "posts", Path: "content/posts"}
	root := schema.Collection{Name: "root", Path: "."}
	for _, bad := range []string{
		"content/posts/../../.git/config", "/etc/passwd", `content\posts\x.md`, "content/pages/x.md",
		"content/posts", "content/posts/", "content/posts/x.txt", "content/posts/.hidden.md", "content/posts/_draft.md",
		"content/posts/a/b/c.md", "content/posts/dir/other.md", "content/posts/.dir/index.md", "content/posts//x.md",
		"content/posts/./x.md", "", "..", "content/postsx/a.md", "content/posts/x.md\x00",
	} {
		if _, err := CheckPath(posts, bad); !errors.Is(err, repo.ErrNotFound) {
			t.Errorf("CheckPath(%q) = %v, want notFound", bad, err)
		}
	}
	for _, good := range []string{"content/posts/x.md", "content/posts/2026-01-05-x.markdown", "content/posts/trip/index.md", "content/posts/trip/_index.md", "content/posts/y.mdx", "content/posts/_index.md"} {
		if got, err := CheckPath(posts, good); err != nil || got != good {
			t.Errorf("CheckPath(%q) = %q, %v", good, got, err)
		}
	}
	if got, err := CheckPath(root, "about.md"); err != nil || got != "about.md" {
		t.Errorf("root collection: %q, %v", got, err)
	}
	if _, err := CheckPath(root, "../about.md"); !errors.Is(err, repo.ErrNotFound) {
		t.Errorf("root collection accepted ../about.md")
	}
}

func TestCollectionOfFindsTheFolderThatHoldsAPath(t *testing.T) {
	cs := []schema.Collection{{Name: "posts", Path: "content/posts"}, {Name: "notes", Path: "content/posts/notes"}, {Name: "pages", Path: "content"}}
	for p, want := range map[string]string{
		"content/posts/a.md":       "posts",
		"content/posts/notes/b.md": "notes",
		"content/about.md":         "pages",
		"content/postsx/c.md":      "pages",
	} {
		c, err := CollectionOf(cs, p)
		if err != nil || c.Name != want {
			t.Errorf("%s: got %q (%v), want %q", p, c.Name, err, want)
		}
	}
	if _, err := CollectionOf(cs, "other/d.md"); !errors.Is(err, repo.ErrNotFound) {
		t.Errorf("a path in no collection: %v", err)
	}
}
