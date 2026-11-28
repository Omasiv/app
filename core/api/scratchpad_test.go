package api

import (
	"errors"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/notes"
	"github.com/webxsid/pressroom/core/secrets"
)

func TestScratchpadMissingAndSave(t *testing.T) {
	s, _ := noteService(t)
	before := ""
	if err := s.withLibrary(func(lib *library) error { before, _ = lib.repo.MainRev(); return nil }); err != nil {
		t.Fatal(err)
	}
	pad, err := s.GetScratchpad()
	if err != nil || pad.ID != notes.ScratchpadID || pad.Title != notes.ScratchpadTitle ||
		pad.Body != "" ||
		pad.Revision != "" {
		t.Fatalf("missing scratchpad = %+v, %v", pad, err)
	}
	if err := s.withLibrary(func(lib *library) error {
		after, _ := lib.repo.MainRev()
		if before != after {
			t.Fatalf("read created a commit: %s -> %s", before, after)
		}
		if _, err := lib.repo.ReadFile(after, "scratchpad.md"); !errors.Is(err, gitsync.ErrNotFound) {
			t.Fatalf("scratchpad exists after read: %v", err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	saved, err := s.SaveScratchpad("", "scratch text")
	if err != nil || saved.Body != "scratch text" || saved.Revision == "" {
		t.Fatalf("SaveScratchpad = %+v, %v", saved, err)
	}
	if _, err := s.SaveScratchpad("", "stale"); !errors.Is(err, ErrNoteStale) {
		t.Fatalf("stale save = %v", err)
	}
}

func TestScratchpadExtractionAtomic(t *testing.T) {
	s, _ := noteService(t)
	body := "Before this exact passage.\r\n"
	start := strings.Index(body, "this")
	result, err := s.ExtractScratchpad(
		ScratchpadExtract{
			Body:         body,
			SelectedText: "this exact",
			Start:        start,
			End:          start + 10,
			Title:        "A note",
			OperationID:  "11111111111111111111111111111111",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.Note.Body != "this exact" {
		t.Fatalf("extracted note = %+v", result.Note)
	}
	if err := s.withLibrary(func(lib *library) error {
		rev, _ := lib.repo.MainRev()
		data, err := lib.repo.ReadFile(rev, "notes/"+result.Note.ID+".md")
		if err != nil {
			return err
		}
		doc, err := notes.Parse(data)
		if err != nil {
			return err
		}
		if doc.Source != "../scratchpad.md" || doc.OperationID == "" || doc.Digest == "" {
			t.Fatalf("extraction provenance = %+v", doc)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(result.Scratchpad.Body, body) ||
		!strings.Contains(result.Scratchpad.Body, "notes/"+result.Note.ID+".md") {
		t.Fatalf("scratchpad = %q", result.Scratchpad.Body)
	}
	if err := s.withLibrary(func(lib *library) error {
		rev, _ := lib.repo.MainRev()
		fsys, err := lib.repo.FS(rev)
		if err != nil {
			return err
		}
		if _, err := fsys.Open("notes/" + result.Note.ID + ".md"); err != nil {
			return err
		}
		if _, err := fsys.Open("scratchpad.md"); err != nil {
			return err
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestScratchpadExtractionRetryAndOperationConflict(t *testing.T) {
	s, _ := noteService(t)
	body := "retry passage\n"
	input := ScratchpadExtract{
		Body:         body,
		SelectedText: "passage",
		Start:        6,
		End:          13,
		Title:        "Retry",
		OperationID:  "22222222222222222222222222222222",
	}
	first, err := s.ExtractScratchpad(input)
	if err != nil {
		t.Fatal(err)
	}
	retry, err := s.ExtractScratchpad(input)
	if err != nil {
		t.Fatal(err)
	}
	if retry.Note.ID != first.Note.ID ||
		strings.Count(retry.Scratchpad.Body, "extraction:2222") != 1 {
		t.Fatalf("retry duplicated extraction: first=%+v retry=%+v", first, retry)
	}
	input.Title = "different payload"
	if _, err := s.ExtractScratchpad(input); !errors.Is(err, ErrExtractionOperationConflict) {
		t.Fatalf("reused operation id = %v", err)
	}
	if err := s.DeleteNote(first.Note.ID, first.Note.Revision); err != nil {
		t.Fatal(err)
	}
	input.Title = "Retry"
	if _, err := s.ExtractScratchpad(input); !errors.Is(err, ErrExtractionOperationConflict) {
		t.Fatalf("deleted extraction retry = %v", err)
	}
}

func TestScratchpadExtractionStaleIsAtomic(t *testing.T) {
	s, _ := noteService(t)
	base, err := s.SaveScratchpad("", "persisted")
	if err != nil {
		t.Fatal(err)
	}
	before, _ := s.GetScratchpad()
	_, err = s.ExtractScratchpad(
		ScratchpadExtract{
			ExpectedRevision: "stale",
			Body:             "new body",
			SelectedText:     "new",
			Start:            0,
			End:              3,
			OperationID:      "33333333333333333333333333333333",
		},
	)
	if !errors.Is(err, ErrNoteStale) {
		t.Fatalf("stale extraction = %v", err)
	}
	after, err := s.GetScratchpad()
	if err != nil || after.Revision != before.Revision || after.Revision != base.Revision {
		t.Fatalf("stale extraction changed scratchpad: %+v, %v", after, err)
	}
	list, _ := s.ListNotes()
	if len(list.Notes) != 0 {
		t.Fatalf("stale extraction created notes: %+v", list.Notes)
	}
}

func TestScratchpadExtractionUsesCurrentSubmittedBody(t *testing.T) {
	s, _ := noteService(t)
	persisted, err := s.SaveScratchpad("", "old buffer")
	if err != nil {
		t.Fatal(err)
	}
	body := "typed but not yet saved"
	start := strings.Index(body, "not yet")
	result, err := s.ExtractScratchpad(
		ScratchpadExtract{
			ExpectedRevision: persisted.Revision,
			Body:             body,
			SelectedText:     "not yet saved",
			Start:            start,
			End:              start + 13,
			OperationID:      "44444444444444444444444444444444",
		},
	)
	if err != nil || result.Note.Body != "not yet saved" {
		t.Fatalf("unsaved extraction = %+v, %v", result, err)
	}
	if !strings.HasPrefix(result.Scratchpad.Body, body) {
		t.Fatalf("unsaved editor text was lost: %q", result.Scratchpad.Body)
	}
}

func TestScratchpadUnclosedFenceDoesNotCommit(t *testing.T) {
	s, _ := noteService(t)
	before, err := s.GetScratchpad()
	if err != nil {
		t.Fatal(err)
	}
	input := ScratchpadExtract{
		Body:         "text\n```go\nnot closed\n",
		SelectedText: "t",
		Start:        0,
		End:          1,
		OperationID:  "55555555555555555555555555555555",
	}
	_, err = s.ExtractScratchpad(input)
	if err == nil || !strings.Contains(err.Error(), "close the code fence") {
		t.Fatalf("unclosed fence = %v", err)
	}
	attempt, err := s.TryExtractScratchpad(input)
	if err != nil || !attempt.Rejected || !strings.Contains(attempt.Error, "close the code fence") {
		t.Fatalf("typed unclosed-fence rejection = %+v, %v", attempt, err)
	}
	after, err := s.GetScratchpad()
	if err != nil || before.Revision != after.Revision {
		t.Fatalf("failed extraction changed scratchpad: %+v %v", after, err)
	}
	list, err := s.ListNotes()
	if err != nil || len(list.Notes) != 0 {
		t.Fatalf("failed extraction created note: %+v %v", list, err)
	}
}

func TestScratchpadExtractionRetrySurvivesRestartAndDeletion(t *testing.T) {
	s, _ := noteService(t)
	input := ScratchpadExtract{
		Body:         "restart passage",
		SelectedText: "passage",
		Start:        8,
		End:          15,
		Title:        "Durable",
		OperationID:  "66666666666666666666666666666666",
	}
	first, err := s.ExtractScratchpad(input)
	if err != nil {
		t.Fatal(err)
	}
	restarted, err := New(s.dataDir, secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	retry, err := restarted.ExtractScratchpad(input)
	if err != nil || retry.Note.ID != first.Note.ID {
		t.Fatalf("retry after restart = %+v, %v", retry, err)
	}
	changed := input
	changed.Title = "Different"
	if _, err := restarted.ExtractScratchpad(changed); !errors.Is(
		err,
		ErrExtractionOperationConflict,
	) {
		t.Fatalf("changed retry after restart = %v", err)
	}
	if err := restarted.DeleteNote(first.Note.ID, first.Note.Revision); err != nil {
		t.Fatal(err)
	}
	restartedAgain, err := New(s.dataDir, secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := restartedAgain.ExtractScratchpad(input); !errors.Is(
		err,
		ErrExtractionOperationConflict,
	) {
		t.Fatalf("deleted retry after restart = %v", err)
	}
}
