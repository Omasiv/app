package api

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/secrets"
)

func noteService(t *testing.T) (*Service, func(time.Time)) {
	t.Helper()
	now := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	s, err := New(t.TempDir(), secrets.NewMemory(), Options{Now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateLibrary(); err != nil {
		t.Fatal(err)
	}
	return s, func(t time.Time) { now = t }
}

func TestNotesCRUDLocal(t *testing.T) {
	s, setNow := noteService(t)
	created, err := s.CreateNote(NoteCreate{Body: "body", Tags: []string{" Go ", "go"}})
	if err != nil {
		t.Fatal(err)
	}
	if created.Title != "Untitled note" || len(created.Tags) != 1 || created.Tags[0] != "Go" ||
		created.Revision == "" {
		t.Fatalf("created = %+v", created)
	}
	got, err := s.GetNote(created.ID)
	if err != nil || got.Body != "body" {
		t.Fatalf("GetNote = %+v, %v", got, err)
	}
	setNow(time.Date(2026, 11, 27, 11, 0, 0, 0, time.UTC))
	title, body := "Renamed", "new body"
	updated, err := s.UpdateNote(created.ID, created.Revision, NoteEdit{Title: &title, Body: &body})
	if err != nil {
		t.Fatal(err)
	}
	if updated.ID != created.ID || updated.Revision == created.Revision || updated.Title != title ||
		updated.Body != body {
		t.Fatalf("updated = %+v", updated)
	}
	if _, err := s.UpdateNote(created.ID, created.Revision, NoteEdit{Body: &body}); !errors.Is(
		err,
		ErrNoteStale,
	) {
		t.Fatalf("stale update = %v", err)
	}
	if err := s.DeleteNote(created.ID, created.Revision); !errors.Is(err, ErrNoteStale) {
		t.Fatalf("stale delete = %v", err)
	}
	list, err := s.ListNotes()
	if err != nil || len(list.Notes) != 1 || len(list.Diagnostics) != 0 {
		t.Fatalf("ListNotes = %+v, %v", list, err)
	}
	if err := s.DeleteNote(created.ID, updated.Revision); err != nil {
		t.Fatal(err)
	}
	list, err = s.ListNotes()
	if err != nil || list.Notes == nil || list.Diagnostics == nil || len(list.Notes) != 0 {
		t.Fatalf("empty ListNotes = %+v, %v", list, err)
	}
}

func TestNotesRevisionIsolation(t *testing.T) {
	s, _ := noteService(t)
	a, err := s.CreateNote(NoteCreate{Title: "A", Body: "one"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.CreateNote(NoteCreate{Title: "B", Body: "two"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.withLibrary(func(lib *library) error {
		rev, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		_, err = lib.repo.CommitToMain(context.Background(), gitsync.Change{Base: rev, Files: map[string][]byte{"unrelated.txt": []byte("other")}, Message: "unrelated", Author: gitsync.Author{Name: "test", Email: "test@example.com"}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	body := "updated"
	if _, err := s.UpdateNote(a.ID, a.Revision, NoteEdit{Body: &body}); err != nil {
		t.Fatalf("unrelated commit invalidated revision: %v", err)
	}
	if _, err := s.UpdateNote(b.ID, b.Revision, NoteEdit{Body: &body}); err != nil {
		t.Fatalf("another note invalidated revision: %v", err)
	}
}

func TestNotesMalformedDiagnostics(t *testing.T) {
	s, _ := noteService(t)
	healthy, err := s.CreateNote(NoteCreate{Title: "healthy"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.withLibrary(func(lib *library) error {
		rev, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		files := map[string][]byte{
			"notes/bad.md": []byte("---\nversion: 1\nthis: [broken\n---\nbody"),
			"notes/0123456789abcdef0123456789abcdef.md": []byte("---\nversion: 2\nid: 0123456789abcdef0123456789abcdef\ntitle: old\ntags: []\ncreated: 2026-11-27T10:00:00Z\nupdated: 2026-11-27T10:00:00Z\n---\nbody\n"),
		}
		_, err = lib.repo.CommitToMain(context.Background(), gitsync.Change{Base: rev, Files: files, Message: "malformed fixtures", Author: gitsync.Author{Name: "test", Email: "test@example.com"}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	list, err := s.ListNotes()
	if err != nil || len(list.Notes) != 1 || list.Notes[0].ID != healthy.ID ||
		len(list.Diagnostics) != 2 {
		t.Fatalf("ListNotes = %+v, %v", list, err)
	}
	if _, err := s.GetNote("0123456789abcdef0123456789abcdef"); !errors.Is(err, ErrNoteReadOnly) {
		t.Fatalf("GetNote unsupported = %v", err)
	}
	if _, err := s.UpdateNote("0123456789abcdef0123456789abcdef", "anything", NoteEdit{}); !errors.Is(
		err,
		ErrNoteReadOnly,
	) {
		t.Fatalf("UpdateNote unsupported = %v", err)
	}
	if err := s.DeleteNote("0123456789abcdef0123456789abcdef", "anything"); !errors.Is(
		err,
		ErrNoteReadOnly,
	) {
		t.Fatalf("DeleteNote unsupported = %v", err)
	}
}

func TestNotesListOrderAndStablePath(t *testing.T) {
	s, setNow := noteService(t)
	at := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	setNow(at)
	first, err := s.CreateNote(NoteCreate{Title: "First"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.CreateNote(NoteCreate{Title: "Second"})
	if err != nil {
		t.Fatal(err)
	}
	list, err := s.ListNotes()
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Notes) != 2 || list.Notes[0].ID > list.Notes[1].ID {
		t.Fatalf("equal-time order = %+v", list.Notes)
	}
	newTitle := "Renamed without moving"
	updated, err := s.UpdateNote(first.ID, first.Revision, NoteEdit{Title: &newTitle})
	if err != nil {
		t.Fatal(err)
	}
	if updated.ID != first.ID {
		t.Fatalf("title change altered path identity: %s -> %s", first.ID, updated.ID)
	}
	if _, err := s.GetNote(second.ID); err != nil {
		t.Fatalf("second stable path missing: %v", err)
	}
}
