package library

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Omasiv/app/core/account"
	"github.com/Omasiv/app/core/notes"
	"github.com/Omasiv/app/core/repo"
)

var t0 = time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)

func newLibrary(t testing.TB) (string, *repo.Repo) {
	t.Helper()
	dir := t.TempDir()
	seed := map[string][]byte{"README.md": []byte("# Library\n")}
	sig := repo.Signature{Name: "omasiv", When: t0}
	slot := account.Slot{Name: "library", DataDir: dir}
	if _, err := slot.Create(seed, "Start", sig); err != nil {
		t.Fatal(err)
	}
	r, err := Open(dir, repo.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return dir, r
}

func TestCreateListAndGetANote(t *testing.T) {
	_, r := newLibrary(t)
	n, err := CreateNote(r, NoteCreate{Title: "First", Body: "Hello.\n", Tags: []string{"b", "a"}}, t0)
	if err != nil {
		t.Fatal(err)
	}
	if n.Title != "First" || n.Body != "Hello.\n" || len(n.Tags) != 2 || n.Created.IsZero() {
		t.Fatalf("created note = %+v", n)
	}
	got, err := GetNote(context.Background(), r, n.ID)
	if err != nil || got.Body != n.Body || got.Revision != n.Revision {
		t.Fatalf("get = %+v, %v", got, err)
	}
	list, err := ListNotes(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Notes) != 1 || list.Notes[0].ID != n.ID || len(list.Diagnostics) != 0 {
		t.Fatalf("list = %+v", list)
	}
	blank, err := CreateNote(r, NoteCreate{}, t0)
	if err != nil || blank.Title != untitled {
		t.Fatalf("blank note = %+v, %v", blank, err)
	}
}

func TestUpdateChecksTheRevisionAndSkipsNoChanges(t *testing.T) {
	_, r := newLibrary(t)
	n, err := CreateNote(r, NoteCreate{Title: "Draft", Body: "one\n"}, t0)
	if err != nil {
		t.Fatal(err)
	}
	title := "Final"
	if _, err := UpdateNote(context.Background(), r, n.ID, "stale", notes.Edit{Title: &title}, t0.Add(time.Hour)); !errors.Is(err, ErrNoteStale) {
		t.Fatalf("stale update: err = %v, want ErrNoteStale", err)
	}
	same, err := UpdateNote(context.Background(), r, n.ID, n.Revision, notes.Edit{Title: &n.Title}, t0.Add(time.Hour))
	if err != nil || same.Revision != n.Revision {
		t.Fatalf("no-op update changed the note: %+v, %v", same, err)
	}
	edited, err := UpdateNote(context.Background(), r, n.ID, n.Revision, notes.Edit{Title: &title}, t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if edited.Title != "Final" || edited.Body != "one\n" || edited.Revision == n.Revision {
		t.Fatalf("edited = %+v", edited)
	}
	if !edited.Updated.Equal(t0.Add(time.Hour)) {
		t.Fatalf("updated = %v", edited.Updated)
	}
}

func TestDeleteChecksTheRevision(t *testing.T) {
	_, r := newLibrary(t)
	n, err := CreateNote(r, NoteCreate{Title: "Gone"}, t0)
	if err != nil {
		t.Fatal(err)
	}
	if err := DeleteNote(context.Background(), r, n.ID, "stale", t0); !errors.Is(err, ErrNoteStale) {
		t.Fatalf("stale delete: err = %v, want ErrNoteStale", err)
	}
	if err := DeleteNote(context.Background(), r, n.ID, n.Revision, t0); err != nil {
		t.Fatal(err)
	}
	if _, err := GetNote(context.Background(), r, n.ID); !errors.Is(err, ErrNoteNotFound) {
		t.Fatalf("after delete: err = %v, want ErrNoteNotFound", err)
	}
}

func TestBadFilesAreDiagnosticsAndUnsupportedNotesAreReadOnly(t *testing.T) {
	_, r := newLibrary(t)
	id := strings.Repeat("a", 32)
	junk := map[string][]byte{
		"notes/junk.md": []byte("not a note"),
		"notes/" + strings.Repeat("b", 32) + ".md": []byte("---\nversion: 2\nid: " + strings.Repeat("b", 32) + "\n---\n"),
	}
	head, err := r.Refs(ref)
	if err != nil {
		t.Fatal(err)
	}
	var changes []repo.Change
	for p, c := range junk {
		changes = append(changes, repo.Change{Path: p, Content: c})
	}
	h, err := r.Commit(head[ref], changes, "test", repo.Signature{Name: "t", When: t0})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.SetRef(ref, h); err != nil {
		t.Fatal(err)
	}
	list, err := ListNotes(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Notes) != 0 || len(list.Diagnostics) != 2 {
		t.Fatalf("list = %+v", list)
	}
	ro := strings.Repeat("b", 32)
	if _, err := GetNote(context.Background(), r, ro); !errors.Is(err, ErrNoteReadOnly) {
		t.Fatalf("unsupported version: get err = %v, want ErrNoteReadOnly", err)
	}
	title := "x"
	if _, err := UpdateNote(context.Background(), r, ro, "any", notes.Edit{Title: &title}, t0); !errors.Is(err, ErrNoteReadOnly) {
		t.Fatalf("unsupported version: update err = %v, want ErrNoteReadOnly", err)
	}
	for _, bad := range []string{"", "../x", strings.ToUpper(id), id + "0"} {
		if _, err := GetNote(context.Background(), r, bad); !errors.Is(err, ErrNoteInvalid) {
			t.Fatalf("id %q: err = %v, want ErrNoteInvalid", bad, err)
		}
	}
}

func TestOpenRefusesALibraryThatIsNotSet(t *testing.T) {
	if _, err := Open(t.TempDir(), repo.Options{}); !errors.Is(err, account.ErrNotSet) {
		t.Fatalf("err = %v, want account.ErrNotSet", err)
	}
}
