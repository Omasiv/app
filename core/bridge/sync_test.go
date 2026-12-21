package bridge

import (
	"fmt"
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

func TestLibrarySyncOverTheBridge(t *testing.T) {
	srv := testgit.New(t)
	url := srv.InitBare("library")
	a, b := t.TempDir(), t.TempDir()
	mustValue(t, LibraryCreate(a), &wire.LibraryStatus{})
	mustValue(t, LibraryAttach(a, url, "acct", "", "", nil), &wire.LibraryStatus{})
	mustValue(t, LibrarySet(b, url, "main", "acct", "", "", nil), &wire.LibraryStatus{})

	var n wire.Note
	mustValue(t, NoteCreate(a, "shared", "", ""), &n)
	var st wire.SyncState
	mustValue(t, LibrarySyncStatus(a), &st)
	if st.Pending == 0 {
		t.Fatalf("status shows nothing pending after a create: %+v", st)
	}
	mustValue(t, LibrarySync(a, "", "", nil), &st)
	if !st.Synced {
		t.Fatalf("a sync = %+v", st)
	}
	var in wire.SyncIncoming
	if mustValue(t, LibrarySyncIncoming(b, "", ""), &in); !in.Incoming {
		t.Fatal("b does not see a's sync as incoming")
	}
	if mustValue(t, LibrarySyncIncoming(a, "", ""), &in); in.Incoming {
		t.Fatal("a sees its own sync as incoming")
	}
	mustValue(t, LibrarySync(b, "", "", nil), &st)
	if mustValue(t, LibrarySyncIncoming(b, "", ""), &in); in.Incoming {
		t.Fatal("still incoming after b synced")
	}
	var list wire.NoteList
	mustValue(t, NotesList(b), &list)
	if len(list.Notes) != 1 {
		t.Fatalf("b's notes = %+v", list)
	}

	// Both devices edit the note; the second one to sync is shown the conflict.
	mustValue(t, NoteUpdate(a, n.ID, n.Revision, `{"title":"a-edit"}`), &n)
	var bn wire.Note
	mustValue(t, NoteGet(b, n.ID), &bn)
	mustValue(t, NoteUpdate(b, n.ID, bn.Revision, `{"title":"b-edit"}`), &bn)
	mustValue(t, LibrarySync(b, "", "", nil), &st)
	mustValue(t, LibrarySync(a, "", "", nil), &st)
	if st.Synced || len(st.Conflicts) != 1 {
		t.Fatalf("a sync with a conflict = %+v", st)
	}
	c := st.Conflicts[0]
	if r := LibrarySyncResolve(a, "stale", fmt.Sprintf(`[{"path":%q,"side":"local"}]`, c.Path), "", "", nil); r.Code != "stale" {
		t.Fatalf("stale resolve: code = %q, want stale", r.Code)
	}
	if r := LibrarySyncResolve(a, st.Revision, `[{"path":"notes/x.md","side":"both"}]`, "", "", nil); r.Code != "invalid" {
		t.Fatalf("bad side: code = %q, want invalid", r.Code)
	}
	mustValue(t, LibrarySyncResolve(a, st.Revision, fmt.Sprintf(`[{"path":%q,"side":"local"}]`, c.Path), "", "", nil), &st)
	if !st.Synced {
		t.Fatalf("resolve = %+v", st)
	}
}
