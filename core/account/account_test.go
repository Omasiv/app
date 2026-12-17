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
	if err := s.Remove(); !errors.Is(err, ErrDeviceOnly) {
		t.Fatalf("remove device-only: err = %v, want ErrDeviceOnly", err)
	}
	if _, err := os.Stat(filepath.Join(s.dir(), "HEAD")); err != nil {
		t.Fatalf("a refused remove deleted the copy: %v", err)
	}
	fresh := srv.InitBare("library2")
	if _, err := s.Attach(context.Background(), fresh, "acct", repo.Options{}); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove(); err != nil {
		t.Fatal(err)
	}
	if st, _ := s.Status(); st.Set {
		t.Fatalf("after remove, still set: %+v", st)
	}
	if _, err := os.Stat(s.dir()); !os.IsNotExist(err) {
		t.Fatalf("remove left the folder: %v", err)
	}
}
