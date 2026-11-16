package api

import (
	"errors"
	"testing"

	"github.com/webxsid/pressroom/core/schema"
)

func TestEntrySlug(t *testing.T) {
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
		if got := entrySlug(in); got != want {
			t.Errorf("entrySlug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDraftNameCollision(t *testing.T) {
	got := draftNames("Blog Posts", []string{
		"content/posts/2026-01-01-hello.md", "content/posts/hello.md", "content/posts/hello/index.md", "content/posts/other.md", "content/posts/hello.md",
	})
	want := map[string]string{
		"content/posts/2026-01-01-hello.md": "blog-posts/hello",
		"content/posts/hello.md":            "blog-posts/hello-2",
		"content/posts/hello/index.md":      "blog-posts/hello-3",
		"content/posts/other.md":            "blog-posts/other",
	}
	for p, w := range want {
		if got[p] != w {
			t.Errorf("draft name for %s = %q, want %q", p, got[p], w)
		}
	}
}

func TestCheckEntryPath(t *testing.T) { // Review Focus 2
	posts := schema.Collection{Name: "posts", Path: "content/posts"}
	root := schema.Collection{Name: "root", Path: "."}
	for _, bad := range []string{
		"content/posts/../../.git/config", "/etc/passwd", `content\posts\x.md`, "content/pages/x.md",
		"content/posts", "content/posts/", "content/posts/x.txt", "content/posts/.hidden.md", "content/posts/_draft.md",
		"content/posts/a/b/c.md", "content/posts/dir/other.md", "content/posts/.dir/index.md", "content/posts//x.md",
		"content/posts/./x.md", "", "..", "content/postsx/a.md", "content/posts/x.md\x00",
	} {
		if _, err := checkEntryPath(posts, bad); !errors.Is(err, ErrNotFound) {
			t.Errorf("checkEntryPath(%q) = %v, want ErrNotFound", bad, err)
		}
	}
	for _, good := range []string{"content/posts/x.md", "content/posts/2026-01-05-x.markdown", "content/posts/trip/index.md", "content/posts/trip/_index.md", "content/posts/y.mdx", "content/posts/_index.md"} {
		if got, err := checkEntryPath(posts, good); err != nil || got != good {
			t.Errorf("checkEntryPath(%q) = %q, %v", good, got, err)
		}
	}
	if got, err := checkEntryPath(root, "about.md"); err != nil || got != "about.md" {
		t.Errorf("root collection: %q, %v", got, err)
	}
	if _, err := checkEntryPath(root, "../about.md"); !errors.Is(err, ErrNotFound) {
		t.Errorf("root collection accepted ../about.md")
	}
}
