package api

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/maps"
)

// mainRevOf returns the Library's main revision.
func mainRevOf(t *testing.T, s *Service) string {
	t.Helper()
	var rev string
	err := s.withLibrary(func(lib *library) error {
		var err error
		rev, err = lib.repo.MainRev()
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return rev
}

// patchMapFile applies e to a map's map.yml, the way a hand edit would, and
// writes it back to the Library.
func patchMapFile(t *testing.T, s *Service, id string, e maps.MapEdit) {
	t.Helper()
	p := "maps/" + id + "/map.yml"
	out, err := maps.PatchMap(
		readLibraryPath(t, s, p),
		e,
		time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatal(err)
	}
	writeLibraryFiles(t, s, map[string][]byte{p: out})
}

// graphEdge finds a drawn edge by its endpoints and kind.
func graphEdge(g maps.Graph, from, to string, kind maps.EdgeKind) (maps.GraphEdge, bool) {
	for _, e := range g.Edges {
		if e.From == from && e.To == to && e.Kind == kind {
			return e, true
		}
	}
	return maps.GraphEdge{}, false
}

// graphNode finds a drawn node by key.
func graphNode(g maps.Graph, key string) (maps.GraphNode, bool) {
	for _, n := range g.Nodes {
		if n.Key == key {
			return n, true
		}
	}
	return maps.GraphNode{}, false
}

// noteLinkEdgeID is the ID of a note-link edge from one note to another.
func noteLinkEdgeID(from, to string) string {
	return maps.Edge{From: maps.NoteKey(from), To: maps.NoteKey(to), Kind: maps.KindNoteLink}.ID()
}

// noteIDByTitle returns the ID of the single Library note with title.
func noteIDByTitle(t *testing.T, s *Service, title string) string {
	t.Helper()
	list, err := s.ListNotes()
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range list.Notes {
		if n.Title == title {
			return n.ID
		}
	}
	t.Fatalf("no note titled %q", title)
	return ""
}

func TestRefreshNoopMakesNoCommit(t *testing.T) {
	s, _ := noteService(t)
	a, err := s.CreateNote(NoteCreate{Title: "Alpha", Body: "body"})
	if err != nil {
		t.Fatal(err)
	}
	created, err := s.CreateMap(
		MapCreate{Title: "Quiet", Scope: maps.Scope{Library: maps.LibraryScope{Notes: true}}},
	)
	if err != nil {
		t.Fatal(err)
	}
	before := mainRevOf(t, s)

	got, err := s.RefreshMap(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after := mainRevOf(t, s); after != before {
		t.Fatalf("RefreshMap with nothing changed moved main from %s to %s", before, after)
	}
	if _, ok := graphNode(got.Graph, maps.NoteKey(a.ID)); !ok {
		t.Fatalf("refreshed graph lacks note %s: %+v", a.ID, got.Graph.Nodes)
	}
	if got.Revision != created.Revision {
		t.Fatalf("Revision = %s, want %s", got.Revision, created.Revision)
	}
}

func TestRefreshKeepsManualAndLayoutBytes(t *testing.T) {
	s, _ := noteService(t)
	if _, err := s.CreateNote(NoteCreate{Title: "Alpha", Body: "body"}); err != nil {
		t.Fatal(err)
	}
	created, err := s.CreateMap(
		MapCreate{Title: "Hand made", Scope: maps.Scope{Library: maps.LibraryScope{Notes: true}}},
	)
	if err != nil {
		t.Fatal(err)
	}
	patchMapFile(
		t,
		s,
		created.ID,
		maps.MapEdit{Nodes: &[]maps.Node{{Key: "plan:p1", Type: maps.Plan, Title: "Plan one"}}},
	)
	layout, err := maps.EncodeLayout(maps.Layout{
		Version:   maps.SupportedVersion,
		Positions: map[string]maps.Position{"plan:p1": {X: 10, Y: 20}},
	})
	if err != nil {
		t.Fatal(err)
	}
	writeLibraryFiles(t, s, map[string][]byte{"maps/" + created.ID + "/layout.yml": layout})
	mapBefore := readLibraryPath(t, s, "maps/"+created.ID+"/map.yml")
	layoutBefore := readLibraryPath(t, s, "maps/"+created.ID+"/layout.yml")

	// A new note changes the inputs, so the refresh has real work to do.
	if _, err := s.CreateNote(NoteCreate{Title: "Beta", Body: "body"}); err != nil {
		t.Fatal(err)
	}
	got, err := s.RefreshMap(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if string(readLibraryPath(t, s, "maps/"+created.ID+"/map.yml")) != string(mapBefore) {
		t.Fatal("RefreshMap changed map.yml")
	}
	if string(readLibraryPath(t, s, "maps/"+created.ID+"/layout.yml")) != string(layoutBefore) {
		t.Fatal("RefreshMap changed layout.yml")
	}
	plan, ok := graphNode(got.Graph, "plan:p1")
	if !ok || !plan.Manual || plan.X == nil || *plan.X != 10 || plan.Y == nil || *plan.Y != 20 {
		t.Fatalf("manual node after refresh = %+v", plan)
	}
	if _, ok := graphNode(got.Graph, maps.NoteKey(noteIDByTitle(t, s, "Beta"))); !ok {
		t.Fatalf("refresh did not pick up the new note: %+v", got.Graph.Nodes)
	}
}

func TestRefreshAddsEdgeAfterNoteLink(t *testing.T) {
	s, _ := noteService(t)
	b, err := s.CreateNote(NoteCreate{Title: "Beta", Body: "beta"})
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.CreateNote(NoteCreate{Title: "Alpha", Body: "no links yet"})
	if err != nil {
		t.Fatal(err)
	}
	created, err := s.CreateMap(
		MapCreate{Title: "Linked", Scope: maps.Scope{Library: maps.LibraryScope{Notes: true}}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := graphEdge(created.Graph, maps.NoteKey(a.ID), maps.NoteKey(b.ID), maps.KindNoteLink); ok {
		t.Fatal("edge exists before the note links to it")
	}

	body := fmt.Sprintf("See [beta](%s.md).", b.ID)
	if _, err := s.UpdateNote(a.ID, a.Revision, NoteEdit{Body: &body}); err != nil {
		t.Fatal(err)
	}
	got, err := s.RefreshMap(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	edge, ok := graphEdge(got.Graph, maps.NoteKey(a.ID), maps.NoteKey(b.ID), maps.KindNoteLink)
	if !ok {
		t.Fatalf("no note-link edge after refresh: %+v", got.Graph.Edges)
	}
	if edge.Reason != "note links to this note" || edge.Vanished || edge.Excluded {
		t.Fatalf("edge = %+v", edge)
	}
}

func TestRefreshKeepsExclusion(t *testing.T) {
	s, _ := noteService(t)
	b, err := s.CreateNote(NoteCreate{Title: "Beta", Body: "beta"})
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.CreateNote(
		NoteCreate{Title: "Alpha", Body: fmt.Sprintf("See [beta](%s.md).", b.ID)},
	)
	if err != nil {
		t.Fatal(err)
	}
	created, err := s.CreateMap(
		MapCreate{Title: "Excluded", Scope: maps.Scope{Library: maps.LibraryScope{Notes: true}}},
	)
	if err != nil {
		t.Fatal(err)
	}
	edgeID := noteLinkEdgeID(a.ID, b.ID)
	if _, ok := graphEdge(created.Graph, maps.NoteKey(a.ID), maps.NoteKey(b.ID), maps.KindNoteLink); !ok {
		t.Fatal("edge missing before the exclusion")
	}
	patchMapFile(t, s, created.ID, maps.MapEdit{Exclusions: &[]string{edgeID}})

	// Another note changes the inputs, so the refresh rebuilds discovery.
	if _, err := s.CreateNote(NoteCreate{Title: "Gamma", Body: "gamma"}); err != nil {
		t.Fatal(err)
	}
	got, err := s.RefreshMap(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := graphNode(got.Graph, maps.NoteKey(noteIDByTitle(t, s, "Gamma"))); !ok {
		t.Fatal("refresh did not pick up the new note")
	}
	if _, ok := graphEdge(got.Graph, maps.NoteKey(a.ID), maps.NoteKey(b.ID), maps.KindNoteLink); ok {
		t.Fatal("excluded edge is drawn after refresh")
	}
	if len(got.Graph.Excluded) != 1 || got.Graph.Excluded[0].ID() != edgeID {
		t.Fatalf("Excluded = %+v, want the one excluded edge", got.Graph.Excluded)
	}
}

func TestRefreshAnnotatedVanishedEdgeShown(t *testing.T) {
	s, _ := noteService(t)
	b, err := s.CreateNote(NoteCreate{Title: "Beta", Body: "beta"})
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.CreateNote(
		NoteCreate{Title: "Alpha", Body: fmt.Sprintf("See [beta](%s.md).", b.ID)},
	)
	if err != nil {
		t.Fatal(err)
	}
	created, err := s.CreateMap(
		MapCreate{Title: "Vanished", Scope: maps.Scope{Library: maps.LibraryScope{Notes: true}}},
	)
	if err != nil {
		t.Fatal(err)
	}
	edgeID := noteLinkEdgeID(a.ID, b.ID)
	patchMapFile(
		t,
		s,
		created.ID,
		maps.MapEdit{Annotations: &map[string]string{edgeID: "follow up"}},
	)

	// Removing the link makes discovery drop the edge; the annotation keeps it.
	body := "no link any more"
	if _, err := s.UpdateNote(a.ID, a.Revision, NoteEdit{Body: &body}); err != nil {
		t.Fatal(err)
	}
	got, err := s.RefreshMap(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	edge, ok := graphEdge(got.Graph, maps.NoteKey(a.ID), maps.NoteKey(b.ID), maps.KindNoteLink)
	if !ok {
		t.Fatalf("annotated edge vanished from the drawing: %+v", got.Graph.Edges)
	}
	if !edge.Vanished || !edge.Annotated || edge.Label != "follow up" {
		t.Fatalf("vanished edge = %+v", edge)
	}
}

func TestRefreshMissingEntryNode(t *testing.T) {
	s := newService(t, t.TempDir())
	if _, err := s.CreateLibrary(); err != nil {
		t.Fatal(err)
	}
	site := addMapSite(t, s, mapSiteFiles())
	created, err := s.CreateMap(MapCreate{
		Title: "Entries",
		Scope: maps.Scope{Sites: []maps.SiteScope{{SiteID: site.ID}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	gone := maps.EntryKey(site.ID, "content/posts/gone.md")
	hello := maps.EntryKey(site.ID, "content/posts/hello.md")
	patchMapFile(t, s, created.ID, maps.MapEdit{Nodes: &[]maps.Node{
		{Key: gone, Type: maps.Entry, Title: "Gone post"},
		{Key: hello, Type: maps.Entry, Title: "Old title"},
	}})

	got, err := s.RefreshMap(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if n, ok := graphNode(got.Graph, gone); !ok || !n.Missing || n.Title != "Gone post" {
		t.Fatalf("missing entry node = %+v, want Missing with its stored title", n)
	}
	if n, ok := graphNode(got.Graph, hello); !ok || n.Missing || n.Title != "Hello" {
		t.Fatalf("live entry node = %+v, want the live title Hello", n)
	}
	if len(got.Diagnostics) != 0 {
		t.Fatalf("Diagnostics = %v", got.Diagnostics)
	}
}

func TestRefreshUnsupportedVersionUnmodified(t *testing.T) {
	s, _ := noteService(t)
	const id = "0123456789abcdef0123456789abcdef"
	future := []byte("version: 2\nid: " + id + "\ntitle: Future\n")
	writeLibraryFiles(t, s, map[string][]byte{"maps/" + id + "/map.yml": future})
	before := mainRevOf(t, s)

	if _, err := s.RefreshMap(id); !errors.Is(err, ErrMapReadOnly) {
		t.Fatalf("RefreshMap future = %v, want ErrMapReadOnly", err)
	}
	if after := mainRevOf(t, s); after != before {
		t.Fatalf("RefreshMap changed the Library: %s -> %s", before, after)
	}
	if got := readLibraryPath(t, s, "maps/"+id+"/map.yml"); string(got) != string(future) {
		t.Fatalf("map.yml changed: %q", got)
	}
}

func TestRefreshNotFound(t *testing.T) {
	s, _ := noteService(t)
	if _, err := s.RefreshMap("../notes"); !errors.Is(err, ErrMapNotFound) {
		t.Fatalf("RefreshMap traversal = %v", err)
	}
	if _, err := s.RefreshMap("0123456789abcdef0123456789abcdef"); !errors.Is(err, ErrMapNotFound) {
		t.Fatalf("RefreshMap unknown = %v", err)
	}
}

func TestCreateMapSurvivesRemovedSite(t *testing.T) {
	s := newService(t, t.TempDir())
	if _, err := s.CreateLibrary(); err != nil {
		t.Fatal(err)
	}
	site := addMapSite(t, s, mapSiteFiles())
	if err := s.RemoveSite(site.ID); err != nil {
		t.Fatal(err)
	}
	view, err := s.CreateMap(MapCreate{
		Title: "Orphan",
		Scope: maps.Scope{Sites: []maps.SiteScope{{SiteID: site.ID}}},
	})
	if err != nil {
		t.Fatalf("CreateMap with a removed site = %v, want success", err)
	}
	if view.Title != "Orphan" || len(view.Diagnostics) != 1 ||
		!strings.Contains(view.Diagnostics[0], site.ID) {
		t.Fatalf("view = %+v, want one diagnostic naming site %s", view, site.ID)
	}
}
