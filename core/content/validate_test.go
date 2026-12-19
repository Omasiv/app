package content

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/site"
)

const validateConfig = `version: 1
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    fields:
      - {name: title, type: string, required: true}
      - {name: slug, type: string, pattern: "^[a-z0-9-]+$", unique: true}
`

var validateAuthor = repo.Signature{Name: "Test", Email: "t@example.com", When: time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)}

// validateSite pushes a site with the given files to a new origin, and opens it.
func validateSite(t *testing.T, files map[string]string) *site.Site {
	t.Helper()
	url := testgit.New(t).InitBare("validate")
	src := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", src, "-c", "user.name=Test", "-c", "user.email=t@example.invalid"}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q", "-b", "main")
	for p, body := range files {
		full := filepath.Join(src, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("add", "-A")
	git("commit", "-q", "-m", "seed")
	git("push", "-q", url, "main")

	r, err := repo.Clone(context.Background(), url, filepath.Join(t.TempDir(), "clone.git"), repo.Options{})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}
	s, err := site.New(r, site.Config{Branch: "main", Prefix: "omasiv"})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestValidateEntryChecksUniqueAgainstPublishedAndDrafts(t *testing.T) {
	s := validateSite(t, map[string]string{
		"omasiv.yml":             validateConfig,
		"content/posts/hello.md": "---\ntitle: Hello\nslug: hello\n---\nText.\n",
		"content/posts/other.md": "---\ntitle: Other\nslug: other\n---\nText.\n",
	})
	// A draft gives other.md a new slug; the form must see it as taken, as the list does.
	if _, err := s.Save("posts/other", []repo.Change{{Path: "content/posts/other.md", Content: []byte("---\ntitle: Other\nslug: draft-slug\n---\nText.\n")}}, validateAuthor); err != nil {
		t.Fatal(err)
	}
	snap, err := Current(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	c, err := FindCollection(snap.Main, "posts")
	if err != nil {
		t.Fatal(err)
	}

	fields := func(title, slug string) map[string]any {
		return map[string]any{"title": title, "slug": slug}
	}
	issues, err := ValidateEntry(snap, c, "content/posts/new.md", fields("New", "hello"))
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || issues[0].Rule != "unique" || issues[0].Message != "Slug is already used by content/posts/hello.md" {
		t.Fatalf("published duplicate: issues = %+v", issues)
	}
	issues, err = ValidateEntry(snap, c, "content/posts/new.md", fields("New", "draft-slug"))
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || issues[0].Message != "Slug is already used by content/posts/other.md" {
		t.Fatalf("draft duplicate: issues = %+v", issues)
	}
	// An entry is never a duplicate of itself, and a clean entry has no issues.
	if issues, _ := ValidateEntry(snap, c, "content/posts/hello.md", fields("Hello", "hello")); len(issues) != 0 {
		t.Fatalf("hello against itself: %+v", issues)
	}
	issues, err = ValidateEntry(snap, c, "content/posts/new.md", fields("", "Bad Slug"))
	if err != nil {
		t.Fatal(err)
	}
	var rules []string
	for _, is := range issues {
		rules = append(rules, is.Rule)
	}
	if !reflect.DeepEqual(rules, []string{"required", "pattern"}) {
		t.Fatalf("rules = %v, want [required pattern]", rules)
	}
}
