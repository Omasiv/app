package library

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Omasiv/app/core/notes"
)

func opID(c byte) string { return strings.Repeat(string(c), 32) }

func TestScratchpadMissingThenSaveAndStale(t *testing.T) {
	_, r := newLibrary(t)
	s, err := GetScratchpad(r)
	if err != nil || s.ID != notes.ScratchpadID || s.Revision != "" || s.Body != "" {
		t.Fatalf("missing scratchpad = %+v, %v", s, err)
	}
	if _, err := SaveScratchpad(r, "stale", "x", t0); !errors.Is(err, ErrNoteStale) {
		t.Fatalf("save over nothing: err = %v, want ErrNoteStale", err)
	}
	saved, err := SaveScratchpad(r, "", "first\n", t0)
	if err != nil || saved.Body != "first\n" || saved.Revision == "" {
		t.Fatalf("first save = %+v, %v", saved, err)
	}
	same, err := SaveScratchpad(r, saved.Revision, "first\n", t0.Add(time.Hour))
	if err != nil || same.Revision != saved.Revision {
		t.Fatalf("save with no change moved the revision: %+v, %v", same, err)
	}
	if _, err := SaveScratchpad(r, "stale", "second\n", t0); !errors.Is(err, ErrNoteStale) {
		t.Fatalf("stale save: err = %v, want ErrNoteStale", err)
	}
	next, err := SaveScratchpad(r, saved.Revision, "second\n", t0.Add(time.Hour))
	if err != nil || next.Body != "second\n" {
		t.Fatalf("save = %+v, %v", next, err)
	}
}

func TestExtractionMakesTheNoteAndTheLinkInOneCommit(t *testing.T) {
	_, r := newLibrary(t)
	body := "Intro\n"
	saved, err := SaveScratchpad(r, "", body, t0)
	if err != nil {
		t.Fatal(err)
	}
	ext, err := ExtractScratchpad(r, Extract{
		ExpectedRevision: saved.Revision, Body: body, SelectedText: "Intro", Title: "Saved",
		OperationID: opID('a'), Start: 0, End: 5,
	}, t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if ext.Note.Title != "Saved" || ext.Note.Body != "Intro" {
		t.Fatalf("note = %+v", ext.Note)
	}
	if !strings.Contains(ext.Scratchpad.Body, "(notes/"+ext.Note.ID+".md)") ||
		!strings.Contains(ext.Scratchpad.Body, "<!-- extraction:"+opID('a')+":") {
		t.Fatalf("scratchpad body = %q", ext.Scratchpad.Body)
	}
	got, err := GetNote(r, ext.Note.ID)
	if err != nil || got.Body != "Intro" {
		t.Fatalf("the note is not in the library: %+v, %v", got, err)
	}
}

func TestExtractionRetryReturnsTheSameNoteAndADifferentRequestConflicts(t *testing.T) {
	_, r := newLibrary(t)
	saved, err := SaveScratchpad(r, "", "Hello world\n", t0)
	if err != nil {
		t.Fatal(err)
	}
	in := Extract{ExpectedRevision: saved.Revision, Body: "Hello world\n", SelectedText: "Hello", OperationID: opID('b'), Start: 0, End: 5}
	first, err := ExtractScratchpad(r, in, t0)
	if err != nil {
		t.Fatal(err)
	}
	again, err := ExtractScratchpad(r, in, t0.Add(time.Minute))
	if err != nil || again.Note.ID != first.Note.ID {
		t.Fatalf("retry made another note: %+v, %v", again.Note, err)
	}
	other := in
	other.SelectedText, other.End = "Hello world", 11
	if _, err := ExtractScratchpad(r, other, t0); !errors.Is(err, ErrExtractionOperationConflict) {
		t.Fatalf("same id, other text: err = %v, want ErrExtractionOperationConflict", err)
	}
}

func TestExtractionSurvivesDeletingTheNoteAndCannotBeReplayed(t *testing.T) {
	_, r := newLibrary(t)
	saved, err := SaveScratchpad(r, "", "Hello\n", t0)
	if err != nil {
		t.Fatal(err)
	}
	in := Extract{ExpectedRevision: saved.Revision, Body: "Hello\n", SelectedText: "Hello", OperationID: opID('c'), Start: 0, End: 5}
	ext, err := ExtractScratchpad(r, in, t0)
	if err != nil {
		t.Fatal(err)
	}
	if err := DeleteNote(r, ext.Note.ID, ext.Note.Revision, t0); err != nil {
		t.Fatal(err)
	}
	current, err := GetScratchpad(r)
	if err != nil {
		t.Fatal(err)
	}
	replay := in
	replay.ExpectedRevision = current.Revision
	if _, err := ExtractScratchpad(r, replay, t0); !errors.Is(err, ErrExtractionOperationConflict) {
		t.Fatalf("replay after delete: err = %v, want ErrExtractionOperationConflict", err)
	}
}

func TestRejectedExtractionCommitsNothingAndReturnsTheScratchpad(t *testing.T) {
	_, r := newLibrary(t)
	body := "```go\nfunc x() {}\n"
	saved, err := SaveScratchpad(r, "", body, t0)
	if err != nil {
		t.Fatal(err)
	}
	before, _ := GetScratchpad(r)
	attempt, err := TryExtractScratchpad(r, Extract{
		ExpectedRevision: saved.Revision, Body: body, SelectedText: "func", OperationID: opID('d'), Start: 0, End: 4,
	}, t0)
	if err != nil || !attempt.Rejected || attempt.Note.ID != "" {
		t.Fatalf("unclosed fence: attempt = %+v, %v", attempt, err)
	}
	after, _ := GetScratchpad(r)
	if after.Revision != before.Revision {
		t.Fatal("a rejected extraction moved the scratchpad")
	}
	list, _ := ListNotes(r)
	if len(list.Notes) != 0 {
		t.Fatalf("a rejected extraction made a note: %+v", list.Notes)
	}
	if _, err := ExtractScratchpad(r, Extract{OperationID: "BAD"}, t0); !errors.Is(err, ErrOperationInvalid) {
		t.Fatalf("bad operation id: err = %v, want ErrOperationInvalid", err)
	}
}
