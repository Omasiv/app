package platform

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"github.com/webxsid/pressroom/core/api"
)

// NewLocalGit is the system git that local sites move their branch with (ADR 0063). When git
// isn't installed every call fails with api.ErrLocalGitMissing.
func NewLocalGit() api.LocalGit {
	path, err := exec.LookPath("git")
	if err != nil {
		return missingGit{}
	}
	return &systemGit{git: path}
}

type missingGit struct{}

func (missingGit) Probe(context.Context, string) (api.LocalFolder, error) {
	return api.LocalFolder{}, api.ErrLocalGitMissing
}

func (missingGit) Advance(context.Context, api.AdvanceRequest) (string, error) {
	return "", api.ErrLocalGitMissing
}

type systemGit struct{ git string }

func nullDevice() string {
	if runtime.GOOS == "windows" {
		return "NUL"
	}
	return "/dev/null"
}

// run runs git in dir with no hooks, no prompts and messages in English (they are parsed).
func (g *systemGit) run(
	ctx context.Context,
	dir string,
	env []string,
	stdin string,
	args ...string,
) (string, error) {
	return g.exec(ctx, dir, env, stdin, false, args...)
}

// exec is run; raw keeps the output exactly as git wrote it.
func (g *systemGit) exec(
	ctx context.Context,
	dir string,
	env []string,
	stdin string,
	raw bool,
	args ...string,
) (string, error) {
	full := append([]string{
		"-C", dir, "-c", "core.hooksPath=" + nullDevice(), "-c", "core.quotePath=false",
	}, args...)
	cmd := exec.CommandContext(ctx, g.git, full...)
	cmd.Env = append(os.Environ(), append([]string{"GIT_TERMINAL_PROMPT=0", "LC_ALL=C"}, env...)...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return out.String(), &gitError{args: args, err: err, stderr: errb.String() + out.String()}
	}
	if raw {
		return out.String(), nil
	}
	return strings.TrimRight(out.String(), "\n"), nil
}

type gitError struct {
	args   []string
	err    error
	stderr string
}

func (e *gitError) Error() string {
	return fmt.Sprintf("git %s: %v: %s", e.args[0], e.err, strings.TrimSpace(e.stderr))
}

func (e *gitError) Unwrap() error { return e.err }

// one runs git and returns its output; a failure (e.g. an unset config key) is "".
func (g *systemGit) one(ctx context.Context, dir string, args ...string) string {
	out, err := g.run(ctx, dir, nil, "", args...)
	if err != nil {
		return ""
	}
	return out
}

// supported extensions.* keys; any other is listed as unsupported.
var supported = []string{"noop", "preciousobjects", "worktreeconfig"}

func (g *systemGit) Probe(ctx context.Context, folder string) (api.LocalFolder, error) {
	bare, err := g.run(ctx, folder, nil, "", "rev-parse", "--is-bare-repository")
	if err != nil {
		return api.LocalFolder{}, fmt.Errorf("%s is not in a git repository: %w", folder, err)
	}
	f := api.LocalFolder{Bare: bare == "true", Branches: []string{}, Unsupported: []string{}}
	gitDir := g.one(ctx, folder, "rev-parse", "--absolute-git-dir")
	f.Shallow = g.one(ctx, folder, "rev-parse", "--is-shallow-repository") == "true"
	if f.Bare {
		f.RepoDir = gitDir
	} else {
		f.RepoDir = g.one(ctx, folder, "rev-parse", "--show-toplevel")
		f.Root = strings.TrimSuffix(g.one(ctx, folder, "rev-parse", "--show-prefix"), "/")
	}
	f.Branch = g.one(ctx, folder, "symbolic-ref", "-q", "--short", "HEAD")
	f.Detached = f.Branch == ""
	f.InProgress = inProgress(gitDir)
	for _, line := range lines(g.one(ctx, folder, "config", "--get-regexp", `^extensions\.`)) {
		k, v, _ := strings.Cut(line, " ")
		if !slices.Contains(supported, strings.TrimPrefix(strings.ToLower(k), "extensions.")) {
			f.Unsupported = append(f.Unsupported, strings.ToLower(k)+"="+strings.ToLower(v))
		}
	}
	f.Signing = g.one(ctx, folder, "config", "--bool", "commit.gpgsign") == "true"
	f.Name = g.one(ctx, folder, "config", "user.name")
	f.Email = g.one(ctx, folder, "config", "user.email")
	f.Branches = append(
		f.Branches,
		lines(g.one(ctx, folder, "for-each-ref", "--format=%(refname:short)", "refs/heads"))...)
	f.Worktrees = g.worktrees(ctx, folder)
	return f, nil
}

func lines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// inProgress: a rebase, merge or cherry-pick has been started and not finished.
func inProgress(gitDir string) bool {
	if gitDir == "" {
		return false
	}
	for _, n := range []string{"rebase-merge", "rebase-apply", "MERGE_HEAD", "CHERRY_PICK_HEAD"} {
		if _, err := os.Stat(filepath.Join(gitDir, n)); err == nil {
			return true
		}
	}
	return false
}

func (g *systemGit) worktrees(ctx context.Context, dir string) []api.LocalWorktree {
	var out []api.LocalWorktree
	for _, line := range lines(g.one(ctx, dir, "worktree", "list", "--porcelain")) {
		switch {
		case strings.HasPrefix(line, "worktree "):
			out = append(out, api.LocalWorktree{Dir: strings.TrimPrefix(line, "worktree ")})
		case strings.HasPrefix(line, "branch ") && len(out) > 0:
			out[len(out)-1].Branch = strings.TrimPrefix(
				strings.TrimPrefix(line, "branch "),
				"refs/heads/",
			)
		}
	}
	return out
}

func samePath(a, b string) bool {
	ra, err1 := filepath.EvalSymlinks(a)
	rb, err2 := filepath.EvalSymlinks(b)
	if err1 != nil || err2 != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	return ra == rb
}

func (g *systemGit) Advance(ctx context.Context, req api.AdvanceRequest) (string, error) {
	to := req.To
	if req.Sign {
		signed, err := g.sign(ctx, req.RepoDir, to)
		if err != nil {
			return "", err
		}
		to = signed
	}
	top := g.one(ctx, req.RepoDir, "rev-parse", "--show-toplevel")
	for _, wt := range g.worktrees(ctx, req.RepoDir) {
		if wt.Branch != req.Branch {
			continue
		}
		if !samePath(wt.Dir, top) {
			return "", &api.LocalBranchElsewhereError{Branch: req.Branch, Worktree: wt.Dir}
		}
		return to, g.resetKeep(ctx, req, to)
	}
	if _, err := g.run(ctx, req.RepoDir, nil, "", "update-ref",
		"refs/heads/"+req.Branch, to, req.From); err != nil {
		return "", fmt.Errorf("%w: %w", api.ErrLocalBranchMoved, err)
	}
	return to, nil
}

// resetKeep moves the checked-out branch and the folder with it; git refuses when a file the
// move changes has uncommitted changes, and keeps every other uncommitted change.
func (g *systemGit) resetKeep(ctx context.Context, req api.AdvanceRequest, to string) error {
	if inProgress(g.one(ctx, req.RepoDir, "rev-parse", "--absolute-git-dir")) {
		return api.ErrLocalBusy
	}
	if g.one(ctx, req.RepoDir, "symbolic-ref", "-q", "HEAD") != "refs/heads/"+req.Branch ||
		g.one(ctx, req.RepoDir, "rev-parse", "HEAD") != req.From {
		return api.ErrLocalBranchMoved
	}
	_, err := g.run(ctx, req.RepoDir, nil, "", "reset", "-q", "--keep", to)
	var ge *gitError
	if err != nil && errors.As(err, &ge) {
		if paths := dirtyPaths(ge.stderr); len(paths) > 0 {
			return &api.LocalDirtyError{Paths: paths}
		}
	}
	return err
}

var (
	quotedPath   = regexp.MustCompile(`(?m)^error: (?:Entry|Untracked working tree file) '(.+?)' `)
	indentedPath = regexp.MustCompile(`(?m)^\t(.+)$`)
)

// dirtyPaths reads the files git names when reset --keep refuses.
func dirtyPaths(msg string) []string {
	var out []string
	for _, m := range quotedPath.FindAllStringSubmatch(msg, -1) {
		out = append(out, m[1])
	}
	for _, m := range indentedPath.FindAllStringSubmatch(msg, -1) {
		out = append(out, strings.TrimSpace(m[1]))
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// sign makes a signed copy of commit to (same tree, parents, author, committer and message)
// with the user's own signing setup.
func (g *systemGit) sign(ctx context.Context, dir, to string) (string, error) {
	body, err := g.exec(ctx, dir, nil, "", true, "cat-file", "commit", to)
	if err != nil {
		return "", err
	}
	_, msg, _ := strings.Cut(body, "\n\n")
	info, err := g.run(ctx, dir, nil, "", "log", "-1", "--date=raw",
		"--format=%T%x00%P%x00%an%x00%ae%x00%ad%x00%cn%x00%ce%x00%cd", to)
	if err != nil {
		return "", err
	}
	p := strings.Split(info, "\x00")
	if len(p) != 8 {
		return "", fmt.Errorf("git log %s: unexpected output", to)
	}
	args := []string{"commit-tree", "-S", p[0]}
	for _, parent := range strings.Fields(p[1]) {
		args = append(args, "-p", parent)
	}
	env := []string{
		"GIT_AUTHOR_NAME=" + p[2], "GIT_AUTHOR_EMAIL=" + p[3], "GIT_AUTHOR_DATE=" + p[4],
		"GIT_COMMITTER_NAME=" + p[5], "GIT_COMMITTER_EMAIL=" + p[6], "GIT_COMMITTER_DATE=" + p[7],
	}
	if msg == "" {
		msg = "\n"
	}
	out, err := g.run(ctx, dir, env, msg, args...)
	if err != nil {
		return "", fmt.Errorf("sign the commit: %w", err)
	}
	return out, nil
}

// DropRefs deletes every ref under prefix in one update-ref --stdin transaction, so git takes
// its own locks (packed-refs included).
func (g *systemGit) DropRefs(ctx context.Context, repoDir, prefix string) error {
	names := lines(g.one(ctx, repoDir, "for-each-ref", "--format=%(refname)", prefix))
	if len(names) == 0 {
		return nil
	}
	var in strings.Builder
	in.WriteString("start\n")
	for _, n := range names {
		in.WriteString("delete " + n + "\n")
	}
	in.WriteString("prepare\ncommit\n")
	_, err := g.run(ctx, repoDir, nil, in.String(), "update-ref", "--stdin")
	return err
}

func (missingGit) DropRefs(context.Context, string, string) error { return api.ErrLocalGitMissing }
