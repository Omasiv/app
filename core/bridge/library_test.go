package bridge

import (
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

func TestLibraryLifecycleOverTheBridge(t *testing.T) {
	srv := testgit.New(t)
	url := srv.InitBare("library")
	dataDir := t.TempDir()

	var st wire.LibraryStatus
	mustValue(t, LibraryStatus(dataDir), &st)
	if st.Set {
		t.Fatalf("a new device has a library: %+v", st)
	}
	mustValue(t, LibraryCreate(dataDir), &st)
	if !st.Set || st.RepoURL != "" || st.Branch != "main" {
		t.Fatalf("created = %+v", st)
	}
	if r := LibraryCreate(dataDir); r.Code != "alreadyExists" {
		t.Fatalf("second create: code = %q, want alreadyExists", r.Code)
	}
	if r := LibraryRemove(dataDir, false); r.Code != "invalid" {
		t.Fatalf("remove device-only: code = %q, want invalid", r.Code)
	}

	mustValue(t, LibraryAttach(dataDir, url, "acct", "", "", nil), &st)
	if st.RepoURL != url || st.AccountID != "acct" {
		t.Fatalf("attached = %+v", st)
	}
	mustValue(t, LibraryUnlink(dataDir), &st)
	if st.RepoURL != "" {
		t.Fatalf("unlinked = %+v", st)
	}
	if r := LibraryUnlink(dataDir); r.Code != "invalid" {
		t.Fatalf("unlink with no remote: code = %q, want invalid", r.Code)
	}
	if r := LibraryAttach(t.TempDir(), url, "", "", "", nil); r.Code != "notFound" {
		t.Fatalf("attach with no library: code = %q, want notFound", r.Code)
	}
}

func TestLibrarySetFromAnotherDevice(t *testing.T) {
	srv := testgit.New(t)
	url := srv.InitBare("library")
	first := t.TempDir()
	mustValue(t, LibraryCreate(first), &wire.LibraryStatus{})
	mustValue(t, LibraryAttach(first, url, "acct", "", "", nil), &wire.LibraryStatus{})

	second := t.TempDir()
	var st wire.LibraryStatus
	mustValue(t, LibrarySet(second, url, "main", "acct", "", "", nil), &st)
	if !st.Set || st.RepoURL != url || st.Branch != "main" {
		t.Fatalf("set = %+v", st)
	}
	if r := LibrarySet(t.TempDir(), url, "nope", "acct", "", "", nil); r.Code != "notFound" {
		t.Fatalf("missing branch: code = %q, want notFound", r.Code)
	}
	if r := LibraryRemove(second, false); r.Code != "" {
		t.Fatalf("remove linked: code = %q", r.Code)
	}
	mustValue(t, LibraryStatus(second), &st)
	if st.Set {
		t.Fatalf("after remove, still set: %+v", st)
	}
}
