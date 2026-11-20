package api

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/internal/testgit"
	"github.com/webxsid/pressroom/core/secrets"
)

func localLibService(t *testing.T) (*Service, string) {
	t.Helper()
	srv := web(t)
	dir := t.TempDir()
	s, err := New(dir, secrets.NewMemory(), Options{HTTPClient: srv.Client(), HNBase: srv.URL + "/hn"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateLibrary(); err != nil {
		t.Fatal(err)
	}
	return s, srv.URL
}

func TestCreateLibraryIsDeviceOnlyAndSavesWork(t *testing.T) {
	s, web := localLibService(t)
	ctx := context.Background()
	st, _ := s.GetLibrary()
	if !st.Set || st.RepoURL != "" || st.Branch != "main" {
		t.Fatalf("GetLibrary = %+v", st)
	}
	if _, err := s.SyncLibrary(ctx); err != nil {
		t.Fatalf("SyncLibrary on a device-only library: %v", err)
	}
	it, err := s.SaveItem(ctx, SaveItemInput{URL: web + "/article", Note: "kept"})
	if err != nil {
		t.Fatalf("SaveItem: %v", err)
	}
	list, err := s.ListSaved()
	if err != nil || len(list) != 1 || list[0].ID != it.ID {
		t.Fatalf("ListSaved = %+v, %v", list, err)
	}
	// It survives a restart.
	again, err := New(s.dataDir, secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := again.ListSaved(); err != nil || len(got) != 1 {
		t.Fatalf("after restart ListSaved = %+v, %v", got, err)
	}
}

func TestAttachLibrarySendsSavedItemsToAnEmptyRepository(t *testing.T) {
	s, web := localLibService(t)
	ctx := context.Background()
	it, err := s.SaveItem(ctx, SaveItemInput{URL: web + "/article"})
	if err != nil {
		t.Fatal(err)
	}
	srv := testgit.New(t)
	url := srv.InitBare("library")
	st, err := s.AttachLibrary(ctx, url, "", "")
	if err != nil {
		t.Fatalf("AttachLibrary: %v", err)
	}
	if st.RepoURL != url || st.Branch != "main" || st.LastSync.IsZero() {
		t.Fatalf("status = %+v", st)
	}
	if got, ok := remoteFile(t, url, "saved/"+it.ID+"/item.yml"); !ok || !strings.Contains(got, "article") {
		t.Fatalf("the item did not reach the host: %q %v", got, ok)
	}
	if _, err := os.Stat(filepath.Join(s.dataDir, libraryFile)); err != nil {
		t.Fatal(err)
	}
	// A later save goes to the host; restart keeps the connection.
	again, err := New(s.dataDir, secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if st, _ := again.GetLibrary(); st.RepoURL != url {
		t.Fatalf("after restart RepoURL = %q", st.RepoURL)
	}
	if _, err := again.SyncLibrary(ctx); err != nil {
		t.Fatalf("SyncLibrary after attach: %v", err)
	}
	if _, err := s.AttachLibrary(ctx, url, "", ""); err == nil {
		t.Fatal("attaching twice succeeded")
	}
}
