package bridge

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/wire"
)

func TestScratchpadOverTheBridge(t *testing.T) {
	dir := t.TempDir()
	mustValue(t, LibraryCreate(dir), &wire.LibraryStatus{})

	var s wire.Note
	mustValue(t, ScratchpadGet(dir), &s)
	if s.ID != "scratchpad" || s.Revision != "" {
		t.Fatalf("missing scratchpad = %+v", s)
	}
	mustValue(t, ScratchpadSave(dir, "", "Hello world\n"), &s)
	if s.Body != "Hello world\n" {
		t.Fatalf("saved = %+v", s)
	}
	if r := ScratchpadSave(dir, "stale", "x"); r.Code != "stale" {
		t.Fatalf("stale save: code = %q, want stale", r.Code)
	}

	op := strings.Repeat("e", 32)
	input := fmt.Sprintf(`{"expectedRevision":%q,"body":"Hello world\n","selectedText":"Hello","title":"Greeting","operationID":%q,"start":0,"end":5}`, s.Revision, op)
	var ext wire.ScratchpadExtraction
	mustValue(t, ScratchpadExtract(dir, input), &ext)
	if ext.Note.Title != "Greeting" || !strings.Contains(ext.Scratchpad.Body, "(notes/"+ext.Note.ID+".md)") {
		t.Fatalf("extraction = %+v", ext)
	}
	var again wire.ScratchpadExtraction
	mustValue(t, ScratchpadExtract(dir, input), &again)
	if again.Note.ID != ext.Note.ID {
		t.Fatalf("retry made another note: %s vs %s", again.Note.ID, ext.Note.ID)
	}

	var rejected wire.ScratchpadAttempt
	fence := fmt.Sprintf(`{"expectedRevision":%q,"body":"~~~\nx\n","selectedText":"x","operationID":%q,"start":4,"end":5}`,
		ext.Scratchpad.Revision, strings.Repeat("f", 32))
	mustValue(t, ScratchpadTryExtract(dir, fence), &rejected)
	if !rejected.Rejected || rejected.Note.ID != "" || rejected.Scratchpad.ID != "scratchpad" {
		t.Fatalf("rejected attempt = %+v", rejected)
	}
	if r := ScratchpadExtract(dir, fence); r.Code != "invalid" {
		t.Fatalf("unclosed fence through plain extract: code = %q, want invalid", r.Code)
	}
	if r := ScratchpadExtract(dir, `{"operationID":"nope"}`); r.Code != "invalid" {
		t.Fatalf("bad operation id: code = %q, want invalid", r.Code)
	}
}
