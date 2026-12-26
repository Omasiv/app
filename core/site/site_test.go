package site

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
	"github.com/go-git/go-git/v5/plumbing"
)

var who = repo.Signature{Name: "Test", Email: "test@example.invalid", When: time.Unix(1700000000, 0)}

var cfg = Config{Branch: "main", Prefix: "omasiv"}

const draft = "posts/hello"

func gitCLI(t testing.TB, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir,
		"-c", "user.name=Test", "-c", "user.email=test@example.invalid"}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// seedSite creates origin with a publish branch and three files.
func seedSite(t *testing.T, srv *testgit.Server) string {
	t.Helper()
	url := srv.InitBare("site")
	src := t.TempDir()
	gitCLI(t, src, "init", "-q", "-b", "main")
	for p, c := range map[string]string{
		"omasiv.yml":     "name: Site\n",
		"posts/hello.md": "hello",
		"about.md":       "about",
	} {
		full := filepath.Join(src, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitCLI(t, src, "add", "-A")
	gitCLI(t, src, "commit", "-q", "-m", "seed")
	gitCLI(t, src, "push", "-q", url, "main")
	return url
}

// device is one clone of the site, as one of the user's devices sees it.
func device(t *testing.T, url string) *Site {
	t.Helper()
	r, err := repo.Clone(context.Background(), url, filepath.Join(t.TempDir(), "clone.git"), repo.Options{})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}
	s, err := New(r, cfg)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// upstream edits a file on origin's publish branch, as another device or a publish would.
func upstream(t *testing.T, url, path, content string) {
	t.Helper()
	dir := t.TempDir()
	gitCLI(t, dir, "clone", "-q", url, ".")
	full := filepath.Join(dir, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCLI(t, dir, "commit", "-q", "-am", "upstream "+path)
	gitCLI(t, dir, "push", "-q", url, "main")
}

func put(path, content string) repo.Change {
	return repo.Change{Path: path, Content: []byte(content)}
}

func originMain(t *testing.T, srv *testgit.Server) string {
	t.Helper()
	return gitCLI(t, srv.Dir("site"), "rev-parse", "main")
}

func originShow(t *testing.T, srv *testgit.Server, path string) string {
	t.Helper()
	return gitCLI(t, srv.Dir("site"), "show", "main:"+path)
}

func originDraft(t *testing.T, srv *testgit.Server, name string) string {
	t.Helper()
	out, err := exec.Command("git", "-C", srv.Dir("site"), "rev-parse", "-q", "--verify",
		"refs/heads/omasiv/drafts/"+name).CombinedOutput()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func TestNewRejectsBadConfig(t *testing.T) {
	r := &repo.Repo{}
	if _, err := New(r, Config{Branch: "", Prefix: "omasiv"}); err == nil {
		t.Error("empty branch accepted")
	}
	if _, err := New(r, Config{Branch: "main", Prefix: "omasiv/"}); err == nil {
		t.Error("prefix with trailing slash accepted")
	}
}

func TestCheckName(t *testing.T) {
	for _, ok := range []string{"posts/hello", "pages/about-us"} {
		if err := checkName(ok); err != nil {
			t.Errorf("checkName(%q): %v", ok, err)
		}
	}
	for _, bad := range []string{"hello", "posts/", "/hello", "posts/../x", "a/b/c", "posts/a b"} {
		if err := checkName(bad); err == nil {
			t.Errorf("checkName(%q) accepted", bad)
		}
	}
}

// The trailer format is part of the on-disk format (ADR 0008): this golden test fixes it.
func TestSaveWritesTrailersInFixedFormat(t *testing.T) {
	srv := testgit.New(t)
	s := device(t, seedSite(t, srv))
	host := originMain(t, srv)

	c, err := s.Save(draft, []repo.Change{put("posts/hello.md", "v2")}, who)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	msg, err := s.r.Message(c.String())
	if err != nil {
		t.Fatal(err)
	}
	want := "Save draft posts/hello\n\nDraft-Base: " + host + "\nDraft-Touched: posts/hello.md\n"
	if msg != want {
		t.Fatalf("message =\n%q\nwant\n%q", msg, want)
	}
}

func TestSaveKeepsBaseAndAccumulatesTouched(t *testing.T) {
	srv := testgit.New(t)
	s := device(t, seedSite(t, srv))
	host := originMain(t, srv)

	if _, err := s.Save(draft, []repo.Change{put("posts/hello.md", "v2")}, who); err != nil {
		t.Fatal(err)
	}
	c, err := s.Save(draft, []repo.Change{put("about.md", "about v2")}, who)
	if err != nil {
		t.Fatal(err)
	}
	msg, _ := s.r.Message(c.String())
	m, err := parseDraftMessage(msg)
	if err != nil {
		t.Fatal(err)
	}
	if m.Base.String() != host {
		t.Errorf("base = %s, want %s (the commit the draft started from)", m.Base, host)
	}
	if got := strings.Join(m.Touched, ","); got != "about.md,posts/hello.md" {
		t.Errorf("touched = %s", got)
	}
}

func TestSaveNeedsAPublishBranch(t *testing.T) {
	srv := testgit.New(t)
	s := device(t, seedSite(t, srv))
	if err := s.r.DeleteRef("refs/remotes/origin/main"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Save(draft, []repo.Change{put("posts/hello.md", "x")}, who); !errors.Is(err, ErrNoPublishBranch) {
		t.Fatalf("Save without publish branch: %v, want ErrNoPublishBranch", err)
	}
}

func TestSyncSendsLocalDraftAndClearsLocalRef(t *testing.T) {
	srv := testgit.New(t)
	s := device(t, seedSite(t, srv))
	c, err := s.Save(draft, []repo.Change{put("posts/hello.md", "v2")}, who)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Sync(context.Background(), SyncOptions{Author: who}); err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if got := originDraft(t, srv, draft); got != c.String() {
		t.Fatalf("origin draft = %q, want %s", got, c)
	}
	ds, err := s.ListDrafts()
	if err != nil {
		t.Fatal(err)
	}
	if len(ds) != 1 || ds[0].Local || !ds[0].Remote {
		t.Fatalf("after sync ListDrafts = %+v, want one remote-only draft", ds)
	}
}

func TestDraftIsReadOnAnotherDevice(t *testing.T) {
	srv := testgit.New(t)
	url := seedSite(t, srv)
	a := device(t, url)
	if _, err := a.Save(draft, []repo.Change{put("posts/hello.md", "from A")}, who); err != nil {
		t.Fatal(err)
	}
	if err := a.Sync(context.Background(), SyncOptions{Author: who}); err != nil {
		t.Fatal(err)
	}
	b := device(t, url)
	got, err := b.ReadDraft(context.Background(), draft, "posts/hello.md")
	if err != nil {
		t.Fatalf("ReadDraft on B: %v", err)
	}
	if string(got) != "from A" {
		t.Fatalf("B reads %q, want %q", got, "from A")
	}
}

// Publish cases from ADR 0006, table driven.
func TestPublishCases(t *testing.T) {
	t.Run("no upstream change", func(t *testing.T) {
		srv := testgit.New(t)
		s := device(t, seedSite(t, srv))
		if _, err := s.Save(draft, []repo.Change{put("posts/hello.md", "published")}, who); err != nil {
			t.Fatal(err)
		}
		pub, err := s.Publish(context.Background(), draft, PublishOptions{Author: who})
		if err != nil {
			t.Fatalf("Publish: %v", err)
		}
		if originMain(t, srv) != pub.String() {
			t.Fatalf("origin main = %s, want published %s", originMain(t, srv), pub)
		}
		if got := originShow(t, srv, "posts/hello.md"); got != "published" {
			t.Fatalf("published content = %q", got)
		}
		if got := originShow(t, srv, "about.md"); got != "about" {
			t.Fatalf("untouched file changed: %q", got)
		}
		if originDraft(t, srv, draft) != "" {
			t.Fatal("draft still on origin after publish")
		}
		if ds, _ := s.ListDrafts(); len(ds) != 0 {
			t.Fatalf("drafts after publish = %+v", ds)
		}
	})

	t.Run("other paths changed upstream", func(t *testing.T) {
		srv := testgit.New(t)
		url := seedSite(t, srv)
		s := device(t, url)
		if _, err := s.Save(draft, []repo.Change{put("posts/hello.md", "draft text")}, who); err != nil {
			t.Fatal(err)
		}
		upstream(t, url, "about.md", "about, edited elsewhere")
		if _, err := s.Publish(context.Background(), draft, PublishOptions{Author: who}); err != nil {
			t.Fatalf("Publish with other paths changed: %v", err)
		}
		if got := originShow(t, srv, "posts/hello.md"); got != "draft text" {
			t.Fatalf("draft not applied: %q", got)
		}
		if got := originShow(t, srv, "about.md"); got != "about, edited elsewhere" {
			t.Fatalf("upstream change lost: %q", got)
		}
	})

	t.Run("same path changed upstream is a conflict", func(t *testing.T) {
		srv := testgit.New(t)
		url := seedSite(t, srv)
		s := device(t, url)
		if _, err := s.Save(draft, []repo.Change{put("posts/hello.md", "mine")}, who); err != nil {
			t.Fatal(err)
		}
		upstream(t, url, "posts/hello.md", "theirs")
		before := originMain(t, srv)

		_, err := s.Publish(context.Background(), draft, PublishOptions{Author: who})
		var conflict *Conflict
		if !errors.As(err, &conflict) {
			t.Fatalf("Publish = %v, want *Conflict", err)
		}
		if len(conflict.Paths) != 1 || conflict.Paths[0].Path != "posts/hello.md" {
			t.Fatalf("conflict paths = %+v", conflict.Paths)
		}
		pc := conflict.Paths[0]
		if string(pc.Mine) != "mine" || string(pc.Theirs) != "theirs" || !pc.MineExists || !pc.TheirsExists {
			t.Fatalf("conflict versions = mine %q, theirs %q", pc.Mine, pc.Theirs)
		}
		if originMain(t, srv) != before {
			t.Fatal("a conflicted publish moved the publish branch")
		}
		if ds, _ := s.ListDrafts(); len(ds) != 1 || !ds[0].Local {
			t.Fatalf("a conflicted publish removed the draft: %+v", ds)
		}
	})

	t.Run("resolve mine", func(t *testing.T) {
		srv := testgit.New(t)
		url := seedSite(t, srv)
		s := device(t, url)
		if _, err := s.Save(draft, []repo.Change{put("posts/hello.md", "mine")}, who); err != nil {
			t.Fatal(err)
		}
		upstream(t, url, "posts/hello.md", "theirs")
		if _, err := s.Publish(context.Background(), draft, PublishOptions{Author: who,
			Resolve: map[string]Choice{"posts/hello.md": {Side: Mine}}}); err != nil {
			t.Fatalf("Publish resolved mine: %v", err)
		}
		if got := originShow(t, srv, "posts/hello.md"); got != "mine" {
			t.Fatalf("published = %q, want mine", got)
		}
	})

	t.Run("resolve theirs", func(t *testing.T) {
		srv := testgit.New(t)
		url := seedSite(t, srv)
		s := device(t, url)
		if _, err := s.Save(draft, []repo.Change{put("posts/hello.md", "mine")}, who); err != nil {
			t.Fatal(err)
		}
		upstream(t, url, "posts/hello.md", "theirs")
		if _, err := s.Publish(context.Background(), draft, PublishOptions{Author: who,
			Resolve: map[string]Choice{"posts/hello.md": {Side: Theirs}}}); err != nil {
			t.Fatalf("Publish resolved theirs: %v", err)
		}
		if got := originShow(t, srv, "posts/hello.md"); got != "theirs" {
			t.Fatalf("published = %q, want theirs", got)
		}
	})

	t.Run("draft deletes a file", func(t *testing.T) {
		srv := testgit.New(t)
		s := device(t, seedSite(t, srv))
		if _, err := s.Save(draft, []repo.Change{{Path: "posts/hello.md", Delete: true}}, who); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Publish(context.Background(), draft, PublishOptions{Author: who}); err != nil {
			t.Fatalf("Publish delete: %v", err)
		}
		out, err := exec.Command("git", "-C", srv.Dir("site"), "cat-file", "-e", "main:posts/hello.md").CombinedOutput()
		if err == nil {
			t.Fatalf("file still on publish branch: %s", out)
		}
	})

	t.Run("missing draft", func(t *testing.T) {
		srv := testgit.New(t)
		s := device(t, seedSite(t, srv))
		if _, err := s.Publish(context.Background(), draft, PublishOptions{Author: who}); !errors.Is(err, ErrNoDraft) {
			t.Fatalf("Publish missing draft = %v, want ErrNoDraft", err)
		}
	})
}

// Two devices save different files in one draft: both edits reach origin (ADR 0013).
func TestSyncReplaysNonClashingPaths(t *testing.T) {
	srv := testgit.New(t)
	url := seedSite(t, srv)
	a := device(t, url)
	b := device(t, url)
	if _, err := a.Save(draft, []repo.Change{put("posts/hello.md", "from A")}, who); err != nil {
		t.Fatal(err)
	}
	if err := a.Sync(context.Background(), SyncOptions{Author: who}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Save(draft, []repo.Change{put("about.md", "from B")}, who); err != nil {
		t.Fatal(err)
	}
	if err := b.Sync(context.Background(), SyncOptions{Author: who}); err != nil {
		t.Fatalf("B's sync with a non-clashing change: %v", err)
	}
	tip := originDraft(t, srv, draft)
	if got := gitCLI(t, srv.Dir("site"), "show", tip+":posts/hello.md"); got != "from A" {
		t.Errorf("A's edit lost: posts/hello.md = %q", got)
	}
	if got := gitCLI(t, srv.Dir("site"), "show", tip+":about.md"); got != "from B" {
		t.Errorf("B's edit lost: about.md = %q", got)
	}
	msg := gitCLI(t, srv.Dir("site"), "log", "-1", "--format=%B", tip)
	m, err := parseDraftMessage(msg)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(m.Touched, ","); got != "about.md,posts/hello.md" {
		t.Errorf("touched = %s", got)
	}
	if ds, _ := b.ListDrafts(); len(ds) != 1 || ds[0].Local {
		t.Errorf("B still has local saves after sync: %+v", ds)
	}
}

// Both devices change the same file: nothing is pushed until the user picks a side (ADR 0013).
func TestSyncClashNeedsAChoice(t *testing.T) {
	for _, tc := range []struct {
		name string
		side Side
		want string
	}{
		{"mine", Mine, "from B"},
		{"theirs", Theirs, "from A"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := testgit.New(t)
			url := seedSite(t, srv)
			a := device(t, url)
			b := device(t, url)
			if _, err := a.Save(draft, []repo.Change{put("posts/hello.md", "from A")}, who); err != nil {
				t.Fatal(err)
			}
			if err := a.Sync(context.Background(), SyncOptions{Author: who}); err != nil {
				t.Fatal(err)
			}
			if _, err := b.Save(draft, []repo.Change{put("posts/hello.md", "from B")}, who); err != nil {
				t.Fatal(err)
			}
			before := originDraft(t, srv, draft)

			err := b.Sync(context.Background(), SyncOptions{Author: who})
			var sc *SyncConflict
			if !errors.As(err, &sc) || len(sc.Drafts) != 1 || sc.Drafts[0].Draft != draft {
				t.Fatalf("Sync = %v, want *SyncConflict for %s", err, draft)
			}
			pc := sc.Drafts[0].Paths
			if len(pc) != 1 || pc[0].Path != "posts/hello.md" || string(pc[0].Mine) != "from B" || string(pc[0].Theirs) != "from A" {
				t.Fatalf("conflict = %+v", pc)
			}
			if originDraft(t, srv, draft) != before {
				t.Fatal("a conflicted sync moved origin's draft")
			}
			if ds, _ := b.ListDrafts(); len(ds) != 1 || !ds[0].Local {
				t.Fatalf("a conflicted sync dropped B's local save: %+v", ds)
			}

			err = b.Sync(context.Background(), SyncOptions{Author: who,
				Resolve: map[string]map[string]Choice{draft: {"posts/hello.md": {Side: tc.side}}}})
			if err != nil {
				t.Fatalf("Sync resolved %s: %v", tc.name, err)
			}
			tip := originDraft(t, srv, draft)
			if got := gitCLI(t, srv.Dir("site"), "show", tip+":posts/hello.md"); got != tc.want {
				t.Fatalf("origin draft has %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDiscardRemovesDraftHereAndOnOrigin(t *testing.T) {
	srv := testgit.New(t)
	s := device(t, seedSite(t, srv))
	if _, err := s.Save(draft, []repo.Change{put("posts/hello.md", "x")}, who); err != nil {
		t.Fatal(err)
	}
	if err := s.Sync(context.Background(), SyncOptions{Author: who}); err != nil {
		t.Fatal(err)
	}
	if err := s.Discard(context.Background(), draft); err != nil {
		t.Fatalf("Discard: %v", err)
	}
	if originDraft(t, srv, draft) != "" {
		t.Fatal("draft still on origin")
	}
	if ds, _ := s.ListDrafts(); len(ds) != 0 {
		t.Fatalf("drafts after discard = %+v", ds)
	}
	if err := s.Discard(context.Background(), draft); !errors.Is(err, ErrNoDraft) {
		t.Fatalf("second discard = %v, want ErrNoDraft", err)
	}
}

func TestParseDraftMessageRejectsNonDraft(t *testing.T) {
	if _, err := parseDraftMessage("Publish posts/hello\n"); err == nil {
		t.Fatal("a publish commit was read as a draft")
	}
	h := plumbing.NewHash("0123456789012345678901234567890123456789")
	m, err := parseDraftMessage("x\n\nDraft-Base: " + h.String() + "\nDraft-Touched: b.md\nDraft-Touched: a.md\n")
	if err != nil {
		t.Fatal(err)
	}
	if m.Base != h || strings.Join(m.Touched, ",") != "a.md,b.md" {
		t.Fatalf("parsed = %+v", m)
	}
}
