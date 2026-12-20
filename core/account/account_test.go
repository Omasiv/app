package account

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
)

var seed = map[string][]byte{"README.md": []byte("# Library\n")}
var sig = repo.Signature{Name: "omasiv", When: time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)}

func readme(t *testing.T, dir string) string {
	t.Helper()
	r, err := repo.OpenLocal(dir, repo.Options{})
	if err != nil {
		t.Fatal(err)
	}
	b, err := r.FetchFile(context.Background(), "refs/heads/main", "README.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCreateMakesADeviceOnlyLibraryAndRefusesASecond(t *testing.T) {
	s := Slot{Name: "library", DataDir: t.TempDir()}
	st, err := s.Create(seed, "Start the library", sig)
	if err != nil {
		t.Fatal(err)
	}
	if !st.Set || st.RepoURL != "" || st.Branch != "main" {
		t.Fatalf("setting = %+v", st)
	}
	if got := readme(t, s.dir()); got != "# Library\n" {
		t.Fatalf("README = %q", got)
	}
	if _, err := s.Create(seed, "again", sig); !errors.Is(err, ErrAlreadySet) {
		t.Fatalf("second create: err = %v, want ErrAlreadySet", err)
	}
}

func TestAttachPushesAndAnotherDeviceCanSetIt(t *testing.T) {
	srv := testgit.New(t)
	url := srv.InitBare("library")
	a := Slot{Name: "library", DataDir: t.TempDir()}
	if _, err := a.Create(seed, "Start the library", sig); err != nil {
		t.Fatal(err)
	}
	st, err := a.Attach(context.Background(), url, "acct", repo.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if st.RepoURL != url || st.AccountID != "acct" {
		t.Fatalf("attached setting = %+v", st)
	}
	if _, err := a.Attach(context.Background(), url, "acct", repo.Options{}); !errors.Is(err, ErrAlreadySet) {
		t.Fatalf("second attach: err = %v, want ErrAlreadySet", err)
	}
	b := Slot{Name: "library", DataDir: t.TempDir()}
	if _, err := b.Set(context.Background(), url, "main", "acct", repo.Options{}); err != nil {
		t.Fatal(err)
	}
	if got := readme(t, b.dir()); got != "# Library\n" {
		t.Fatalf("the other device's README = %q", got)
	}
}

func TestAttachFailureLeavesTheRepositoryDeviceOnly(t *testing.T) {
	s := Slot{Name: "library", DataDir: t.TempDir()}
	if _, err := s.Create(seed, "Start the library", sig); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Attach(context.Background(), "http://127.0.0.1:1/nope.git", "acct", repo.Options{}); err == nil {
		t.Fatal("attach to an unreachable remote succeeded")
	}
	st, err := s.Status()
	if err != nil || st.RepoURL != "" {
		t.Fatalf("after a failed attach: %+v, %v", st, err)
	}
	r, err := repo.OpenLocal(s.dir(), repo.Options{})
	if err != nil || r.HasRemote() {
		t.Fatalf("a failed attach left a remote behind: has remote = %v, %v", r != nil && r.HasRemote(), err)
	}
}

func TestSetRefusesAMissingBranchAndLeavesNothing(t *testing.T) {
	srv := testgit.New(t)
	url := srv.InitBare("library")
	a := Slot{Name: "library", DataDir: t.TempDir()}
	if _, err := a.Create(seed, "Start", sig); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Attach(context.Background(), url, "acct", repo.Options{}); err != nil {
		t.Fatal(err)
	}
	b := Slot{Name: "library", DataDir: t.TempDir()}
	if _, err := b.Set(context.Background(), url, "nope", "acct", repo.Options{}); !errors.Is(err, ErrNoBranch) {
		t.Fatalf("missing branch: err = %v, want ErrNoBranch", err)
	}
	if _, err := os.Stat(b.dir()); !os.IsNotExist(err) {
		t.Fatalf("a refused set left its folder: %v", err)
	}
	if st, _ := b.Status(); st.Set {
		t.Fatalf("a refused set recorded a setting: %+v", st)
	}
}

func TestUnlinkKeepsTheLocalCopyAndRemoveRefusesDeviceOnly(t *testing.T) {
	srv := testgit.New(t)
	url := srv.InitBare("library")
	s := Slot{Name: "library", DataDir: t.TempDir()}
	if _, err := s.Create(seed, "Start", sig); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Attach(context.Background(), url, "acct", repo.Options{}); err != nil {
		t.Fatal(err)
	}
	st, err := s.Unlink()
	if err != nil || st.RepoURL != "" {
		t.Fatalf("unlink: %+v, %v", st, err)
	}
	if got := readme(t, s.dir()); got != "# Library\n" {
		t.Fatalf("after unlink, README = %q", got)
	}
	if _, err := s.Unlink(); !errors.Is(err, ErrNoRemote) {
		t.Fatalf("second unlink: err = %v, want ErrNoRemote", err)
	}
	if err := s.Remove(false); !errors.Is(err, ErrDeviceOnly) {
		t.Fatalf("remove device-only: err = %v, want ErrDeviceOnly", err)
	}
	if _, err := os.Stat(filepath.Join(s.dir(), "HEAD")); err != nil {
		t.Fatalf("a refused remove deleted the copy: %v", err)
	}
	fresh := srv.InitBare("library2")
	if _, err := s.Attach(context.Background(), fresh, "acct", repo.Options{}); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove(false); err != nil {
		t.Fatal(err)
	}
	if st, _ := s.Status(); st.Set {
		t.Fatalf("after remove, still set: %+v", st)
	}
	if _, err := os.Stat(s.dir()); !os.IsNotExist(err) {
		t.Fatalf("remove left the folder: %v", err)
	}
}

// linked is a slot attached to a new repository on srv.
func linked(t *testing.T, srv *testgit.Server, name string) (Slot, string) {
	t.Helper()
	url := srv.InitBare(name)
	s := Slot{Name: "library", DataDir: t.TempDir()}
	if _, err := s.Create(map[string][]byte{"README.md": []byte("# " + name + "\n")}, "Start", sig); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Attach(context.Background(), url, "acct", repo.Options{}); err != nil {
		t.Fatal(err)
	}
	return s, url
}

func TestReplaceTakesTheOtherRepository(t *testing.T) {
	srv := testgit.New(t)
	_, other := linked(t, srv, "other")
	s, _ := linked(t, srv, "first")
	st, err := s.Replace(context.Background(), other, "main", "acct2", repo.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if st.RepoURL != other || st.AccountID != "acct2" || st.LastSync == "" {
		t.Fatalf("replaced setting = %+v", st)
	}
	if got := readme(t, s.dir()); got != "# other\n" {
		t.Fatalf("README = %q", got)
	}
	left, err := filepath.Glob(s.dir() + ".*")
	if err != nil || len(left) != 1 || left[0] != s.settingPath() {
		t.Fatalf("replace left %v, %v", left, err)
	}
}

func TestAFailedReplaceChangesNothing(t *testing.T) {
	srv := testgit.New(t)
	s, url := linked(t, srv, "first")
	_, other := linked(t, srv, "other")
	for name, try := range map[string][2]string{
		"unreachable": {"http://127.0.0.1:1/nope.git", "main"}, "missing branch": {other, "nope"},
	} {
		if _, err := s.Replace(context.Background(), try[0], try[1], "", repo.Options{}); err == nil {
			t.Fatalf("%s: replace succeeded", name)
		}
		if st, err := s.Status(); err != nil || st.RepoURL != url || st.AccountID != "acct" {
			t.Fatalf("%s: setting = %+v, %v", name, st, err)
		}
		if got := readme(t, s.dir()); got != "# first\n" {
			t.Fatalf("%s: README = %q", name, got)
		}
	}
}

func TestReplaceRefusesADeviceOnlyRepository(t *testing.T) {
	srv := testgit.New(t)
	_, other := linked(t, srv, "other")
	s := Slot{Name: "library", DataDir: t.TempDir()}
	if _, err := s.Create(seed, "Start", sig); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Replace(context.Background(), other, "main", "", repo.Options{}); !errors.Is(err, ErrDeviceOnly) {
		t.Fatalf("err = %v, want ErrDeviceOnly", err)
	}
	if got := readme(t, s.dir()); got != "# Library\n" {
		t.Fatalf("README = %q", got)
	}
}

func TestTheOnlyCopyIsRemovedOnlyWhenAgreed(t *testing.T) {
	s := Slot{Name: "library", DataDir: t.TempDir()}
	if _, err := s.Create(seed, "Start", sig); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove(true); err != nil {
		t.Fatal(err)
	}
	if st, err := s.Status(); err != nil || st.Set {
		t.Fatalf("after remove: %+v, %v", st, err)
	}
	if _, err := s.Create(seed, "Start again", sig); err != nil {
		t.Fatal(err)
	}
}

func TestLastSyncFollowsTheRemote(t *testing.T) {
	s, _ := linked(t, testgit.New(t), "first")
	if err := s.MarkSynced(time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if st, _ := s.Status(); st.LastSync != "2026-12-20T09:00:00Z" {
		t.Fatalf("last sync = %q", st.LastSync)
	}
	if st, err := s.Unlink(); err != nil || st.LastSync != "" {
		t.Fatalf("after unlink: %+v, %v", st, err)
	}
	if err := s.MarkSynced(time.Now()); !errors.Is(err, ErrNoRemote) {
		t.Fatalf("mark with no remote: %v", err)
	}
}
