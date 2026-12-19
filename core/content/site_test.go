package content

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/site"
)

// seedBlog creates origin with a publish branch holding the blog.
func seedBlog(t *testing.T, srv *testgit.Server) string {
	t.Helper()
	url := srv.InitBare("blog")
	src := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", src, "-c", "user.name=Test", "-c", "user.email=test@example.invalid"}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q", "-b", "main")
	for p, c := range blog() {
		full := filepath.Join(src, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, c.Data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("add", "-A")
	run("commit", "-q", "-m", "seed")
	run("push", "-q", url, "main")
	return url
}

func TestEditingRoundTripsThroughARealSite(t *testing.T) {
	srv := testgit.New(t)
	url := seedBlog(t, srv)
	r, err := repo.Clone(context.Background(), url, filepath.Join(t.TempDir(), "clone.git"), repo.Options{})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}
	s, err := site.New(r, site.Config{Branch: "main", Prefix: "omasiv"})
	if err != nil {
		t.Fatal(err)
	}
	// The clone is blob-free: fetch the files the editor reads first.
	for _, p := range []string{"omasiv.yml", "content/posts/hello.md", "content/posts/gone.md"} {
		rev, _, err := s.Published()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r.FetchFile(context.Background(), rev.String(), p); err != nil {
			t.Fatalf("FetchFile %s: %v", p, err)
		}
	}

	snap, err := Current(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	c, err := FindCollection(snap.Main, "posts")
	if err != nil {
		t.Fatal(err)
	}
	e, err := Open(snap, c, "content/posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	if e.Source != "main" || e.Base != snap.Rev {
		t.Fatalf("opened = %+v", e)
	}

	// Edit the title. The save records a draft: a local commit on top of the publish revision.
	title := "Hello, from the editor"
	saved, err := Save(s, snap, c, Edit{
		Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": title},
	}, repo.Signature{Name: "Test", Email: "test@example.invalid", When: time.Unix(1700000000, 0)})
	if err != nil || !saved.Changed || saved.Draft != "posts/hello" {
		t.Fatalf("Save = %+v, %v", saved, err)
	}

	// Read it back: a new snapshot shows the draft's version, and the publish branch is untouched.
	snap, err = Current(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	e2, err := Open(snap, c, "content/posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	if e2.Source != "draft" || e2.Fields["title"] != title || e2.Base != saved.Rev {
		t.Fatalf("after save = %+v", e2)
	}
	list, err := Entries(snap, c, 0)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range list.Entries {
		if row.Ref.Path == "content/posts/hello.md" {
			found = true
			if !row.HasDraft || row.Title != title {
				t.Fatalf("row = %+v", row)
			}
		}
	}
	if !found {
		t.Fatal("the edited entry is missing from the list")
	}

	// A second edit with the old base is a stale conflict: the draft has moved on.
	_, err = Save(s, snap, c, Edit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "late"}},
		repo.Signature{Name: "Test", Email: "test@example.invalid"})
	if err == nil || !strings.Contains(err.Error(), "changed since it was opened") {
		t.Fatalf("stale save = %v", err)
	}

	// Deleting an entry that has a draft is refused, and the other entry can be deleted.
	if _, err := Delete(s, snap, c, e.Ref, e.Base, repo.Signature{Name: "Test"}); err == nil {
		t.Fatal("an entry with a draft was deleted")
	}
	gone := Ref{Collection: "posts", Path: "content/posts/gone.md"}
	goneBase := snap.Rev
	if _, err := Delete(s, snap, c, gone, goneBase, repo.Signature{Name: "Test", Email: "test@example.invalid"}); err != nil {
		t.Fatalf("Delete gone = %v", err)
	}
	snap, err = Current(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	gone2, err := Open(snap, c, gone.Path)
	if err != nil || gone2.Pending != "delete" || !gone2.ReadOnly {
		t.Fatalf("deleted entry = %+v, %v", gone2, err)
	}
}
