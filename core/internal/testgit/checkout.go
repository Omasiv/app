package testgit

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	git "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing/object"
)

// NewCheckout makes a normal (non-bare) repository on branch main in a temp dir, the way a user's
// own checkout looks, using go-git only (no git binary). commit writes files into the working
// folder, commits them on the checked-out branch and returns the new commit's hash.
func NewCheckout(
	t testing.TB,
) (dir string, commit func(files map[string]string, msg string) string) {
	t.Helper()
	dir = t.TempDir()
	r, err := git.PlainInit(dir, false)
	if err != nil {
		t.Fatalf("testgit: init checkout: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0o644); err != nil {
		t.Fatalf("testgit: HEAD: %v", err)
	}
	// The user's global commit.gpgSign must not reach the test repository.
	cfg, err := r.Config()
	if err != nil {
		t.Fatalf("testgit: config: %v", err)
	}
	cfg.Raw.Section("commit").SetOption("gpgsign", "false")
	if err := r.SetConfig(cfg); err != nil {
		t.Fatalf("testgit: set config: %v", err)
	}
	commit = func(files map[string]string, msg string) string {
		t.Helper()
		w, err := r.Worktree()
		if err != nil {
			t.Fatalf("testgit: worktree: %v", err)
		}
		for p, body := range files {
			full := filepath.Join(dir, filepath.FromSlash(p))
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatalf("testgit: mkdir: %v", err)
			}
			if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
				t.Fatalf("testgit: write %s: %v", p, err)
			}
			if _, err := w.Add(p); err != nil {
				t.Fatalf("testgit: add %s: %v", p, err)
			}
		}
		sig := &object.Signature{Name: "User", Email: "user@example.com", When: time.Now()}
		h, err := w.Commit(msg, &git.CommitOptions{Author: sig, Committer: sig})
		if err != nil {
			t.Fatalf("testgit: commit: %v", err)
		}
		return h.String()
	}
	return dir, commit
}
