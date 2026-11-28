package api

import (
	"errors"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/maps"
)

func missingOf(t *testing.T, v MapView, key string) bool {
	t.Helper()
	n, ok := graphNode(v.Graph, key)
	if !ok {
		t.Fatalf("node %s is not on the map", key)
	}
	return n.Missing
}

func TestMapLiveTitlesAgreeAcrossReads(t *testing.T) {
	s := newService(t, t.TempDir())
	if _, err := s.CreateLibrary(); err != nil {
		t.Fatal(err)
	}
	note, err := s.CreateNote(NoteCreate{Title: "Loose", Body: "x"})
	if err != nil {
		t.Fatal(err)
	}
	kept := addMapSite(t, s, mapSiteFiles())
	other := addMapSite(t, s, mapSiteFiles())
	if err := s.RemoveSite(other.ID); err != nil {
		t.Fatal(err)
	}
	// Posts only, no notes: the note, the series entry and the removed site's
	// entry are all outside what discovery reads.
	created, err := s.CreateMap(MapCreate{
		Title: "Titles",
		Scope: maps.Scope{Sites: []maps.SiteScope{
			{SiteID: kept.ID, Collections: []string{"posts"}},
			{SiteID: other.ID, Collections: []string{"posts"}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	noteKey := maps.NoteKey(note.ID)
	seriesKey := maps.EntryKey(kept.ID, "content/series/go.md")
	removedKey := maps.EntryKey(other.ID, "content/posts/hello.md")
	unknownSite := maps.EntryKey("no-such-site", "content/posts/a.md")
	goneKey := maps.EntryKey(kept.ID, "content/posts/gone.md")
	patchMapFile(t, s, created.ID, maps.MapEdit{Nodes: &[]maps.Node{
		{Key: noteKey, Type: maps.Note, Title: "Loose"},
		{Key: seriesKey, Type: maps.Entry, Title: "Go series"},
		{Key: removedKey, Type: maps.Entry, Title: "Hello"},
		{Key: unknownSite, Type: maps.Entry, Title: "A"},
		{Key: goneKey, Type: maps.Entry, Title: "Gone"},
	}})

	refreshed, err := s.RefreshMap(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.GetMap(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{noteKey, seriesKey, removedKey, unknownSite} {
		if missingOf(t, refreshed, key) {
			t.Errorf("RefreshMap marks %s missing", key)
		}
		if missingOf(t, got, key) {
			t.Errorf("GetMap marks %s missing", key)
		}
	}
	if !missingOf(t, refreshed, goneKey) {
		t.Error("an entry deleted from a scanned collection must be missing after RefreshMap")
	}
}

func TestMapLiveTitlesDeletedNoteIsMissing(t *testing.T) {
	s, _ := noteService(t)
	note, err := s.CreateNote(NoteCreate{Title: "Doomed", Body: "x"})
	if err != nil {
		t.Fatal(err)
	}
	created, err := s.CreateMap(
		MapCreate{Title: "Notes", Scope: maps.Scope{Library: maps.LibraryScope{Notes: true}}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if missingOf(t, created, maps.NoteKey(note.ID)) {
		t.Fatal("a live note is missing")
	}
	if err := s.DeleteNote(note.ID, note.Revision); err != nil {
		t.Fatal(err)
	}
	got, err := s.RefreshMap(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if n, ok := graphNode(got.Graph, maps.NoteKey(note.ID)); ok && !n.Missing {
		t.Fatalf("deleted note node = %+v, want missing or gone", n)
	}
}

func TestEditAndLayoutReturnTheCommittedRevision(t *testing.T) {
	s, _ := noteService(t)
	created, err := s.CreateMap(MapCreate{Title: "Revs"})
	if err != nil {
		t.Fatal(err)
	}
	edited := editMap(t, s, created.ID, created.Revision,
		MapOp{Op: "addNode", Node: &maps.Node{Type: maps.Plan, Title: "One"}})
	stored := mapRevision(
		readLibraryPath(t, s, "maps/"+created.ID+"/map.yml"),
		readLibraryPath(t, s, "maps/"+created.ID+"/layout.yml"),
	)
	if edited.Revision != stored {
		t.Fatalf("EditMap revision = %s, committed files hash to %s", edited.Revision, stored)
	}

	laid, err := s.SaveMapLayout(created.ID, edited.Revision, maps.Layout{
		Positions: map[string]maps.Position{edited.Graph.Nodes[0].Key: {X: 1, Y: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	stored = mapRevision(
		readLibraryPath(t, s, "maps/"+created.ID+"/map.yml"),
		readLibraryPath(t, s, "maps/"+created.ID+"/layout.yml"),
	)
	if laid.Revision != stored {
		t.Fatalf("SaveMapLayout revision = %s, committed files hash to %s", laid.Revision, stored)
	}
	again := editMap(t, s, created.ID, laid.Revision,
		MapOp{Op: "addNode", Node: &maps.Node{Type: maps.Plan, Title: "Two"}})
	if len(again.Graph.Nodes) != 2 {
		t.Fatalf("Nodes = %d, want 2", len(again.Graph.Nodes))
	}

	noop, err := s.EditMap(created.ID, again.Revision, nil)
	if err != nil || noop.Revision != again.Revision {
		t.Fatalf("no-op EditMap = %q, %v; want revision %s", noop.Revision, err, again.Revision)
	}
}

func TestEditAddNodeRejectsBeyondMaxNodes(t *testing.T) {
	s, _ := noteService(t)
	created, err := s.CreateMap(MapCreate{Title: "Cap"})
	if err != nil {
		t.Fatal(err)
	}
	ops := make([]MapOp, 0, maps.MaxNodes+1)
	for i := 0; i <= maps.MaxNodes; i++ {
		ops = append(ops, MapOp{Op: "addNode", Node: &maps.Node{Type: maps.Plan, Title: "n"}})
	}
	_, err = s.EditMap(created.ID, created.Revision, ops)
	if !errors.Is(err, ErrMapInvalid) || !strings.Contains(err.Error(), "manual nodes") {
		t.Fatalf("err = %v, want ErrMapInvalid about manual nodes", err)
	}
	ok := editMap(t, s, created.ID, created.Revision, ops[:maps.MaxNodes]...)
	if len(ok.Graph.Nodes) != maps.MaxNodes {
		t.Fatalf("Nodes = %d, want the cap", len(ok.Graph.Nodes))
	}
}
