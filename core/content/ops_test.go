package content

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

var nowT = time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)

// seedCommits makes a site whose publish branch takes each file set in turn, one commit per set: a set replaces the
// whole tree. It returns the address and each commit's revision.
func seedCommits(t *testing.T, srv *testgit.Server, steps ...fstest.MapFS) (string, []string) {
	t.Helper()
	url := srv.InitBare("ops")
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
	git("init", "-q", "-b", "main")
	var revs []string
	for i, files := range steps {
		entries, err := os.ReadDir(src)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.Name() != ".git" {
				if err := os.RemoveAll(filepath.Join(src, e.Name())); err != nil {
					t.Fatal(err)
				}
			}
		}
		for p, f := range files {
			full := filepath.Join(src, filepath.FromSlash(p))
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, f.Data, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		git("add", "-A")
		git("commit", "-q", "--allow-empty", "-m", "step "+string(rune('a'+i)))
		revs = append(revs, git("rev-parse", "HEAD"))
	}
	git("push", "-q", url, "main")
	return url, revs
}

// withFiles is the blog's files plus extra.
func withFiles(extra fstest.MapFS) fstest.MapFS {
	out := blog()
	for k, v := range extra {
		out[k] = v
	}
	return out
}

func bundleSet(index, photo string) fstest.MapFS {
	return fstest.MapFS{
		"content/posts/trip/index.md":  {Data: []byte("---\ntitle: Trip\n---\n" + index + "\n")},
		"content/posts/trip/photo.png": {Data: []byte(photo)},
	}
}

func TestDuplicateDropsTheLinksAndStartsADraft(t *testing.T) {
	srv := testgit.New(t)
	micro, err := schema.MarshalMicropub(schema.Micropub{
		Endpoint: "https://blog.example.net/micropub", URL: "https://example.com", Key: schema.DefaultMicropubKey,
		Collections: map[string]schema.MicropubCollection{"posts": {Post: schema.MicropubPostExplicit, URL: "/blog/{slug}/", Template: "{title} {url}"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	linked := "---\ntitle: Hello\nmicropub:\n  url: https://micro.example.net/p/1\n---\nHello body\n"
	url, _ := seedCommits(t, srv, withFiles(fstest.MapFS{
		schema.MicropubFile:      {Data: micro},
		"content/posts/hello.md": {Data: []byte(linked)},
	}))
	s := openSite(t, url)
	c := mustCollection(t, blog())
	snap := snapFor(t, s)
	if _, err := Duplicate(s, snap, c, "content/posts/hello.md", "hello-copy", nowT, author); err != nil {
		t.Fatalf("Duplicate: %v", err)
	}
	cp, err := Open(snapFor(t, s), c, "content/posts/hello-copy.md")
	if err != nil {
		t.Fatal(err)
	}
	if cp.Source != "draft" || cp.Fields["micropub"] != nil || !strings.Contains(cp.Body, "Hello body") {
		t.Fatalf("copy = %+v", cp.Fields)
	}
	orig, err := Open(snapFor(t, s), c, "content/posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	if orig.Fields["micropub"] == nil {
		t.Fatal("the original lost its link")
	}
	var ce *ConflictError
	if _, err := Duplicate(s, snapFor(t, s), c, "content/posts/hello.md", "gone", nowT, author); !errors.As(err, &ce) || ce.Kind != ConflictPath {
		t.Fatalf("a taken slug = %v", err)
	}
}

func TestDuplicateCopiesABundleAsAFolder(t *testing.T) {
	srv := testgit.New(t)
	url, _ := seedCommits(t, srv, withFiles(bundleSet("Pictures from the trip.", "PNG")))
	s := openSite(t, url)
	c := mustCollection(t, blog())
	if _, err := Duplicate(s, snapFor(t, s), c, "content/posts/trip/index.md", "trip-2", nowT, author); err != nil {
		t.Fatalf("Duplicate: %v", err)
	}
	after := snapFor(t, s)
	if len(after.Drafts) != 1 {
		t.Fatalf("drafts = %d", len(after.Drafts))
	}
	if _, err := fs.Stat(after.Drafts[0].FS, "content/posts/trip-2/photo.png"); err != nil {
		t.Fatalf("the photo was not copied: %v", err)
	}
	cp, err := Open(after, c, "content/posts/trip-2/index.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cp.Body, "Pictures from the trip.") {
		t.Fatalf("copy body = %q", cp.Body)
	}
}

func TestMoveMovesABundleAsAFolder(t *testing.T) {
	srv := testgit.New(t)
	url, revs := seedCommits(t, srv, withFiles(bundleSet("Pictures.", "PNG")))
	s := openSite(t, url)
	c := mustCollection(t, blog())
	snap := snapFor(t, s)
	if _, err := Move(s, snap, c, "content/posts/trip/index.md", "content/posts/journey/index.md", revs[0], author); err != nil {
		t.Fatalf("Move: %v", err)
	}
	after := snapFor(t, s)
	if _, err := fs.Stat(after.Drafts[0].FS, "content/posts/journey/photo.png"); err != nil {
		t.Fatalf("the photo did not move: %v", err)
	}
	moved, err := Open(after, c, "content/posts/journey/index.md")
	if err != nil {
		t.Fatal(err)
	}
	if moved.Source != "draft" || !strings.Contains(moved.Body, "Pictures.") {
		t.Fatalf("moved = %+v", moved)
	}
	old, err := Open(after, c, "content/posts/trip/index.md")
	if err != nil {
		t.Fatal(err)
	}
	if old.Pending != "delete" {
		t.Fatalf("the old folder should show as deleted, pending %q", old.Pending)
	}

	fresh := openSite(t, url)
	if _, err := Move(fresh, snapFor(t, fresh), c, "content/posts/trip/index.md", "content/posts/other.md", revs[0], author); !errors.Is(err, repo.ErrInvalid) {
		t.Fatalf("a bundle moved to a page = %v", err)
	}
}

func TestRestoreBringsBackABundlesFolder(t *testing.T) {
	srv := testgit.New(t)
	url, revs := seedCommits(t, srv,
		withFiles(bundleSet("Original pictures.", "PNG-1")),
		withFiles(fstest.MapFS{"content/posts/trip/index.md": {Data: []byte("---\ntitle: Trip\n---\nChanged.\n")}}),
	)
	s := openSite(t, url)
	c := mustCollection(t, blog())
	snap := snapFor(t, s)
	if _, err := Restore(context.Background(), s, snap, c, "content/posts/trip/index.md", revs[0], snap.Rev, author); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	after := snapFor(t, s)
	if len(after.Drafts) != 1 {
		t.Fatalf("drafts = %d", len(after.Drafts))
	}
	back, err := fs.ReadFile(after.Drafts[0].FS, "content/posts/trip/photo.png")
	if err != nil || string(back) != "PNG-1" {
		t.Fatalf("the photo was not restored: %q, %v", back, err)
	}
	e, err := Open(after, c, "content/posts/trip/index.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(e.Body, "Original pictures.") {
		t.Fatalf("restored body = %q", e.Body)
	}
}

// A restore keeps the entry's links to its posts as they are now, so publishing it does not post it again (ADR 0222).
func TestRestoreKeepsTheLinks(t *testing.T) {
	const (
		plain  = "---\ntitle: First\n---\nOne\n"
		linked = "---\ntitle: Second\nmicropub:\n  url: https://micro.example.net/p/1\n---\nTwo\n"
	)
	micro, err := schema.MarshalMicropub(schema.Micropub{
		Endpoint: "https://blog.example.net/micropub", URL: "https://example.com", Key: schema.DefaultMicropubKey,
		Collections: map[string]schema.MicropubCollection{"posts": {Post: schema.MicropubPostExplicit, URL: "/blog/{slug}/", Template: "{title} {url}"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		old, now string
		linked   bool
	}{
		"posted since":   {plain, linked, true},
		"unlinked since": {linked, plain, false},
	} {
		t.Run(name, func(t *testing.T) {
			version := func(text string) fstest.MapFS {
				return withFiles(fstest.MapFS{schema.MicropubFile: {Data: micro}, "content/posts/hello.md": {Data: []byte(text)}})
			}
			url, revs := seedCommits(t, testgit.New(t), version(tc.old), version(tc.now))
			s := openSite(t, url)
			c := mustCollection(t, blog())
			snap := snapFor(t, s)
			if _, err := Restore(context.Background(), s, snap, c, "content/posts/hello.md", revs[0], snap.Rev, author); err != nil {
				t.Fatal(err)
			}
			was, err := OpenAt(context.Background(), s, c, "content/posts/hello.md", revs[0])
			if err != nil {
				t.Fatal(err)
			}
			e, err := Open(snapFor(t, s), c, "content/posts/hello.md")
			if err != nil {
				t.Fatal(err)
			}
			if e.Body != was.Body || e.Fields["title"] != was.Fields["title"] || (e.Fields["micropub"] != nil) != tc.linked {
				t.Fatalf("restored = %+v %q", e.Fields, e.Body)
			}
		})
	}
}
