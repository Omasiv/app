package bridge

import (
	"testing"
	"time"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

func TestARepositoryIsReplacedAndItsSyncIsDated(t *testing.T) {
	srv := testgit.New(t)
	first, other := srv.InitBare("first"), srv.InitBare("other")
	otherDevice, dataDir := t.TempDir(), t.TempDir()
	mustValue(t, LibraryCreate(otherDevice), &wire.LibraryStatus{})
	mustValue(t, LibraryAttach(otherDevice, other, "", "", "", nil), &wire.LibraryStatus{})

	var st wire.LibraryStatus
	mustValue(t, LibraryCreate(dataDir), &st)
	if r := LibraryReplace(dataDir, other, "main", "", "", "", nil); r.Code != "invalid" {
		t.Fatalf("replace device-only: code = %q, want invalid", r.Code)
	}
	// The other device's branch is there already.
	if r := LibraryAttach(dataDir, other, "", "", "", nil); r.Code != "stale" {
		t.Fatalf("attach to a repository with the branch: code = %q (%s), want stale", r.Code, r.Message)
	}
	mustValue(t, LibraryAttach(dataDir, first, "", "", "", nil), &st)
	mustValue(t, LibraryReplace(dataDir, other, "main", "acct", "", "", nil), &st)
	if st.RepoURL != other || st.AccountID != "acct" {
		t.Fatalf("replaced = %+v", st)
	}
	if err := librarySlot(dataDir).MarkSynced(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	mustValue(t, LibrarySync(dataDir, "", "", nil), &wire.SyncState{})
	mustValue(t, LibraryStatus(dataDir), &st)
	if st.LastSync == "" || st.LastSync == "2020-01-01T00:00:00Z" {
		t.Fatalf("the sync was not dated: %q", st.LastSync)
	}
}

func TestTheOnlyCopyOfTheReaderIsRemovedWhenAgreed(t *testing.T) {
	dataDir := t.TempDir()
	mustValue(t, ReaderRepoCreate(dataDir), &wire.ReaderRepo{})
	if r := ReaderRepoRemove(dataDir, false); r.Code != "invalid" {
		t.Fatalf("code = %q, want invalid", r.Code)
	}
	if r := ReaderRepoRemove(dataDir, true); r.Code != "" {
		t.Fatalf("code = %q (%s)", r.Code, r.Message)
	}
}
