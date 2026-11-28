package api

import (
	"context"
	"errors"
	"testing"

	"github.com/webxsid/pressroom/core/internal/testgit"
	"github.com/webxsid/pressroom/core/secrets"
)

func integrationLibrary(t *testing.T, dir string, url string) *Service {
	t.Helper()
	s, err := New(dir, secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	status, err := s.GetLibrary()
	if err != nil {
		t.Fatal(err)
	}
	if !status.Set {
		if _, err := s.CreateLibrary(); err != nil {
			t.Fatal(err)
		}
	}
	if url != "" && status.RepoURL != url {
		if _, err := s.AttachLibrary(context.Background(), url, "", ""); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func TestNotesAndExtractionSurviveServiceRestart(t *testing.T) {
	dir := t.TempDir()
	s := integrationLibrary(t, dir, "")
	created, err := s.CreateNote(NoteCreate{Title: "Restarted note", Body: "durable body"})
	if err != nil {
		t.Fatal(err)
	}
	pad, err := s.GetScratchpad()
	if err != nil {
		t.Fatal(err)
	}
	input := ScratchpadExtract{
		ExpectedRevision: pad.Revision,
		Body:             "keep exact selection",
		SelectedText:     "exact",
		Title:            "Extracted",
		OperationID:      "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		Start:            5,
		End:              10,
	}
	first, err := s.ExtractScratchpad(input)
	if err != nil {
		t.Fatal(err)
	}

	restarted := integrationLibrary(t, dir, "")
	got, err := restarted.GetNote(created.ID)
	if err != nil || got.Body != "durable body" {
		t.Fatalf("note after restart = %+v, %v", got, err)
	}
	retry, err := restarted.ExtractScratchpad(input)
	if err != nil || retry.Note.ID != first.Note.ID ||
		retry.Scratchpad.Revision != first.Scratchpad.Revision {
		t.Fatalf("extraction retry after restart = %+v, %v; first=%+v", retry, err, first)
	}
	if err := restarted.DeleteNote(first.Note.ID, first.Note.Revision); err != nil {
		t.Fatal(err)
	}
	afterDelete := integrationLibrary(t, dir, "")
	if _, err := afterDelete.ExtractScratchpad(input); !errors.Is(
		err,
		ErrExtractionOperationConflict,
	) {
		t.Fatalf("retry after deleting extracted note = %v", err)
	}
}

func TestTwoClientsSyncUnrelatedNotesAndResolveSameNoteConflict(t *testing.T) {
	ctx := context.Background()
	server := testgit.New(t)
	url := server.InitBare("notes-sync")
	clientA := integrationLibrary(t, t.TempDir(), url)
	noteA, err := clientA.CreateNote(NoteCreate{Title: "A", Body: "A0"})
	if err != nil {
		t.Fatal(err)
	}
	noteB, err := clientA.CreateNote(NoteCreate{Title: "B", Body: "B0"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := clientA.SyncLibrary(ctx); err != nil {
		t.Fatal(err)
	}
	clientB := integrationLibrary(t, t.TempDir(), url)
	aOnB, err := clientB.GetNote(noteA.ID)
	if err != nil {
		t.Fatal(err)
	}
	bOnB, err := clientB.GetNote(noteB.ID)
	if err != nil {
		t.Fatal(err)
	}

	aBody, bBody := "A1 from client A", "B1 from client B"
	if _, err := clientA.UpdateNote(noteA.ID, noteA.Revision, NoteEdit{Body: &aBody}); err != nil {
		t.Fatal(err)
	}
	if _, err := clientB.UpdateNote(noteB.ID, bOnB.Revision, NoteEdit{Body: &bBody}); err != nil {
		t.Fatal(err)
	}
	if _, err := clientA.SyncLibrary(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := clientB.SyncLibrary(ctx); err != nil {
		t.Fatalf("unrelated note changes should sync: %v", err)
	}
	if _, err := clientA.SyncLibrary(ctx); err != nil {
		t.Fatalf("fetch unrelated note change: %v", err)
	}
	if got, err := clientB.GetNote(noteA.ID); err != nil || got.Body != aBody {
		t.Fatalf("remote A after unrelated sync = %+v, %v", got, err)
	}
	if got, err := clientA.GetNote(noteB.ID); err != nil || got.Body != bBody {
		t.Fatalf("remote B after unrelated sync = %+v, %v", got, err)
	}

	aOnA, err := clientA.GetNote(noteA.ID)
	if err != nil {
		t.Fatal(err)
	}
	aOnB, err = clientB.GetNote(noteA.ID)
	if err != nil {
		t.Fatal(err)
	}
	localA, remoteA := "A2 from client A", "A2 from client B"
	if _, err := clientA.UpdateNote(noteA.ID, aOnA.Revision, NoteEdit{Body: &localA}); err != nil {
		t.Fatal(err)
	}
	if _, err := clientB.UpdateNote(noteA.ID, aOnB.Revision, NoteEdit{Body: &remoteA}); err != nil {
		t.Fatal(err)
	}
	if _, err := clientA.SyncLibrary(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := clientB.SyncLibrary(ctx); err == nil {
		t.Fatal("same-note divergence synced without a conflict")
	}
	state, err := clientB.GetLibrarySyncState()
	if err != nil || len(state.Conflicts) != 1 ||
		state.Conflicts[0].Path != "notes/"+noteA.ID+".md" {
		t.Fatalf("same-note conflict state = %+v, %v", state, err)
	}
	resolved, err := clientB.ResolveLibraryFiles(
		state.Revision,
		[]LibraryFileChoice{{Path: state.Conflicts[0].Path, Choice: "local"}},
	)
	if err != nil || len(resolved.Conflicts) != 0 {
		t.Fatalf("resolve same-note conflict = %+v, %v", resolved, err)
	}
	if _, err := clientB.SyncLibrary(ctx); err != nil {
		t.Fatalf("sync resolved choice: %v", err)
	}
	if got, err := clientB.GetNote(noteA.ID); err != nil || got.Body != remoteA {
		t.Fatalf("local whole-file choice = %+v, %v", got, err)
	}
}
