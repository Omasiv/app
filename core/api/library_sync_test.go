package api

import (
	"errors"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/secrets"
)

func TestLibrarySyncStateRejectsStaleChoices(t *testing.T) {
	s, err := New(t.TempDir(), secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateLibrary(); err != nil {
		t.Fatal(err)
	}
	view, err := s.GetLibrarySyncState()
	if err != nil || view.Revision == "" || view.Conflicts == nil {
		t.Fatalf("state = %+v, %v", view, err)
	}
	if err := s.withLibrary(func(lib *library) error {
		rev, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		_, err = lib.repo.CommitToMain(nil, gitsync.Change{Base: rev, Files: map[string][]byte{"notes/local.md": []byte("local")}, Message: "write", Author: gitsync.Author{Name: "test", Email: "test@example.com"}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ResolveLibraryFiles(view.Revision, nil); !errors.Is(err, gitsync.ErrConflict) {
		t.Fatalf("ResolveLibraryFiles error = %v, want stale conflict", err)
	}
}
