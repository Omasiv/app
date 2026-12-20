package bridge

import (
	"strings"
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/reader"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

func TestReaderRepoLifecycleOverTheBridge(t *testing.T) {
	srv := testgit.New(t)
	url := srv.InitBare("reader")
	dir := t.TempDir()

	var st wire.ReaderRepo
	mustValue(t, ReaderRepoStatus(dir), &st)
	if st.Set {
		t.Fatalf("a new device has a Reader repository: %+v", st)
	}
	mustValue(t, ReaderRepoCreate(dir), &st)
	if !st.Set || st.RepoURL != "" || st.Branch != "main" {
		t.Fatalf("created = %+v", st)
	}
	if r := ReaderRepoCreate(dir); r.Code != "alreadyExists" {
		t.Fatalf("second create: code = %q, want alreadyExists", r.Code)
	}
	if r := ReaderRepoRemove(dir, false); r.Code != "invalid" {
		t.Fatalf("remove device-only: code = %q, want invalid", r.Code)
	}

	mustValue(t, ReaderRepoAttach(dir, url, "acct", "", "", nil), &st)
	if st.RepoURL != url {
		t.Fatalf("attached = %+v", st)
	}
	// The remote has the subscriptions file, empty but valid.
	clone, err := repo.OpenLocal(readerSlot(dir).Dir(), repo.Options{})
	if err != nil {
		t.Fatal(err)
	}
	opml, err := clone.ReadFile("refs/heads/main", reader.SubscriptionsFile)
	if err != nil || !strings.Contains(string(opml), "<opml") {
		t.Fatalf("subscriptions file = %q, %v", opml, err)
	}

	other := t.TempDir()
	mustValue(t, ReaderRepoSet(other, url, "main", "acct", "", "", nil), &st)
	if !st.Set || st.RepoURL != url {
		t.Fatalf("set = %+v", st)
	}
	if r := ReaderRepoSet(t.TempDir(), url, "nope", "acct", "", "", nil); r.Code != "notFound" {
		t.Fatalf("missing branch: code = %q, want notFound", r.Code)
	}

	mustValue(t, ReaderRepoUnlink(dir), &st)
	if st.RepoURL != "" {
		t.Fatalf("unlinked = %+v", st)
	}
	if r := ReaderRepoRemove(other, false); r.Code != "" {
		t.Fatalf("remove linked: code = %q", r.Code)
	}
	mustValue(t, ReaderRepoStatus(other), &st)
	if st.Set {
		t.Fatalf("after remove, still set: %+v", st)
	}
}
