package platform_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/api"
	"github.com/webxsid/pressroom/desktop/platform"
)

func needGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
}

func run(t *testing.T, dir string, env []string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, dir, p, body string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(p))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir, p string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(p)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// newRepo is a user's checkout on main in a folder with a space and an accent in its name.
func newRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	needGit(t)
	dir := filepath.Join(t.TempDir(), "my blog é")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	run(t, dir, nil, "init", "-q", "-b", "main")
	for k, v := range map[string]string{
		"user.name": "User", "user.email": "user@example.com", "commit.gpgsign": "false",
	} {
		run(t, dir, nil, "config", k, v)
	}
	for p, b := range files {
		write(t, dir, p, b)
	}
	run(t, dir, nil, "add", "-A")
	run(t, dir, nil, "commit", "-qm", "first")
	return dir
}

// commitOff builds a commit on top of parent with files changed, without touching the folder
// or the index: what the app's core does.
func commitOff(t *testing.T, dir, parent string, files map[string]string) string {
	t.Helper()
	idx := []string{"GIT_INDEX_FILE=" + filepath.Join(t.TempDir(), "index")}
	run(t, dir, idx, "read-tree", parent)
	for p, b := range files {
		f := filepath.Join(t.TempDir(), "blob")
		if err := os.WriteFile(f, []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
		h := run(t, dir, nil, "hash-object", "-w", f)
		run(t, dir, idx, "update-index", "--add", "--cacheinfo", "100644,"+h+","+p)
	}
	tree := run(t, dir, idx, "write-tree")
	return run(t, dir, nil, "commit-tree", tree, "-p", parent, "-m", "from the app")
}

func head(t *testing.T, dir string) string { return run(t, dir, nil, "rev-parse", "HEAD") }

func advance(t *testing.T, dir, branch, from, to string, sign bool) (string, error) {
	t.Helper()
	return platform.NewLocalGit().Advance(context.Background(), api.AdvanceRequest{
		RepoDir: dir, Branch: branch, From: from, To: to, Sign: sign,
	})
}

func TestAdvanceFastForwardsFilesAndIndex(t *testing.T) {
	dir := newRepo(t, map[string]string{"a.md": "a\n"})
	from := head(t, dir)
	to := commitOff(t, dir, from, map[string]string{"a.md": "A\n", "new.md": "n\n"})
	got, err := advance(t, dir, "main", from, to, false)
	if err != nil || got != to {
		t.Fatalf("Advance = %s, %v", got, err)
	}
	if read(t, dir, "a.md") != "A\n" || read(t, dir, "new.md") != "n\n" {
		t.Fatal("the folder was not updated")
	}
	if st := run(t, dir, nil, "status", "--porcelain"); st != "" {
		t.Fatalf("status = %q", st)
	}
}

func TestAdvanceRefusesDirtyTouchedFile(t *testing.T) {
	dir := newRepo(t, map[string]string{"a.md": "a\n"})
	from := head(t, dir)
	write(t, dir, "a.md", "mine\n")
	to := commitOff(t, dir, from, map[string]string{"a.md": "A\n"})
	_, err := advance(t, dir, "main", from, to, false)
	var de *api.LocalDirtyError
	if !errors.As(err, &de) || !reflect.DeepEqual(de.Paths, []string{"a.md"}) {
		t.Fatalf("err = %v, want LocalDirtyError{a.md}", err)
	}
	if read(t, dir, "a.md") != "mine\n" || head(t, dir) != from {
		t.Fatal("a refused advance changed the folder")
	}
}

func TestAdvanceRefusesUntrackedAtNewPath(t *testing.T) {
	dir := newRepo(t, map[string]string{"a.md": "a\n"})
	from := head(t, dir)
	write(t, dir, "new.md", "mine\n")
	to := commitOff(t, dir, from, map[string]string{"new.md": "app\n"})
	_, err := advance(t, dir, "main", from, to, false)
	var de *api.LocalDirtyError
	if !errors.As(err, &de) || !reflect.DeepEqual(de.Paths, []string{"new.md"}) {
		t.Fatalf("err = %v, want LocalDirtyError{new.md}", err)
	}
	if read(t, dir, "new.md") != "mine\n" || head(t, dir) != from {
		t.Fatal("a refused advance changed the folder")
	}
}

func TestAdvanceKeepsDirtyUntouchedFile(t *testing.T) {
	dir := newRepo(t, map[string]string{"a.md": "a\n", "b.md": "b\n"})
	from := head(t, dir)
	write(t, dir, "b.md", "mine\n")
	to := commitOff(t, dir, from, map[string]string{"a.md": "A\n"})
	if _, err := advance(t, dir, "main", from, to, false); err != nil {
		t.Fatal(err)
	}
	if read(t, dir, "b.md") != "mine\n" || read(t, dir, "a.md") != "A\n" {
		t.Fatal("the user's edit was lost or the file not updated")
	}
}

func TestAdvanceSubfolderOnly(t *testing.T) {
	dir := newRepo(t, map[string]string{"apps/blog/a.md": "a\n", "apps/other/x.md": "x\n"})
	from := head(t, dir)
	write(t, dir, "apps/other/x.md", "mine\n")
	to := commitOff(t, dir, from, map[string]string{"apps/blog/a.md": "A\n"})
	if _, err := advance(t, dir, "main", from, to, false); err != nil {
		t.Fatal(err)
	}
	if read(t, dir, "apps/other/x.md") != "mine\n" {
		t.Fatal("the user's edit was lost")
	}
}

func TestAdvanceBranchMoved(t *testing.T) {
	dir := newRepo(t, map[string]string{"a.md": "a\n"})
	from := head(t, dir)
	to := commitOff(t, dir, from, map[string]string{"a.md": "A\n"})
	write(t, dir, "b.md", "b\n")
	run(t, dir, nil, "add", "b.md")
	run(t, dir, nil, "commit", "-qm", "user")
	moved := head(t, dir)
	if _, err := advance(t, dir, "main", from, to, false); !errors.Is(
		err,
		api.ErrLocalBranchMoved,
	) {
		t.Fatalf("err = %v, want ErrLocalBranchMoved", err)
	}
	if head(t, dir) != moved {
		t.Fatal("the branch moved")
	}
}

func TestAdvanceOtherBranchCheckedOut(t *testing.T) {
	dir := newRepo(t, map[string]string{"a.md": "a\n"})
	from := head(t, dir)
	run(t, dir, nil, "checkout", "-qb", "work")
	to := commitOff(t, dir, from, map[string]string{"a.md": "A\n"})
	if _, err := advance(t, dir, "main", from, to, false); err != nil {
		t.Fatal(err)
	}
	if run(t, dir, nil, "rev-parse", "main") != to {
		t.Fatal("main was not moved")
	}
	if read(t, dir, "a.md") != "a\n" || run(t, dir, nil, "status", "--porcelain") != "" {
		t.Fatal("the folder on another branch was touched")
	}
	if _, err := advance(t, dir, "main", from, to, false); !errors.Is(
		err,
		api.ErrLocalBranchMoved,
	) {
		t.Fatalf("stale update-ref: err = %v", err)
	}
}

func TestAdvanceBranchInOtherWorktree(t *testing.T) {
	dir := newRepo(t, map[string]string{"a.md": "a\n"})
	from := head(t, dir)
	run(t, dir, nil, "checkout", "-qb", "work")
	other := filepath.Join(t.TempDir(), "wt")
	run(t, dir, nil, "worktree", "add", "-q", other, "main")
	to := commitOff(t, dir, from, map[string]string{"a.md": "A\n"})
	_, err := advance(t, dir, "main", from, to, false)
	var be *api.LocalBranchElsewhereError
	if !errors.As(err, &be) || be.Branch != "main" {
		t.Fatalf("err = %v, want LocalBranchElsewhereError", err)
	}
}

func TestAdvanceSigns(t *testing.T) {
	dir := newRepo(t, map[string]string{"a.md": "a\n"})
	if _, err := exec.LookPath("ssh-keygen"); err != nil {
		t.Skip("ssh-keygen not installed")
	}
	key := filepath.Join(t.TempDir(), "key")
	if out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", key).CombinedOutput(); err != nil {
		t.Fatalf("ssh-keygen: %v %s", err, out)
	}
	pub, _ := os.ReadFile(key + ".pub")
	allowed := filepath.Join(t.TempDir(), "allowed")
	if err := os.WriteFile(allowed, []byte("user@example.com "+string(pub)), 0o644); err != nil {
		t.Fatal(err)
	}
	run(t, dir, nil, "config", "gpg.format", "ssh")
	run(t, dir, nil, "config", "user.signingkey", key)
	run(t, dir, nil, "config", "gpg.ssh.allowedSignersFile", allowed)
	from := head(t, dir)
	to := commitOff(t, dir, from, map[string]string{"a.md": "A\n"})
	got, err := advance(t, dir, "main", from, to, true)
	if err != nil {
		t.Fatal(err)
	}
	if got == to || head(t, dir) != got {
		t.Fatalf("got %s, to %s, head %s", got, to, head(t, dir))
	}
	run(t, dir, nil, "verify-commit", got)
	if run(
		t,
		dir,
		nil,
		"rev-parse",
		got+"^{tree}",
	) != run(
		t,
		dir,
		nil,
		"rev-parse",
		to+"^{tree}",
	) ||
		run(t, dir, nil, "log", "-1", "--format=%an <%ae>%n%B%x00", got) !=
			run(t, dir, nil, "log", "-1", "--format=%an <%ae>%n%B%x00", to) {
		t.Fatal("the signed commit differs from the one asked for")
	}
}

func TestAdvanceRefusesDuringMerge(t *testing.T) {
	dir := newRepo(t, map[string]string{"a.md": "a\n"})
	from := head(t, dir)
	to := commitOff(t, dir, from, map[string]string{"a.md": "A\n"})
	gitDir := run(t, dir, nil, "rev-parse", "--absolute-git-dir")
	if err := os.WriteFile(filepath.Join(gitDir, "MERGE_HEAD"), []byte(from+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := advance(t, dir, "main", from, to, false); !errors.Is(err, api.ErrLocalBusy) {
		t.Fatalf("err = %v, want ErrLocalBusy", err)
	}
	if head(t, dir) != from {
		t.Fatal("moved during a merge")
	}
}

func TestAdvanceRunsNoHooks(t *testing.T) {
	dir := newRepo(t, map[string]string{"a.md": "a\n"})
	marker := filepath.Join(t.TempDir(), "ran")
	hook := filepath.Join(dir, ".git", "hooks", "post-checkout")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\ntouch '"+marker+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	from := head(t, dir)
	to := commitOff(t, dir, from, map[string]string{"a.md": "A\n"})
	if _, err := advance(t, dir, "main", from, to, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a hook ran")
	}
}

func TestProbe(t *testing.T) {
	needGit(t)
	ctx := context.Background()
	lg := platform.NewLocalGit()

	dir := newRepo(t, map[string]string{"apps/blog/a.md": "a\n"})
	run(t, dir, nil, "config", "commit.gpgsign", "true")
	f, err := lg.Probe(ctx, filepath.Join(dir, "apps", "blog"))
	if err != nil {
		t.Fatal(err)
	}
	real, _ := filepath.EvalSymlinks(dir)
	if gotReal, _ := filepath.EvalSymlinks(f.RepoDir); gotReal != real || f.Root != "apps/blog" ||
		f.Branch != "main" || !reflect.DeepEqual(f.Branches, []string{"main"}) || !f.Signing ||
		f.Name != "User" || f.Email != "user@example.com" || f.Bare || f.Detached || f.Shallow ||
		f.InProgress || len(f.Unsupported) != 0 {
		t.Fatalf("subfolder probe = %+v", f)
	}

	run(t, dir, nil, "checkout", "-q", "--detach")
	if f, err := lg.Probe(ctx, dir); err != nil || !f.Detached || f.Branch != "" {
		t.Fatalf("detached = %+v, %v", f, err)
	}
	run(t, dir, nil, "checkout", "-q", "main")
	gitDir := run(t, dir, nil, "rev-parse", "--absolute-git-dir")
	_ = os.WriteFile(filepath.Join(gitDir, "MERGE_HEAD"), []byte(head(t, dir)+"\n"), 0o644)
	if f, err := lg.Probe(ctx, dir); err != nil || !f.InProgress {
		t.Fatalf("merging = %+v, %v", f, err)
	}

	bare := filepath.Join(t.TempDir(), "bare.git")
	run(t, dir, nil, "clone", "-q", "--bare", dir, bare)
	if f, err := lg.Probe(ctx, bare); err != nil || !f.Bare {
		t.Fatalf("bare = %+v, %v", f, err)
	}

	shallow := filepath.Join(t.TempDir(), "shallow")
	run(t, dir, nil, "clone", "-q", "--depth", "1", "file://"+filepath.ToSlash(dir), shallow)
	if f, err := lg.Probe(ctx, shallow); err != nil || !f.Shallow {
		t.Fatalf("shallow = %+v, %v", f, err)
	}

	sha := filepath.Join(t.TempDir(), "sha256")
	if exec.Command("git", "init", "-q", "--object-format=sha256", sha).Run() == nil {
		if f, err := lg.Probe(ctx, sha); err != nil ||
			!reflect.DeepEqual(f.Unsupported, []string{"extensions.objectformat=sha256"}) {
			t.Fatalf("sha256 = %+v, %v", f, err)
		}
	}

	if _, err := lg.Probe(ctx, t.TempDir()); err == nil {
		t.Fatal("probing a plain folder succeeded")
	}
}

func TestDropRefsUnderGitsLock(t *testing.T) {
	dir := newRepo(t, map[string]string{"a.md": "a\n"})
	h := head(t, dir)
	for _, r := range []string{"refs/pressroom/s1/a", "refs/pressroom/s1/b/c", "refs/pressroom/s2/a"} {
		run(t, dir, nil, "update-ref", r, h)
	}
	run(t, dir, nil, "pack-refs", "--all")
	if err := platform.NewLocalGit().DropRefs(context.Background(), dir, "refs/pressroom/s1/"); err != nil {
		t.Fatal(err)
	}
	got := run(t, dir, nil, "for-each-ref", "--format=%(refname)", "refs/pressroom/")
	if got != "refs/pressroom/s2/a" || run(t, dir, nil, "rev-parse", "main") != h {
		t.Fatalf("refs left: %q", got)
	}
}
