package content

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
)

// Old versions are read with the schema as it is now (no schema over git revisions, pressroom ADR 0008). These tests
// check that is safe for the two places the schema shapes an old version: the fields it shows, and which files a page
// bundle holds on restore.

const revisionConfig = `version: 1
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    fields:
      - {name: title, type: string, required: true}
      - {name: slug, type: string}
`

// seedRevisions makes a publish branch with two commits: first holds the files of first, then second replaces them. It
// returns the site and the first commit's revision.
func seedRevisions(t *testing.T, first, second map[string]string) (*site.Site, string) {
	t.Helper()
	srv := testgit.New(t)
	url := srv.InitBare("revisions")
	src := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", src, "-c", "user.name=Test", "-c", "user.email=test@example.invalid"}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	apply := func(files map[string]string) {
		t.Helper()
		// Remove everything tracked, then write the files of this commit.
		git("rm", "-rq", "--ignore-unmatch", ".")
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
	}
	git("init", "-q", "-b", "main")
	apply(first)
	git("commit", "-q", "-m", "first")
	rev1 := git("rev-parse", "HEAD")
	apply(second)
	git("commit", "-q", "-m", "second")
	git("push", "-q", url, "main")

	r, err := repo.Clone(context.Background(), url, filepath.Join(t.TempDir(), "clone.git"), repo.Options{})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}
	s, err := site.New(r, site.Config{Branch: "main", Prefix: "omasiv"})
	if err != nil {
		t.Fatal(err)
	}
	return s, rev1
}

// TestOldVersionShowsFieldsTheSchemaNoLongerDeclares: the old version keeps every field it had, so nothing is hidden
// when the schema has since dropped one.
func TestOldVersionShowsFieldsTheSchemaNoLongerDeclares(t *testing.T) {
	oldSchema := revisionConfig
	newSchema := `version: 1
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    fields:
      - {name: title, type: string, required: true}
`
	first := map[string]string{
		"omasiv.yml":             oldSchema,
		"content/posts/hello.md": "---\ntitle: Hello\nslug: hello\nsubtitle: Old subtitle\n---\nText.\n",
	}
	second := map[string]string{
		"omasiv.yml":             newSchema,
		"content/posts/hello.md": "---\ntitle: Hello\n---\nText.\n",
	}
	s, rev1 := seedRevisions(t, first, second)
	_, c := currentPosts(t, s)

	e, err := OpenAt(context.Background(), s, c, "content/posts/hello.md", rev1)
	if err != nil {
		t.Fatal(err)
	}
	if got := e.Fields["subtitle"]; got != "Old subtitle" {
		t.Fatalf("old subtitle = %v; the field the schema dropped is not shown", got)
	}
}

// TestRestoringABundleBringsBackItsOldFiles: a page bundle restored from an older revision gets back the files it had
// then, including one the current tree no longer has.
func TestRestoringABundleBringsBackItsOldFiles(t *testing.T) {
	first := map[string]string{
		"omasiv.yml":                   revisionConfig,
		"content/posts/trip/index.md":  "---\ntitle: Trip\nslug: trip\n---\nOld text.\n",
		"content/posts/trip/photo.jpg": "old-photo",
	}
	second := map[string]string{
		"omasiv.yml":                  revisionConfig,
		"content/posts/trip/index.md": "---\ntitle: Trip\nslug: trip\n---\nNew text.\n",
	}
	s, rev1 := seedRevisions(t, first, second)
	snap, c := currentPosts(t, s)

	open, err := Open(snap, c, "content/posts/trip/index.md")
	if err != nil {
		t.Fatal(err)
	}
	saved, err := Restore(context.Background(), s, snap, c, "content/posts/trip/index.md", rev1, open.Base, repo.Signature{Name: "Test", Email: "test@example.invalid"})
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if !saved.Changed {
		t.Fatal("restore changed nothing")
	}
	draft, ok, err := s.Draft(saved.Draft)
	if err != nil || !ok {
		t.Fatalf("draft %q: ok %v, err %v", saved.Draft, ok, err)
	}
	photo, err := fs.ReadFile(draft.FS, "content/posts/trip/photo.jpg")
	if err != nil || string(photo) != "old-photo" {
		t.Fatalf("photo after restore = %q, %v; want the old photo", photo, err)
	}
}

// currentPosts is the site's current snapshot and its posts collection.
func currentPosts(t *testing.T, s *site.Site) (Snapshot, schema.Collection) {
	t.Helper()
	snap, err := Current(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.Load(snap.Main)
	if err != nil {
		t.Fatal(err)
	}
	c, err := CollectionNamed(sch.Collections, "posts")
	if err != nil {
		t.Fatal(err)
	}
	return snap, c
}
