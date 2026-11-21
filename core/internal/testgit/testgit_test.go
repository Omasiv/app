package testgit_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/internal/testgit"
)

// git runs the git CLI in dir with a fixed identity and no user/system config.
func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

func gitFails(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(
		os.Environ(),
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_TERMINAL_PROMPT=0",
	)
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("git %s: expected failure, got success\n%s", strings.Join(args, " "), out)
	}
}

func TestPushThenCloneOnAnotherDevice(t *testing.T) {
	s := testgit.New(t)
	url := s.InitBare("site")

	a := t.TempDir()
	git(t, a, "clone", url, ".")
	if err := os.WriteFile(filepath.Join(a, "hello.md"), []byte("# hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, a, "add", ".")
	git(t, a, "commit", "-m", "first")
	git(t, a, "push", "origin", "HEAD:main")

	b := t.TempDir()
	git(t, b, "clone", url, ".")
	got, err := os.ReadFile(filepath.Join(b, "hello.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "# hi\n" {
		t.Fatalf("hello.md = %q", got)
	}
	if head := git(t, s.Dir("site"), "rev-parse", "main"); head != git(t, a, "rev-parse", "HEAD") {
		t.Fatalf("server main %s != pushed HEAD", head)
	}
}

func TestPartialCloneIsHonoured(t *testing.T) {
	s := testgit.New(t)
	url := s.InitBare("site")

	a := t.TempDir()
	git(t, a, "clone", url, ".")
	os.WriteFile(filepath.Join(a, "big.bin"), []byte(strings.Repeat("x", 1<<16)), 0o644)
	git(t, a, "add", ".")
	git(t, a, "commit", "-m", "blob")
	git(t, a, "push", "origin", "HEAD:main")

	b := t.TempDir()
	git(t, b, "clone", "--filter=blob:none", "--no-checkout", url, ".")
	if got := git(t, b, "config", "remote.origin.promisor"); got != "true" {
		t.Fatalf("remote.origin.promisor = %q; server did not accept the filter", got)
	}
	// The blob must be missing locally until fetched on demand.
	missing := git(t, b, "rev-list", "--objects", "--missing=print", "HEAD")
	if !strings.Contains(missing, "?") {
		t.Fatalf("expected missing blobs in a blob:none clone, got:\n%s", missing)
	}
}

func TestUnknownRepoIsNotServed(t *testing.T) {
	s := testgit.New(t)
	s.InitBare("site")
	gitFails(t, t.TempDir(), "clone", s.URL("nope"), ".")
}

func TestServersAreIsolated(t *testing.T) {
	s1, s2 := testgit.New(t), testgit.New(t)
	s1.InitBare("site")
	if s1.Dir("site") == s2.Dir("site") {
		t.Fatal("two servers share a root")
	}
	gitFails(t, t.TempDir(), "clone", s2.URL("site"), ".")
}

func TestRequireAuth(t *testing.T) {
	s := testgit.New(t)
	url := s.InitBare("site")
	a := t.TempDir()
	git(t, a, "clone", url, ".")
	if err := os.WriteFile(filepath.Join(a, "hello.md"), []byte("# hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, a, "add", ".")
	git(t, a, "commit", "-m", "first")
	git(t, a, "push", "origin", "HEAD:main")

	s.RequireAuth("user", "test-token-1")
	gitFails(t, t.TempDir(), "clone", url, ".")
	if n := s.AuthAttempts(); n != 0 {
		t.Fatalf("AuthAttempts = %d after an anonymous clone, want 0", n)
	}
	gitFails(t, t.TempDir(), "clone", strings.Replace(url, "http://", "http://user:wrong@", 1), ".")
	git(
		t,
		t.TempDir(),
		"clone",
		strings.Replace(url, "http://", "http://user:test-token-1@", 1),
		".",
	)
	if s.AuthAttempts() == 0 {
		t.Fatal("AuthAttempts = 0 after clones that sent credentials")
	}

	s.RequireAuth("user", "test-token-2")
	gitFails(
		t,
		t.TempDir(),
		"clone",
		strings.Replace(url, "http://", "http://user:test-token-1@", 1),
		".",
	)
}
