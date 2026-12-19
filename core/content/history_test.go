package content

import (
	"context"
	"errors"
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

// seedHistory makes a site whose publish branch has four commits: the entry is changed in the first, second and
// fourth; the third changes another file. It returns the site's address and the revisions of the first and second.
func seedHistory(t *testing.T, srv *testgit.Server) (url, rev1, rev2 string) {
	t.Helper()
	url = srv.InitBare("history")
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
	write := func(p, body string) {
		t.Helper()
		full := filepath.Join(src, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q", "-b", "main")
	for p, f := range blog() {
		write(p, string(f.Data))
	}
	git("add", "-A")
	git("commit", "-q", "-m", "seed")
	write("content/posts/hello.md", "---\ntitle: Hello\n---\nFirst edit\n")
	git("commit", "-qam", "Edit hello once")
	rev1 = git("rev-parse", "HEAD")
	write("content/posts/gone.md", "---\ntitle: Gone\n---\nChanged elsewhere\n")
	git("commit", "-qam", "Touch another entry")
	write("content/posts/hello.md", "---\ntitle: Hello\n---\nSecond edit\n")
	git("commit", "-qam", "Edit hello again")
	rev2 = git("rev-parse", "HEAD")
	git("push", "-q", url, "main")
	return url, rev1, rev2
}

// openSite clones the site the way the app does: blob-free, with the config fetched.
func openSite(t *testing.T, url string) *site.Site {
	t.Helper()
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

func TestHistoryListsOnlyTheCommitsThatChangedTheEntry(t *testing.T) {
	srv := testgit.New(t)
	url, _, _ := seedHistory(t, srv)
	s := openSite(t, url)
	c := mustCollection(t, blog())
	h, more, err := History(s, c, "content/posts/hello.md", 0)
	if err != nil {
		t.Fatal(err)
	}
	if more || len(h) != 3 {
		t.Fatalf("history = %d revisions (more %v), want 3", len(h), more)
	}
	if h[0].Message != "Edit hello again" || h[1].Message != "Edit hello once" || h[2].Message != "seed" {
		t.Fatalf("messages = %q, %q, %q", h[0].Message, h[1].Message, h[2].Message)
	}
	if h[0].Author != "Test" || h[0].When.IsZero() {
		t.Fatalf("author %q, when %v", h[0].Author, h[0].When)
	}

	short, more, err := History(s, c, "content/posts/hello.md", 2)
	if err != nil {
		t.Fatal(err)
	}
	if !more || len(short) != 2 {
		t.Fatalf("limited history = %d (more %v)", len(short), more)
	}
}

func TestOpenAtReadsAnEarlierVersionReadOnly(t *testing.T) {
	srv := testgit.New(t)
	url, rev1, _ := seedHistory(t, srv)
	s := openSite(t, url)
	c := mustCollection(t, blog())
	e, err := OpenAt(context.Background(), s, c, "content/posts/hello.md", rev1)
	if err != nil {
		t.Fatalf("OpenAt: %v", err)
	}
	if !e.ReadOnly || !strings.Contains(e.Body, "First edit") {
		t.Fatalf("entry = read-only %v, body %q", e.ReadOnly, e.Body)
	}
	if _, err := OpenAt(context.Background(), s, c, "content/posts/hello.md", "abc"); !errors.Is(err, repo.ErrInvalid) {
		t.Fatalf("a short revision = %v", err)
	}
}

func TestRestoreWritesTheOldVersionToADraft(t *testing.T) {
	srv := testgit.New(t)
	url, rev1, _ := seedHistory(t, srv)
	s := openSite(t, url)
	ctx := context.Background()
	c := mustCollection(t, blog())
	snap := snapFor(t, s)
	saved, err := Restore(ctx, s, snap, c, "content/posts/hello.md", rev1, snap.Rev, author)
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if !saved.Changed || saved.Draft == "" {
		t.Fatalf("saved = %+v", saved)
	}
	after := snapFor(t, s)
	e, err := Open(after, c, "content/posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	if e.Source != "draft" || !strings.Contains(e.Body, "First edit") {
		t.Fatalf("the draft holds %q (source %s)", e.Body, e.Source)
	}
}

func TestNewEntryIsADraftAndRefusesATakenPath(t *testing.T) {
	srv := testgit.New(t)
	url, _, _ := seedHistory(t, srv)
	s := openSite(t, url)
	c := mustCollection(t, blog())
	now := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	snap := snapFor(t, s)
	saved, err := New(s, snap, c, "fresh", map[string]any{"title": "Fresh"}, "New body", now, author)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if !saved.Changed {
		t.Fatalf("saved = %+v", saved)
	}
	e, err := Open(snapFor(t, s), c, "content/posts/fresh.md")
	if err != nil {
		t.Fatal(err)
	}
	if e.Source != "draft" || e.Fields["title"] != "Fresh" || !strings.Contains(e.Body, "New body") {
		t.Fatalf("new entry = %+v", e)
	}

	var ce *ConflictError
	if _, err := New(s, snap, c, "hello", map[string]any{"title": "Again"}, "", now, author); !errors.As(err, &ce) || ce.Kind != ConflictPath {
		t.Fatalf("a taken path = %v", err)
	}
}

func TestMoveMakesADraftThatRenamesTheEntry(t *testing.T) {
	srv := testgit.New(t)
	url, _, _ := seedHistory(t, srv)
	s := openSite(t, url)
	c := mustCollection(t, blog())
	snap := snapFor(t, s)
	cur, err := Open(snap, c, "content/posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Move(s, snap, c, "content/posts/hello.md", "content/posts/moved.md", cur.Base, author); err != nil {
		t.Fatalf("Move: %v", err)
	}
	after := snapFor(t, s)
	moved, err := Open(after, c, "content/posts/moved.md")
	if err != nil {
		t.Fatalf("the moved entry: %v", err)
	}
	if moved.Source != "draft" || !strings.Contains(moved.Body, "Second edit") {
		t.Fatalf("moved = %+v", moved)
	}
	old, err := Open(after, c, "content/posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	if old.Pending != "delete" {
		t.Fatalf("the old path should show as deleted by the draft, got pending %q", old.Pending)
	}
}

func TestMoveRefusesATakenPathAndBundles(t *testing.T) {
	srv := testgit.New(t)
	url, _, _ := seedHistory(t, srv)
	s := openSite(t, url)
	c := mustCollection(t, blog())
	snap := snapFor(t, s)
	cur, err := Open(snap, c, "content/posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	var ce *ConflictError
	if _, err := Move(s, snap, c, "content/posts/hello.md", "content/posts/gone.md", cur.Base, author); !errors.As(err, &ce) || ce.Kind != ConflictPath {
		t.Fatalf("a taken target = %v", err)
	}
	if _, err := Move(s, snap, c, "content/posts/hello.md", "content/posts/hello.md", cur.Base, author); !errors.Is(err, repo.ErrInvalid) {
		t.Fatalf("the same path = %v", err)
	}
}

func snapFor(t *testing.T, s *site.Site) Snapshot {
	t.Helper()
	snap, err := Current(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	return snap
}
