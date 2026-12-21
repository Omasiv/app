package library

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/account"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/notes"
	"github.com/Omasiv/app/core/repo"
)

var sig = repo.Signature{Name: "omasiv", When: t0}

// twoDevices makes a library on device A, attaches it to a bare remote, and sets it up on device B.
func twoDevices(t *testing.T) (a, b *repo.Repo) {
	t.Helper()
	srv := testgit.New(t)
	url := srv.InitBare("library")
	ctx := context.Background()
	dirA, dirB := t.TempDir(), t.TempDir()
	slotFor := func(dir string) account.Slot { return account.Slot{Name: "library", DataDir: dir} }
	if _, err := slotFor(dirA).Create(map[string][]byte{"README.md": []byte("# Library\n")}, "Start", sig); err != nil {
		t.Fatal(err)
	}
	if _, err := slotFor(dirA).Attach(ctx, url, "acct", repo.Options{}); err != nil {
		t.Fatal(err)
	}
	if _, err := slotFor(dirB).Set(ctx, url, "main", "acct", repo.Options{}); err != nil {
		t.Fatal(err)
	}
	a, err := Open(dirA, repo.Options{})
	if err != nil {
		t.Fatal(err)
	}
	b, err = Open(dirB, repo.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return a, b
}

func mustSync(t *testing.T, r *repo.Repo) Result {
	t.Helper()
	res, err := Sync(context.Background(), r, t0)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestSyncCarriesNotesBetweenDevices(t *testing.T) {
	a, b := twoDevices(t)
	if _, err := CreateNote(a, NoteCreate{Title: "from a"}, t0); err != nil {
		t.Fatal(err)
	}
	if res := mustSync(t, a); !res.Synced || res.Pending != 0 {
		t.Fatalf("a sync = %+v", res)
	}
	if res := mustSync(t, b); !res.Synced {
		t.Fatalf("b sync = %+v", res)
	}
	list, _ := ListNotes(context.Background(), b)
	if len(list.Notes) != 1 || list.Notes[0].Title != "from a" {
		t.Fatalf("b has %+v", list.Notes)
	}
	if _, err := CreateNote(b, NoteCreate{Title: "from b"}, t0); err != nil {
		t.Fatal(err)
	}
	mustSync(t, b)
	mustSync(t, a)
	list, _ = ListNotes(context.Background(), a)
	if len(list.Notes) != 2 {
		t.Fatalf("a has %d notes, want 2", len(list.Notes))
	}
}

func TestNonOverlappingChangesMerge(t *testing.T) {
	a, b := twoDevices(t)
	mustSync(t, b)
	if _, err := CreateNote(a, NoteCreate{Title: "a local"}, t0); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateNote(b, NoteCreate{Title: "b pushed"}, t0); err != nil {
		t.Fatal(err)
	}
	mustSync(t, b)
	if res := mustSync(t, a); !res.Synced {
		t.Fatalf("a's changes did not merge: %+v", res)
	}
	list, _ := ListNotes(context.Background(), a)
	if len(list.Notes) != 2 {
		t.Fatalf("after the merge a has %d notes, want 2", len(list.Notes))
	}
	mustSync(t, b)
	list, _ = ListNotes(context.Background(), b)
	if len(list.Notes) != 2 {
		t.Fatalf("b has %d notes after the merge, want 2", len(list.Notes))
	}
}

func TestConflictPushesNothingAndResolveSendsTheChosenSide(t *testing.T) {
	a, b := twoDevices(t)
	n, err := CreateNote(a, NoteCreate{Title: "shared"}, t0)
	if err != nil {
		t.Fatal(err)
	}
	mustSync(t, a)
	mustSync(t, b)

	localTitle, remoteTitle := "a-edit", "b-edit"
	if _, err := UpdateNote(context.Background(), a, n.ID, n.Revision, notes.Edit{Title: &localTitle}, t0); err != nil {
		t.Fatal(err)
	}
	bn, _ := GetNote(context.Background(), b, n.ID)
	if _, err := UpdateNote(context.Background(), b, n.ID, bn.Revision, notes.Edit{Title: &remoteTitle}, t0); err != nil {
		t.Fatal(err)
	}
	mustSync(t, b)

	res := mustSync(t, a)
	if res.Synced || len(res.Conflicts) != 1 || res.Pending != 1 {
		t.Fatalf("a sync = %+v, want one conflict and nothing pushed", res)
	}
	c := res.Conflicts[0]
	if c.Path != "notes/"+n.ID+".md" || !strings.Contains(c.Local, "a-edit") || !strings.Contains(c.Remote, "b-edit") {
		t.Fatalf("conflict = %+v", c)
	}
	if got, _ := GetNote(context.Background(), a, n.ID); got.Title != "a-edit" {
		t.Fatalf("the local edit was lost before resolving: %+v", got)
	}

	if _, err := Resolve(context.Background(), a, "stale", []Choice{{Path: c.Path, Side: SideLocal}}, t0); !errors.Is(err, ErrSyncStale) {
		t.Fatalf("stale resolve: err = %v, want ErrSyncStale", err)
	}
	if _, err := Resolve(context.Background(), a, res.Revision, []Choice{{Path: c.Path, Side: "both"}}, t0); !errors.Is(err, ErrSyncChoice) {
		t.Fatalf("bad side: err = %v, want ErrSyncChoice", err)
	}
	if _, err := Resolve(context.Background(), a, res.Revision, []Choice{{Path: "notes/none.md", Side: SideLocal}}, t0); !errors.Is(err, ErrSyncChoice) {
		t.Fatalf("a path not in conflict: err = %v, want ErrSyncChoice", err)
	}
	done, err := Resolve(context.Background(), a, res.Revision, []Choice{{Path: c.Path, Side: SideLocal}}, t0)
	if err != nil || !done.Synced {
		t.Fatalf("resolve = %+v, %v", done, err)
	}
	mustSync(t, b)
	if got, _ := GetNote(context.Background(), b, n.ID); got.Title != "a-edit" {
		t.Fatalf("b did not get the chosen side: %+v", got)
	}
}

func TestDeletedHereEditedThereIsAConflictResolvedToTheRemote(t *testing.T) {
	a, b := twoDevices(t)
	n, err := CreateNote(a, NoteCreate{Title: "kept"}, t0)
	if err != nil {
		t.Fatal(err)
	}
	mustSync(t, a)
	mustSync(t, b)
	if err := DeleteNote(context.Background(), a, n.ID, n.Revision, t0); err != nil {
		t.Fatal(err)
	}
	bn, _ := GetNote(context.Background(), b, n.ID)
	title := "edited there"
	if _, err := UpdateNote(context.Background(), b, n.ID, bn.Revision, notes.Edit{Title: &title}, t0); err != nil {
		t.Fatal(err)
	}
	mustSync(t, b)
	res := mustSync(t, a)
	if len(res.Conflicts) != 1 || !res.Conflicts[0].LocalDeleted || res.Conflicts[0].RemoteDeleted {
		t.Fatalf("conflict = %+v", res.Conflicts)
	}
	if _, err := Resolve(context.Background(), a, res.Revision, []Choice{{Path: res.Conflicts[0].Path, Side: SideRemote}}, t0); err != nil {
		t.Fatal(err)
	}
	if got, err := GetNote(context.Background(), a, n.ID); err != nil || got.Title != "edited there" {
		t.Fatalf("after keeping the remote: %+v, %v", got, err)
	}
}

func TestSyncNeedsARemote(t *testing.T) {
	dir := t.TempDir()
	slot := account.Slot{Name: "library", DataDir: dir}
	if _, err := slot.Create(map[string][]byte{"README.md": []byte("x")}, "Start", sig); err != nil {
		t.Fatal(err)
	}
	r, err := Open(dir, repo.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Sync(context.Background(), r, t0); !errors.Is(err, account.ErrNoRemote) {
		t.Fatalf("device-only sync: err = %v, want ErrNoRemote", err)
	}
	pending, err := Status(r)
	if err != nil || pending != 1 {
		t.Fatalf("device-only pending = %d, %v; want the one README", pending, err)
	}
}

func TestIncomingSeesTheOtherDevicesChangesWithoutFetching(t *testing.T) {
	a, b := twoDevices(t)
	ctx := context.Background()
	if in, err := Incoming(ctx, b); err != nil || in {
		t.Fatalf("before any change: incoming = %v, %v", in, err)
	}
	if _, err := CreateNote(a, NoteCreate{Title: "from a"}, t0); err != nil {
		t.Fatal(err)
	}
	if in, _ := Incoming(ctx, b); in {
		t.Fatal("a change not yet sent is incoming")
	}
	mustSync(t, a)
	if in, _ := Incoming(ctx, a); in {
		t.Fatal("the sender sees its own push as incoming")
	}
	if in, err := Incoming(ctx, b); err != nil || !in {
		t.Fatalf("after a's sync: incoming = %v, %v", in, err)
	}
	if list, _ := ListNotes(ctx, b); len(list.Notes) != 0 {
		t.Fatal("checking fetched the note")
	}
	mustSync(t, b)
	if in, _ := Incoming(ctx, b); in {
		t.Fatal("still incoming after b synced")
	}
}
