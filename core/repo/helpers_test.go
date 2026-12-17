package repo

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
)

// gitCLI runs the git CLI in dir with a fixed identity and returns trimmed stdout. Tests use it to
// set up and inspect repositories; the code under test does not.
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

// seedRemote creates a bare repository on srv named name, with branch main holding files, and
// returns its clone URL. Each file is a top-level or nested path.
func seedRemote(t testing.TB, srv *testgit.Server, name string, files map[string]string) string {
	t.Helper()
	url := srv.InitBare(name)
	src := t.TempDir()
	gitCLI(t, src, "init", "-q", "-b", "main")
	for p, c := range files {
		writeSeed(t, src, p, c)
	}
	gitCLI(t, src, "add", "-A")
	gitCLI(t, src, "commit", "-q", "-m", "seed")
	gitCLI(t, src, "push", "-q", url, "main")
	return url
}

// writeSeed writes content to dir/p, creating parent directories.
func writeSeed(t testing.TB, dir, p, content string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(p))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// serverRef returns the hash of ref in the server's bare repository, or "" if absent.
func serverRef(t testing.TB, srv *testgit.Server, name, ref string) string {
	t.Helper()
	cmd := exec.Command("git", "--git-dir", srv.Dir(name), "rev-parse", "--verify", "-q", ref)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
