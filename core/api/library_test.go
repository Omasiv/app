package api

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestLibraryUnset(t *testing.T) {
	s := newService(t, t.TempDir())
	st, err := s.GetLibrary()
	if err != nil || st.Set {
		t.Fatalf("GetLibrary = %+v, %v; want unset", st, err)
	}
	if _, err := s.SyncLibrary(context.Background()); !errors.Is(err, ErrNoLibrary) {
		t.Errorf("SyncLibrary err = %v, want ErrNoLibrary", err)
	}
}

func TestSetLibrary(t *testing.T) {
	_, url := seed(t)
	dir := t.TempDir()
	s := newService(t, dir)
	st, err := s.SetLibrary(context.Background(), url, "main", "")
	if err != nil {
		t.Fatal(err)
	}
	if !st.Set || st.RepoURL != url || st.Branch != "main" || st.LastSync.IsZero() {
		t.Errorf("SetLibrary = %+v", st)
	}
	if _, err := os.Stat(filepath.Join(dir, libraryFile)); err != nil {
		t.Errorf("library.json: %v", err)
	}
	again := newService(t, dir)
	st2, err := again.GetLibrary()
	if err != nil || !st2.Set || st2.RepoURL != url {
		t.Errorf("after restart GetLibrary = %+v, %v", st2, err)
	}
	if _, err := again.SyncLibrary(context.Background()); err != nil {
		t.Errorf("SyncLibrary: %v", err)
	}
}

func TestSetLibraryCredentials(t *testing.T) {
	s := newService(t, t.TempDir())
	if _, err := s.SetLibrary(context.Background(), "https://u:p@example.com/r.git", "main", ""); !errors.Is(
		err,
		ErrCredentialsInURL,
	) {
		t.Errorf("err = %v, want ErrCredentialsInURL", err)
	}
}

func TestRemoveLibrary(t *testing.T) {
	_, url := seed(t)
	dir := t.TempDir()
	s := newService(t, dir)
	if _, err := s.SetLibrary(context.Background(), url, "main", ""); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveLibrary(); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{libraryFile, "library"} {
		if _, err := os.Stat(filepath.Join(dir, p)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s still there: %v", p, err)
		}
	}
	if st, _ := s.GetLibrary(); st.Set {
		t.Error("still set")
	}
}

func TestSetLibraryFailureKeepsTheOldOne(t *testing.T) {
	_, url := seed(t)
	s := newService(t, t.TempDir())
	if _, err := s.SetLibrary(context.Background(), url, "main", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetLibrary(context.Background(), url, "no-such-branch", ""); err == nil {
		t.Fatal("want an error for a missing branch")
	}
	st, _ := s.GetLibrary()
	if !st.Set || st.Branch != "main" {
		t.Errorf("library after a failed change = %+v, want the old one", st)
	}
	if _, err := s.SyncLibrary(context.Background()); err != nil {
		t.Errorf("old library no longer works: %v", err)
	}
}
