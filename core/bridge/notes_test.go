package bridge

import (
	"testing"

	"github.com/Omasiv/app/core/wire"
)

func TestNotesOverTheBridge(t *testing.T) {
	dir := t.TempDir()
	if r := NotesList(dir); r.Code != "notFound" {
		t.Fatalf("no library: code = %q, want notFound", r.Code)
	}
	mustValue(t, LibraryCreate(dir), &wire.LibraryStatus{})

	var n wire.Note
	mustValue(t, NoteCreate(dir, "First", "Hello.\n", `["b","a"]`), &n)
	if n.Title != "First" || n.Body != "Hello.\n" || len(n.Tags) != 2 || n.Revision == "" {
		t.Fatalf("created = %+v", n)
	}
	var list wire.NoteList
	mustValue(t, NotesList(dir), &list)
	if len(list.Notes) != 1 || len(list.Diagnostics) != 0 {
		t.Fatalf("list = %+v", list)
	}
	var got wire.Note
	mustValue(t, NoteGet(dir, n.ID), &got)
	if got.Body != n.Body {
		t.Fatalf("get = %+v", got)
	}

	if r := NoteUpdate(dir, n.ID, "stale", `{"title":"x"}`); r.Code != "stale" {
		t.Fatalf("stale update: code = %q, want stale", r.Code)
	}
	var edited wire.Note
	mustValue(t, NoteUpdate(dir, n.ID, n.Revision, `{"title":"Final"}`), &edited)
	if edited.Title != "Final" || edited.Body != "Hello.\n" || edited.Revision == n.Revision {
		t.Fatalf("edited = %+v", edited)
	}
	if r := NoteDelete(dir, n.ID, n.Revision); r.Code != "stale" {
		t.Fatalf("delete with the old revision: code = %q, want stale", r.Code)
	}
	if r := NoteDelete(dir, n.ID, edited.Revision); r.Code != "" {
		t.Fatalf("delete: code = %q", r.Code)
	}
	if r := NoteGet(dir, n.ID); r.Code != "notFound" {
		t.Fatalf("after delete: code = %q, want notFound", r.Code)
	}
	if r := NoteCreate(dir, "x", "", `{"not":"a list"}`); r.Code != "invalid" {
		t.Fatalf("bad tags: code = %q, want invalid", r.Code)
	}
	if r := NoteGet(dir, "../escape"); r.Code != "invalid" {
		t.Fatalf("bad id: code = %q, want invalid", r.Code)
	}
}
