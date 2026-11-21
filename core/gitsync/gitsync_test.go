package gitsync_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/internal/testgit"
)

const prefix = "cms"

var bigImage = strings.Repeat("J", 8<<10) // above the 1 KiB blob limit used below

// seed creates a remote with a small site: three posts and one large image.
func seed(t *testing.T) (*testgit.Server, string) {
	t.Helper()
	s := testgit.New(t)
	url := s.InitBare("site")
	w := t.TempDir()
	files := map[string]string{
		"content/posts/post-1.md": "---\ntitle: Post 1\n---\n\nBody 1\n",
		"content/posts/post-2.md": "---\ntitle: Post 2\n---\n\nBody 2\n",
		"content/posts/post-3.md": "---\ntitle: Post 3\n---\n\nBody 3\n",
		"static/images/big.jpg":   bigImage,
	}
	cli(t, w, "clone", url, ".")
	for p, c := range files {
		os.MkdirAll(filepath.Dir(filepath.Join(w, p)), 0o755)
		os.WriteFile(filepath.Join(w, p), []byte(c), 0o644)
	}
	cli(t, w, "add", ".")
	cli(t, w, "commit", "-m", "seed")
	cli(t, w, "push", "origin", "HEAD:main")
	return s, url
}

func cli(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=seed", "GIT_AUTHOR_EMAIL=seed@example.com",
		"GIT_COMMITTER_NAME=seed", "GIT_COMMITTER_EMAIL=seed@example.com")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

func device(t *testing.T, url string) *gitsync.Repo {
	t.Helper()
	r, err := gitsync.Clone(context.Background(), t.TempDir(), gitsync.Options{
		URL: url, Branch: "main", DraftPrefix: prefix, BlobLimit: 1 << 10,
	})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}
	return r
}

func who(name string) gitsync.Author {
	return gitsync.Author{
		Name:  name,
		Email: name + "@example.com",
		When:  time.Unix(1_800_000_000, 0),
	}
}

// serverFile reads path at rev on the remote, via the git CLI.
func serverFile(t *testing.T, s *testgit.Server, rev, path string) string {
	t.Helper()
	return cli(t, s.Dir("site"), "show", rev+":"+path)
}

func serverHasPath(t *testing.T, s *testgit.Server, rev, path string) bool {
	t.Helper()
	cmd := exec.Command("git", "cat-file", "-e", rev+":"+path)
	cmd.Dir = s.Dir("site")
	return cmd.Run() == nil
}

// mustRev(t)(r.MainRev()) unwraps a (rev, error) pair.
func mustRev(t *testing.T) func(string, error) string {
	return func(rev string, err error) string {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return rev
	}
}

func TestCloneIsPartialAndReadsFromObjectDB(t *testing.T) {
	_, url := seed(t)
	r := device(t, url)
	main := mustRev(t)(r.MainRev())

	got, err := r.ReadFile(main, "content/posts/post-3.md")
	if err != nil || !strings.Contains(string(got), "Body 3") {
		t.Fatalf("ReadFile small post = %q, %v", got, err)
	}
	if _, err := r.ReadFile(main, "static/images/big.jpg"); !errors.Is(
		err,
		gitsync.ErrBlobNotLocal,
	) {
		t.Fatalf("ReadFile big image err = %v, want ErrBlobNotLocal", err)
	}
	if _, err := r.ReadFile(main, "content/posts/nope.md"); !errors.Is(err, gitsync.ErrNotFound) {
		t.Fatalf("ReadFile missing path err = %v, want ErrNotFound", err)
	}
}

func TestCommitToMainWithoutWorktree(t *testing.T) {
	s, url := seed(t)
	r := device(t, url)
	base := mustRev(t)(r.MainRev())
	before := cli(t, s.Dir("site"), "rev-parse", "main:static/images/big.jpg")

	rev, err := r.CommitToMain(context.Background(), gitsync.Change{
		Base: base,
		Files: map[string][]byte{
			"content/posts/post-1.md": []byte("---\ntitle: Post 1\n---\n\nBody 1 fixed\n"),
		},
		Message: "Edit: Post 1",
		Author:  who("desktop"),
	})
	if err != nil {
		t.Fatalf("CommitToMain: %v", err)
	}
	if head := cli(t, s.Dir("site"), "rev-parse", "main"); head != rev {
		t.Fatalf("server main = %s, want %s", head, rev)
	}
	if got := cli(t, s.Dir("site"), "rev-parse", "main^"); got != base {
		t.Fatalf("parent = %s, want %s", got, base)
	}
	if got := serverFile(t, s, "main", "content/posts/post-1.md"); !strings.Contains(
		got,
		"Body 1 fixed",
	) {
		t.Fatalf("post-1 = %q", got)
	}
	// The large blob was never downloaded, yet the new tree still points at it.
	if after := cli(t, s.Dir("site"), "rev-parse", "main:static/images/big.jpg"); after != before {
		t.Fatalf("big.jpg blob changed: %s -> %s", before, after)
	}
	if got := mustRev(t)(r.MainRev()); got != rev {
		t.Fatalf("local MainRev = %s, want %s", got, rev)
	}
}

func TestMainEditRetriesOntoMovedMainWhenPathsDiffer(t *testing.T) {
	s, url := seed(t)
	a, b := device(t, url), device(t, url)
	baseB := mustRev(t)(b.MainRev())

	if _, err := a.CommitToMain(context.Background(), gitsync.Change{
		Base: mustRev(t)(a.MainRev()), Message: "Edit: Post 1", Author: who("desktop"),
		Files: map[string][]byte{"content/posts/post-1.md": []byte("desktop\n")},
	}); err != nil {
		t.Fatal(err)
	}
	rev, err := b.CommitToMain(context.Background(), gitsync.Change{
		Base: baseB, Message: "Edit: Post 2", Author: who("phone"),
		Files: map[string][]byte{"content/posts/post-2.md": []byte("phone\n")},
	})
	if err != nil {
		t.Fatalf("stale but non-overlapping edit: %v", err)
	}
	if got := cli(t, s.Dir("site"), "rev-list", "--count", "main"); got != "3" {
		t.Fatalf("main has %s commits, want 3 (seed, desktop, phone)", got)
	}
	if head := cli(t, s.Dir("site"), "rev-parse", "main"); head != rev {
		t.Fatalf("server main = %s, want %s", head, rev)
	}
	if serverFile(t, s, "main", "content/posts/post-1.md") != "desktop" ||
		serverFile(t, s, "main", "content/posts/post-2.md") != "phone" {
		t.Fatal("one device's edit was lost")
	}
}

func TestMainEditConflictsWhenSamePathMoved(t *testing.T) {
	s, url := seed(t)
	a, b := device(t, url), device(t, url)
	baseB := mustRev(t)(b.MainRev())

	winner, err := a.CommitToMain(context.Background(), gitsync.Change{
		Base: mustRev(t)(a.MainRev()), Message: "Edit: Post 1", Author: who("desktop"),
		Files: map[string][]byte{"content/posts/post-1.md": []byte("desktop\n")},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = b.CommitToMain(context.Background(), gitsync.Change{
		Base: baseB, Message: "Edit: Post 1", Author: who("phone"),
		Files: map[string][]byte{"content/posts/post-1.md": []byte("phone\n")},
	})
	if !errors.Is(err, gitsync.ErrConflict) {
		t.Fatalf("err = %v, want ErrConflict", err)
	}
	if head := cli(t, s.Dir("site"), "rev-parse", "main"); head != winner {
		t.Fatal("server main changed after a conflicting push")
	}
}

func TestDraftCoEditingAcrossDevices(t *testing.T) {
	s, url := seed(t)
	a, b := device(t, url), device(t, url)
	ctx := context.Background()
	branch := prefix + "/drafts/posts/hello"

	rev1, err := a.SaveDraft(ctx, "posts/hello", gitsync.Change{
		Message: "draft: hello", Author: who("desktop"),
		Files: map[string][]byte{
			"content/posts/hello.md": []byte("---\ntitle: Hello\n---\n\nFrom desktop.\n"),
		},
	})
	if err != nil {
		t.Fatalf("SaveDraft (new): %v", err)
	}
	mustPush(t, a)
	if got := cli(t, s.Dir("site"), "rev-parse", branch); got != rev1 {
		t.Fatalf("server draft = %s, want %s", got, rev1)
	}
	if serverHasPath(t, s, "main", "content/posts/hello.md") {
		t.Fatal("draft leaked into main")
	}

	if err := b.Fetch(ctx); err != nil {
		t.Fatal(err)
	}
	tip := mustRev(t)(b.DraftRev("posts/hello"))
	body, err := b.ReadFile(tip, "content/posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	rev2, err := b.SaveDraft(ctx, "posts/hello", gitsync.Change{
		Base: tip, Message: "draft: hello", Author: who("phone"),
		Files: map[string][]byte{
			"content/posts/hello.md":  append(body, []byte("And the phone.\n")...),
			"static/images/hello.jpg": []byte("jpegbytes"),
		},
	})
	if err != nil {
		t.Fatalf("SaveDraft (continue): %v", err)
	}
	mustPush(t, b)
	if got := cli(t, s.Dir("site"), "rev-parse", branch+"^"); got != rev1 {
		t.Fatalf("draft parent = %s, want desktop's %s", got, rev1)
	}
	if got := serverFile(t, s, rev2, "content/posts/hello.md"); !strings.Contains(
		got,
		"From desktop.",
	) ||
		!strings.Contains(got, "And the phone.") {
		t.Fatalf("hello.md = %q", got)
	}
}

func TestNewDraftRejectedWhenBranchExists(t *testing.T) {
	_, url := seed(t)
	a, b := device(t, url), device(t, url)
	ctx := context.Background()
	ch := gitsync.Change{
		Message: "draft",
		Author:  who("x"),
		Files:   map[string][]byte{"content/posts/hello.md": []byte("x\n")},
	}
	if _, err := a.SaveDraft(ctx, "posts/hello", ch); err != nil {
		t.Fatal(err)
	}
	mustPush(t, a)
	// b saves the same new draft without having seen a's: that is fine locally, and blocked at the push.
	if _, err := b.SaveDraft(ctx, "posts/hello", ch); err != nil {
		t.Fatal(err)
	}
	res, err := b.PushDrafts(ctx)
	if err != nil || len(res.Pushed) != 0 || len(res.Blocked) != 1 ||
		!errors.Is(res.Blocked[0].Err, gitsync.ErrConflict) {
		t.Fatalf("PushDrafts = %+v, %v", res, err)
	}
}

func TestPublishSquashesOntoMovedMain(t *testing.T) {
	s, url := seed(t)
	a, b := device(t, url), device(t, url)
	ctx := context.Background()

	// Desktop writes a two-commit draft: adds hello.md + image, deletes post-3.
	d1, err := a.SaveDraft(ctx, "posts/hello", gitsync.Change{
		Message: "draft 1", Author: who("desktop"),
		Files: map[string][]byte{"content/posts/hello.md": []byte("v1\n")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.SaveDraft(ctx, "posts/hello", gitsync.Change{
		Base: d1, Message: "draft 2", Author: who("desktop"),
		Files: map[string][]byte{
			"content/posts/hello.md":  []byte("v2\n"),
			"static/images/hello.jpg": []byte("jpegbytes"),
			"content/posts/post-3.md": nil,
		},
	}); err != nil {
		t.Fatal(err)
	}

	// Meanwhile the phone edits a different post on main.
	moved, err := b.CommitToMain(ctx, gitsync.Change{
		Base: mustRev(t)(b.MainRev()), Message: "Edit: Post 1", Author: who("phone"),
		Files: map[string][]byte{"content/posts/post-1.md": []byte("phone\n")},
	})
	if err != nil {
		t.Fatal(err)
	}

	rev, err := a.Publish(
		ctx,
		"posts/hello",
		draftRev(t, a, "posts/hello"),
		"Publish: Hello",
		who("desktop"),
	)
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	site := s.Dir("site")
	if head := cli(t, site, "rev-parse", "main"); head != rev {
		t.Fatalf("server main = %s, want %s", head, rev)
	}
	if got := cli(t, site, "rev-list", "--parents", "-n", "1", "main"); got != rev+" "+moved {
		t.Fatalf("publish commit parents = %q, want single parent %s", got, moved)
	}
	if serverFile(t, s, "main", "content/posts/hello.md") != "v2" ||
		serverFile(t, s, "main", "static/images/hello.jpg") != "jpegbytes" ||
		serverFile(t, s, "main", "content/posts/post-1.md") != "phone" {
		t.Fatal("published tree is missing the draft's or the phone's changes")
	}
	if serverHasPath(t, s, "main", "content/posts/post-3.md") {
		t.Fatal("draft deletion of post-3 not published")
	}
	if out := cli(t, site, "branch", "--list", prefix+"/drafts/*"); out != "" {
		t.Fatalf("draft branch not deleted: %q", out)
	}
	if _, err := a.DraftRev("posts/hello"); !errors.Is(err, gitsync.ErrNotFound) {
		t.Fatalf("local DraftRev after publish err = %v, want ErrNotFound", err)
	}
}

func TestPublishConflictsWhenMainChangedADraftedPath(t *testing.T) {
	s, url := seed(t)
	a, b := device(t, url), device(t, url)
	ctx := context.Background()

	if _, err := a.SaveDraft(ctx, "posts/post-1", gitsync.Change{
		Message: "draft", Author: who("desktop"),
		Files: map[string][]byte{"content/posts/post-1.md": []byte("draft\n")},
	}); err != nil {
		t.Fatal(err)
	}
	moved, err := b.CommitToMain(ctx, gitsync.Change{
		Base: mustRev(t)(b.MainRev()), Message: "Edit: Post 1", Author: who("phone"),
		Files: map[string][]byte{"content/posts/post-1.md": []byte("phone\n")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Publish(ctx, "posts/post-1", draftRev(t, a, "posts/post-1"), "Publish", who("desktop")); !errors.Is(
		err,
		gitsync.ErrConflict,
	) {
		t.Fatalf("err = %v, want ErrConflict", err)
	}
	if head := cli(t, s.Dir("site"), "rev-parse", "main"); head != moved {
		t.Fatal("main changed despite conflict")
	}
}

func TestPublishFromDeviceThatNeverSawTheDraftBase(t *testing.T) {
	s, url := seed(t)
	a, b := device(t, url), device(t, url)
	ctx := context.Background()

	if _, err := a.SaveDraft(ctx, "posts/hello", gitsync.Change{
		Message: "draft", Author: who("desktop"),
		Files: map[string][]byte{"content/posts/hello.md": []byte("hi\n")},
	}); err != nil {
		t.Fatal(err)
	}
	mustPush(t, a)
	if _, err := b.CommitToMain(ctx, gitsync.Change{
		Base: mustRev(t)(b.MainRev()), Message: "Edit", Author: who("phone"),
		Files: map[string][]byte{"content/posts/post-2.md": []byte("phone\n")},
	}); err != nil {
		t.Fatal(err)
	}
	// A third device clones (depth 1) after main moved, so the draft's base is not local.
	c := device(t, url)
	if _, err := c.Publish(ctx, "posts/hello", draftRev(t, c, "posts/hello"), "Publish", who("laptop")); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if serverFile(t, s, "main", "content/posts/hello.md") != "hi" ||
		serverFile(t, s, "main", "content/posts/post-2.md") != "phone" {
		t.Fatal("published tree wrong")
	}
}

func TestConcurrentNewDraftOneWins(t *testing.T) {
	s, url := seed(t)
	devices := []*gitsync.Repo{device(t, url), device(t, url)}
	revs := make([]string, len(devices))
	for i, d := range devices {
		rev, err := d.SaveDraft(context.Background(), "posts/race", gitsync.Change{
			Files: map[string][]byte{
				"content/posts/race.md": []byte(fmt.Sprintf("device %d\n", i)),
			},
			Message: "start race draft",
			Author:  who(fmt.Sprintf("device%d", i)),
		})
		if err != nil {
			t.Fatalf("SaveDraft: %v", err)
		}
		revs[i] = rev
	}
	type result struct {
		res gitsync.PushResult
		err error
	}
	results := make(chan result, len(devices))
	for _, d := range devices {
		go func() {
			res, err := d.PushDrafts(context.Background())
			results <- result{res, err}
		}()
	}
	pushed, blocked := 0, 0
	for range devices {
		r := <-results
		if r.err != nil {
			t.Fatalf("PushDrafts: %v", r.err)
		}
		pushed += len(r.res.Pushed)
		blocked += len(r.res.Blocked)
	}
	if pushed != 1 || blocked != 1 {
		t.Fatalf("%d pushed, %d blocked; want one of each", pushed, blocked)
	}
	got := cli(t, s.Dir("site"), "rev-parse", prefix+"/drafts/posts/race")
	if got != revs[0] && got != revs[1] {
		t.Fatalf("draft on server = %s, want one of %v", got, revs)
	}
}
