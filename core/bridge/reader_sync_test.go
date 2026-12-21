package bridge

import (
	"fmt"
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

func TestReaderSyncOverTheBridge(t *testing.T) {
	srv := testgit.New(t)
	url := srv.InitBare("reader")
	a, b := t.TempDir(), t.TempDir()
	mustValue(t, ReaderRepoCreate(a), &wire.ReaderRepo{})
	mustValue(t, ReaderRepoAttach(a, url, "acct", "", "", nil), &wire.ReaderRepo{})
	mustValue(t, ReaderRepoSet(b, url, "main", "acct", "", "", nil), &wire.ReaderRepo{})

	if r := ReaderAddFeed(a, "https://a.example/feed.xml", "A", ""); r.Code != "" {
		t.Fatalf("add: %s %s", r.Code, r.Message)
	}
	var st wire.SyncState
	mustValue(t, ReaderSyncStatus(a), &st)
	if st.Pending == 0 {
		t.Fatalf("status shows nothing pending after a subscription: %+v", st)
	}
	mustValue(t, ReaderSync(a, "", "", nil), &st)
	if !st.Synced {
		t.Fatalf("a sync = %+v", st)
	}
	var in wire.SyncIncoming
	if mustValue(t, ReaderSyncIncoming(b, "", ""), &in); !in.Incoming {
		t.Fatal("b does not see a's sync as incoming")
	}
	mustValue(t, ReaderSync(b, "", "", nil), &st)
	if mustValue(t, ReaderSyncIncoming(b, "", ""), &in); in.Incoming {
		t.Fatal("still incoming after b synced")
	}

	// Both devices change the list; the second one to sync is shown the conflict.
	if r := ReaderAddFeed(a, "https://local.example/feed.xml", "L", ""); r.Code != "" {
		t.Fatalf("add: %s %s", r.Code, r.Message)
	}
	if r := ReaderAddFeed(b, "https://remote.example/feed.xml", "R", ""); r.Code != "" {
		t.Fatalf("add: %s %s", r.Code, r.Message)
	}
	mustValue(t, ReaderSync(b, "", "", nil), &st)
	mustValue(t, ReaderSync(a, "", "", nil), &st)
	if st.Synced || len(st.Conflicts) != 1 {
		t.Fatalf("a sync with a conflict = %+v", st)
	}
	c := st.Conflicts[0]
	if r := ReaderSyncResolve(a, "stale", fmt.Sprintf(`[{"path":%q,"side":"local"}]`, c.Path), "", "", nil); r.Code != "stale" {
		t.Fatalf("stale resolve: code = %q, want stale", r.Code)
	}
	if r := ReaderSyncResolve(a, st.Revision, `[{"path":"other.md","side":"local"}]`, "", "", nil); r.Code != "invalid" {
		t.Fatalf("a path not in conflict: code = %q, want invalid", r.Code)
	}
	mustValue(t, ReaderSyncResolve(a, st.Revision, fmt.Sprintf(`[{"path":%q,"side":"remote"}]`, c.Path), "", "", nil), &st)
	if !st.Synced {
		t.Fatalf("resolve = %+v", st)
	}
}
