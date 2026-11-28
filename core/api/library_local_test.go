package api

import (
	"context"
	"errors"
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
	s, err := New(
		dir,
		secrets.NewMemory(),
		Options{HTTPClient: srv.Client(), HNBase: srv.URL + "/hn"},
	)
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
	if got, ok := remoteFile(t, url, "saved/"+it.ID+"/item.yml"); !ok ||
		!strings.Contains(got, "article") {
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

func TestUnlinkLibraryKeepsItemsAndGoesDeviceOnly(t *testing.T) {
	s, web := localLibService(t)
	ctx := context.Background()
	it, err := s.SaveItem(ctx, SaveItemInput{URL: web + "/article"})
	if err != nil {
		t.Fatal(err)
	}
	srv := testgit.New(t)
	url := srv.InitBare("library")
	if _, err := s.UnlinkLibrary(ctx); err == nil {
		t.Fatal("unlinking a device-only library succeeded")
	}
	if _, err := s.AttachLibrary(ctx, url, "", ""); err != nil {
		t.Fatal(err)
	}
	st, err := s.UnlinkLibrary(ctx)
	if err != nil {
		t.Fatalf("UnlinkLibrary: %v", err)
	}
	if !st.Set || st.RepoURL != "" || st.AccountID != "" {
		t.Fatalf("status = %+v", st)
	}
	// Still there, still saving, and no longer talking to the host.
	if got, err := s.GetSaved(it.ID); err != nil || got.Copy != CopyFetched || got.CopyText == "" {
		t.Fatalf("GetSaved after unlink = %+v, %v", got, err)
	}
	if _, err := s.SaveItem(ctx, SaveItemInput{URL: web + "/article", Note: "after"}); err != nil {
		t.Fatalf("SaveItem after unlink: %v", err)
	}
	if got, _ := remoteFile(t, url, "saved/"+it.ID+"/item.yml"); strings.Contains(got, "after") {
		t.Fatal("a save after unlinking reached the host")
	}
	// It survives a restart as device-only, and can be attached again.
	again, err := New(s.dataDir, secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if st, _ := again.GetLibrary(); !st.Set || st.RepoURL != "" {
		t.Fatalf("after restart: %+v", st)
	}
	if _, err := again.ListSaved(); err != nil {
		t.Fatalf("ListSaved after restart: %v", err)
	}
}

func TestReaderRepositoryLifecycle(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir, secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if st, _ := s.GetReaderRepo(); st.Set {
		t.Fatalf("a new device has a reader repository: %+v", st)
	}
	if _, err := s.SyncReaderRepo(ctx); !errors.Is(err, ErrNoReaderRepo) {
		t.Fatalf("SyncReaderRepo = %v, want ErrNoReaderRepo", err)
	}
	st, err := s.CreateReaderRepo()
	if err != nil || !st.Set || st.RepoURL != "" {
		t.Fatalf("CreateReaderRepo = %+v, %v", st, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "reader", readerRepoFile)); err != nil {
		t.Fatal(err)
	}
	// It starts with an empty subscriptions file, and is independent of the library.
	if lib, _ := s.GetLibrary(); lib.Set {
		t.Fatal("creating the reader repository set up the library")
	}
	var opml []byte
	if err := s.slotWith(s.readerSlot(), func(lib *library) error {
		rev, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		opml, err = lib.repo.ReadFile(rev, SubscriptionsPath)
		return err
	}); err != nil || !strings.Contains(string(opml), "<opml") {
		t.Fatalf("subscriptions.opml = %q, %v", opml, err)
	}

	srv := testgit.New(t)
	url := srv.InitBare("reader")
	st, err = s.AttachReaderRepo(ctx, url, "", "")
	if err != nil || st.RepoURL != url {
		t.Fatalf("AttachReaderRepo = %+v, %v", st, err)
	}
	if got, ok := remoteFile(t, url, SubscriptionsPath); !ok || !strings.Contains(got, "<opml") {
		t.Fatalf("the subscriptions did not reach the host: %q %v", got, ok)
	}
	again, err := New(dir, secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if st, _ := again.GetReaderRepo(); st.RepoURL != url {
		t.Fatalf("after restart: %+v", st)
	}
	if _, err := again.SyncReaderRepo(ctx); err != nil {
		t.Fatalf("SyncReaderRepo: %v", err)
	}
	if st, err := again.UnlinkReaderRepo(ctx); err != nil || st.RepoURL != "" || !st.Set {
		t.Fatalf("UnlinkReaderRepo = %+v, %v", st, err)
	}
	if err := again.RemoveReaderRepo(); err != nil {
		t.Fatal(err)
	}
	if st, _ := again.GetReaderRepo(); st.Set {
		t.Fatalf("after remove: %+v", st)
	}
	if _, err := os.Stat(filepath.Join(dir, "reader", "repo")); !os.IsNotExist(err) {
		t.Fatalf("the clone remains: %v", err)
	}
}

func TestLibraryWritesStayLocalUntilSync(t *testing.T) {
	s, web := localLibService(t)
	ctx := context.Background()
	gitServer := testgit.New(t)
	url := gitServer.InitBare("library")
	if _, err := s.AttachLibrary(ctx, url, "", ""); err != nil {
		t.Fatal(err)
	}
	before := gitServer.Requests()
	item, err := s.SaveItem(ctx, SaveItemInput{URL: web + "/article", Note: "local"})
	if err != nil {
		t.Fatal(err)
	}
	if got := gitServer.Requests() - before; got != 0 {
		t.Fatalf("saved-item write made %d git requests, want 0", got)
	}
	if _, ok := remoteFile(t, url, "saved"); ok {
		t.Fatal("local write reached host before sync")
	}
	before = gitServer.Requests()
	if _, err := s.SyncLibrary(ctx); err != nil {
		t.Fatal(err)
	}
	if got := gitServer.Requests() - before; got == 0 {
		t.Fatal("SyncLibrary did not contact the host")
	}
	if content, ok := remoteFile(t, url, "saved/"+item.ID+"/item.yml"); !ok ||
		!strings.Contains(content, "article") {
		t.Fatalf("sync did not push the pending saved item: %q %v", content, ok)
	}
}

func TestUnlinkLibraryKeepsPendingLocalWrites(t *testing.T) {
	s, web := localLibService(t)
	ctx := context.Background()
	gitServer := testgit.New(t)
	url := gitServer.InitBare("pending-library")
	if _, err := s.AttachLibrary(ctx, url, "", ""); err != nil {
		t.Fatal(err)
	}
	item, err := s.SaveItem(
		ctx,
		SaveItemInput{URL: web + "/article", Note: "pending before unlink"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.UnlinkLibrary(ctx); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetSaved(item.ID)
	if err != nil || got.Note != "pending before unlink" {
		t.Fatalf("pending item after unlink = %+v, %v", got, err)
	}
	if _, err := s.SaveItem(ctx, SaveItemInput{URL: web + "/article", Note: "after unlink"}); err != nil {
		t.Fatal(err)
	}
	remote, ok := remoteFile(t, url, "saved/"+item.ID+"/item.yml")
	if ok && strings.Contains(remote, "pending before unlink") {
		t.Fatalf("unlink should leave host untouched, got %q", remote)
	}
}

func TestUnlinkLibraryReconcilesPersistedConfigAfterRestart(t *testing.T) {
	s, web := localLibService(t)
	ctx := context.Background()
	gitServer := testgit.New(t)
	url := gitServer.InitBare("unlink-recovery")
	if _, err := s.AttachLibrary(ctx, url, "", ""); err != nil {
		t.Fatal(err)
	}
	item, err := s.SaveItem(ctx, SaveItemInput{URL: web + "/article", Note: "retain me"})
	if err != nil {
		t.Fatal(err)
	}
	s.repoTransitionHook = func(stage string) error {
		if stage == "detach:config" {
			return errors.New("injected interruption after settings save")
		}
		return nil
	}
	if _, err := s.UnlinkLibrary(ctx); err == nil {
		t.Fatal("config interruption was not observed")
	}
	// The settings file already says device-only while the git journal still needs acknowledgement.
	again, err := New(s.dataDir, secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatalf("restart with unacknowledged detach: %v", err)
	}
	status, err := again.GetLibrary()
	if err != nil || status.RepoURL != "" || !status.Set {
		t.Fatalf("recovered status = %+v, %v", status, err)
	}
	if got, err := again.GetSaved(item.ID); err != nil || got.Note != "retain me" {
		t.Fatalf("saved item after recovery = %+v, %v", got, err)
	}
	if _, err := again.SaveItem(ctx, SaveItemInput{URL: web + "/second"}); err != nil {
		t.Fatalf("write after recovery: %v", err)
	}
}
