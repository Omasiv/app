package bridge

import (
	"errors"
	"fmt"
	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/wire"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/platform"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/site"
)

// Each code string is part of the bridge contract (ADR 0010): the shells switch on them.
func TestCodeStrings(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"auth", &repo.Error{Code: repo.CodeAuth}, "auth"},
		{"repoNotFound", &repo.Error{Code: repo.CodeRepoNotFound}, "repoNotFound"},
		{"stale", &repo.Error{Code: repo.CodeStale}, "stale"},
		{"rejected", &repo.Error{Code: repo.CodeRejected}, "rejected"},
		{"notFound", &repo.Error{Code: repo.CodeNotFound}, "notFound"},
		{"blobNotLocal", &repo.Error{Code: repo.CodeBlobNotLocal}, "blobNotLocal"},
		{"network", &repo.Error{Code: repo.CodeNetwork}, "network"},
		{"invalid", &repo.Error{Code: repo.CodeInvalid}, "invalid"},
		{"conflict", &site.Conflict{Draft: "posts/a"}, "conflict"},
		{"syncConflict", &site.SyncConflict{}, "syncConflict"},
		{"noDraft", site.ErrNoDraft, "noDraft"},
		{"noPublishBranch", site.ErrNoPublishBranch, "noPublishBranch"},
		{"unknown", errors.New("boom"), "unknown"},
	}
	for _, tc := range cases {
		if got := failureReply(tc.err).Code; got != tc.want {
			t.Errorf("%s: Code = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestSuccessReplyHasNoCode(t *testing.T) {
	if r := failureReply(nil); r.Code != "" || r.Message != "" {
		t.Fatalf("nil error gave %+v", r)
	}
}

func TestRepoErrorCarriesPathAndRef(t *testing.T) {
	r := failureReply(&repo.Error{Code: repo.CodeStale, Ref: "refs/heads/x", Path: "posts/a.md",
		Err: errors.New("moved")})
	if r.Path != "posts/a.md" || r.Ref != "refs/heads/x" || r.Message == "" {
		t.Fatalf("reply = %+v", r)
	}
}

func TestConflictDetailCarriesBothVersions(t *testing.T) {
	r := failureReply(&site.Conflict{Draft: "posts/a", Paths: []site.PathConflict{
		{Path: "posts/a.md", Mine: []byte("A"), MineExists: true, Theirs: []byte("B"), TheirsExists: true, Token: "a:b"},
		{Path: "about.md", Mine: []byte("x"), MineExists: true},
	}})
	if r.Draft != "posts/a" {
		t.Fatalf("Draft = %q", r.Draft)
	}
	want := `{"paths":[{"path":"posts/a.md","mine":{"exists":true,"binary":false,"size":1,"text":"A","truncated":false},"theirs":{"exists":true,"binary":false,"size":1,"text":"B","truncated":false},"token":"a:b"},{"path":"about.md","mine":{"exists":true,"binary":false,"size":1,"text":"x","truncated":false},"theirs":{"exists":false,"binary":false,"size":0,"text":"","truncated":false},"token":""}]}`
	if r.DetailJSON != want {
		t.Fatalf("DetailJSON = %s, want %s", r.DetailJSON, want)
	}
}

func TestSyncConflictDetailListsDrafts(t *testing.T) {
	r := failureReply(&site.SyncConflict{Drafts: []site.Conflict{
		{Draft: "posts/a", Paths: []site.PathConflict{{Path: "posts/a.md", Mine: []byte("A"), MineExists: true}}},
	}})
	want := `{"drafts":[{"draft":"posts/a","paths":[{"path":"posts/a.md","mine":{"exists":true,"binary":false,"size":1,"text":"A","truncated":false},"theirs":{"exists":false,"binary":false,"size":0,"text":"","truncated":false},"token":""}]}]}`
	if r.DetailJSON != want {
		t.Fatalf("DetailJSON = %s, want %s", r.DetailJSON, want)
	}
}

// recorder is a shell callback for the tests.
type recorder struct {
	mu  sync.Mutex
	got []string
}

func (r *recorder) OnEvent(op, phase string, done, total int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.got = append(r.got, fmt.Sprintf("%s/%s/%d/%d", op, phase, done, total))
}

func TestEventCallbackGetsBasicTypes(t *testing.T) {
	rec := &recorder{}
	sink := eventSink(rec)
	sink.OnEvent(platform.Event{Operation: "clone", Phase: "Receiving objects", Done: 3, Total: 10})
	if len(rec.got) != 1 || rec.got[0] != "clone/Receiving objects/3/10" {
		t.Fatalf("callback got %v", rec.got)
	}
	if eventSink(nil) != nil {
		t.Fatal("a nil callback should give a nil sink")
	}
}

func gitCLI(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir,
		"-c", "user.name=Test", "-c", "user.email=test@example.invalid"}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func seed(t *testing.T, srv *testgit.Server, name string) string {
	t.Helper()
	url := srv.InitBare(name)
	src := t.TempDir()
	gitCLI(t, src, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(src, "omasiv.yml"), []byte("name: Site\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCLI(t, src, "add", "-A")
	gitCLI(t, src, "commit", "-q", "-m", "seed")
	gitCLI(t, src, "push", "-q", url, "main")
	return url
}

func TestCloneReportsEventsAndSuccess(t *testing.T) {
	srv := testgit.New(t)
	url := seed(t, srv, "site")
	rec := &recorder{}
	dir := filepath.Join(t.TempDir(), "clone.git")

	r := Clone(url, dir, "", "", rec)
	if r.Code != "" || r.Value != dir {
		t.Fatalf("Clone = %+v", r)
	}
	if len(rec.got) < 2 || rec.got[0] != "clone/started/0/0" {
		t.Fatalf("events = %v", rec.got)
	}
}

func TestCloneRefusedCredentialIsAuthCode(t *testing.T) {
	srv := testgit.New(t)
	url := seed(t, srv, "site")
	srv.RequireAuth("user", "right")

	r := Clone(url, filepath.Join(t.TempDir(), "c.git"), "user", "wrong", nil)
	if r.Code != "auth" {
		t.Fatalf("Clone with a wrong token: Code = %q (%s), want auth", r.Code, r.Message)
	}
	r = Clone(url, filepath.Join(t.TempDir(), "d.git"), "user", "right", nil)
	if r.Code != "" {
		t.Fatalf("Clone with the right token: %+v", r)
	}
}

func TestFetchOnMissingCloneIsNotFound(t *testing.T) {
	r := Fetch(filepath.Join(t.TempDir(), "nothing.git"), "", "", nil)
	if r.Code == "" {
		t.Fatal("Fetch on a missing clone succeeded")
	}
}

// The write codes are part of the contract too (ADR 0044).
func TestWriteCodeStrings(t *testing.T) {
	conflict := &content.ConflictError{Kind: content.ConflictStale, Path: "content/posts/a.md"}
	r := failureReply(conflict)
	if r.Code != wire.CodeEntryConflict || r.Path != "content/posts/a.md" || r.DetailJSON != `{"kind":"stale"}` {
		t.Fatalf("conflict reply = %+v", r)
	}
	if got := failureReply(content.ErrReadOnly).Code; got != wire.CodeReadOnly {
		t.Fatalf("read-only code = %q", got)
	}
}
