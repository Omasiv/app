package api

import (
	"errors"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/omasiv/app/core/maps"
)

// editMap applies ops to map id at rev and fails the test on error.
func editMap(t *testing.T, s *Service, id, rev string, ops ...MapOp) MapView {
	t.Helper()
	got, err := s.EditMap(id, rev, ops)
	if err != nil {
		t.Fatalf("EditMap(%v) = %v", ops, err)
	}
	return got
}

// mapFileOf parses the map.yml of map id from the Library.
func mapFileOf(t *testing.T, s *Service, id string) maps.MapFile {
	t.Helper()
	m, err := maps.ParseMap(readLibraryPath(t, s, "maps/"+id+"/map.yml"))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// layoutOf parses the layout.yml of map id from the Library.
func layoutOf(t *testing.T, s *Service, id string) maps.Layout {
	t.Helper()
	l, err := maps.ParseLayout(readLibraryPath(t, s, "maps/"+id+"/layout.yml"))
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestEditAddPlannedNode(t *testing.T) {
	s, _ := noteService(t)
	created, err := s.CreateMap(MapCreate{Title: "Plans"})
	if err != nil {
		t.Fatal(err)
	}
	got := editMap(
		t,
		s,
		created.ID,
		created.Revision,
		MapOp{Op: "addNode", Node: &maps.Node{Type: maps.Plan, Title: "Draft intro"}},
	)

	if len(got.Graph.Nodes) != 1 {
		t.Fatalf("Nodes = %+v, want one", got.Graph.Nodes)
	}
	n := got.Graph.Nodes[0]
	if n.Type != maps.Plan || !n.Manual || n.Title != "Draft intro" {
		t.Fatalf("node = %+v", n)
	}
	if typ, ok := maps.TypeOf(n.Key); !ok || typ != maps.Plan || len(n.Key) != len("plan:")+32 {
		t.Fatalf("generated key = %q", n.Key)
	}
	if got.Revision == created.Revision {
		t.Fatal("Revision did not change after an edit")
	}
	if m := mapFileOf(t, s, created.ID); len(m.Nodes) != 1 || m.Nodes[0].Key != n.Key {
		t.Fatalf("map.yml nodes = %+v", m.Nodes)
	}
}

func TestEditAddManualEdgeAndLabel(t *testing.T) {
	s, _ := noteService(t)
	created, err := s.CreateMap(MapCreate{Title: "Edges"})
	if err != nil {
		t.Fatal(err)
	}
	a, b := maps.PlanKey("a"), maps.PlanKey("b")
	v := editMap(t, s, created.ID, created.Revision,
		MapOp{Op: "addNode", Node: &maps.Node{Key: a, Type: maps.Plan, Title: "A"}},
		MapOp{Op: "addNode", Node: &maps.Node{Key: b, Type: maps.Plan, Title: "B"}},
	)
	// The edge is asked to be a link; a hand-drawn edge is always manual.
	v = editMap(
		t,
		s,
		created.ID,
		v.Revision,
		MapOp{Op: "addEdge", Edge: &maps.Edge{From: a, To: b, Kind: maps.KindLink}},
	)
	edge, ok := graphEdge(v.Graph, a, b, maps.KindManual)
	if !ok || !edge.Manual {
		t.Fatalf("manual edge missing: %+v", v.Graph.Edges)
	}

	v = editMap(
		t,
		s,
		created.ID,
		v.Revision,
		MapOp{
			Op:   "annotateEdge",
			Edge: &maps.Edge{From: a, To: b, Kind: maps.KindManual},
			Text: "first",
		},
	)
	edge, _ = graphEdge(v.Graph, a, b, maps.KindManual)
	if edge.Label != "first" {
		t.Fatalf("label = %q, want first", edge.Label)
	}
	m := mapFileOf(t, s, created.ID)
	if len(m.Edges) != 1 || m.Edges[0].Label != "first" || len(m.Annotations) != 0 {
		t.Fatalf("map.yml edges = %+v annotations = %v", m.Edges, m.Annotations)
	}

	v = editMap(
		t,
		s,
		created.ID,
		v.Revision,
		MapOp{
			Op:   "annotateEdge",
			Edge: &maps.Edge{From: a, To: b, Kind: maps.KindManual},
			Text: "",
		},
	)
	edge, _ = graphEdge(v.Graph, a, b, maps.KindManual)
	if edge.Label != "" {
		t.Fatalf("label after empty text = %q, want none", edge.Label)
	}
}

func TestEditExcludeAndRestoreEdge(t *testing.T) {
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
	edge := maps.Edge{From: maps.NoteKey(a.ID), To: maps.NoteKey(b.ID), Kind: maps.KindNoteLink}

	v := editMap(t, s, created.ID, created.Revision, MapOp{Op: "excludeEdge", Edge: &edge})
	if _, ok := graphEdge(v.Graph, edge.From, edge.To, edge.Kind); ok {
		t.Fatal("excluded edge is still drawn")
	}
	if len(v.Graph.Excluded) != 1 || v.Graph.Excluded[0].ID() != edge.ID() {
		t.Fatalf("Excluded = %+v", v.Graph.Excluded)
	}
	if m := mapFileOf(t, s, created.ID); len(m.Exclusions) != 1 || m.Exclusions[0] != edge.ID() {
		t.Fatalf("Exclusions = %v", m.Exclusions)
	}

	// Excluding again changes nothing, so no commit is made.
	before := mainRevOf(t, s)
	again := editMap(t, s, created.ID, v.Revision, MapOp{Op: "excludeEdge", Edge: &edge})
	if after := mainRevOf(t, s); after != before {
		t.Fatalf("no-change edit moved main from %s to %s", before, after)
	}
	if again.Revision != v.Revision {
		t.Fatalf("no-change edit changed the revision")
	}

	v = editMap(t, s, created.ID, again.Revision, MapOp{Op: "restoreEdge", Edge: &edge})
	if _, ok := graphEdge(v.Graph, edge.From, edge.To, edge.Kind); !ok {
		t.Fatal("restored edge is not drawn")
	}
	if len(v.Graph.Excluded) != 0 {
		t.Fatalf("Excluded after restore = %+v", v.Graph.Excluded)
	}
	if m := mapFileOf(t, s, created.ID); len(m.Exclusions) != 0 {
		t.Fatalf("Exclusions after restore = %v", m.Exclusions)
	}
}

func TestEditStaleRevisionRejected(t *testing.T) {
	s, _ := noteService(t)
	created, err := s.CreateMap(MapCreate{Title: "Stale"})
	if err != nil {
		t.Fatal(err)
	}
	before := mainRevOf(t, s)
	_, err = s.EditMap(
		created.ID,
		"not-the-revision",
		[]MapOp{{Op: "addNode", Node: &maps.Node{Type: maps.Plan, Title: "x"}}},
	)
	if !errors.Is(err, ErrMapStale) {
		t.Fatalf("EditMap stale = %v, want ErrMapStale", err)
	}
	if after := mainRevOf(t, s); after != before {
		t.Fatalf("stale edit moved main from %s to %s", before, after)
	}
	if m := mapFileOf(t, s, created.ID); len(m.Nodes) != 0 {
		t.Fatalf("stale edit wrote nodes: %+v", m.Nodes)
	}
}

func TestEditInvalidOpWritesNothing(t *testing.T) {
	ok := maps.PlanKey("ok")
	validFirst := MapOp{Op: "addNode", Node: &maps.Node{Key: ok, Type: maps.Plan, Title: "Fine"}}
	cases := []struct {
		name string
		ops  []MapOp
	}{
		{"unknown op", []MapOp{{Op: "explode"}}},
		{"addNode without node", []MapOp{{Op: "addNode"}}},
		{
			"addNode bad key prefix",
			[]MapOp{{Op: "addNode", Node: &maps.Node{Key: "bogus:x", Type: maps.Plan}}},
		},
		{
			"addNode key type mismatch",
			[]MapOp{{Op: "addNode", Node: &maps.Node{Key: maps.PlanKey("x"), Type: maps.Tag}}},
		},
		{
			"addNode empty key for non-plan",
			[]MapOp{{Op: "addNode", Node: &maps.Node{Type: maps.Tag, Title: "go"}}},
		},
		{
			"addNode duplicate key",
			[]MapOp{{Op: "addNode", Node: &maps.Node{Key: ok, Type: maps.Plan}}},
		},
		{
			"updateNode missing",
			[]MapOp{
				{Op: "updateNode", Node: &maps.Node{Key: maps.PlanKey("none"), Type: maps.Plan}},
			},
		},
		{"removeNode missing", []MapOp{{Op: "removeNode", Key: maps.PlanKey("none")}}},
		{"addEdge bad endpoint", []MapOp{{Op: "addEdge", Edge: &maps.Edge{From: "nope", To: ok}}}},
		{"addEdge duplicate", []MapOp{
			{Op: "addEdge", Edge: &maps.Edge{From: ok, To: maps.PlanKey("z")}},
			{Op: "addEdge", Edge: &maps.Edge{From: ok, To: maps.PlanKey("z")}},
		}},
		{
			"removeEdge missing",
			[]MapOp{{Op: "removeEdge", Edge: &maps.Edge{From: ok, To: maps.PlanKey("z")}}},
		},
		{
			"excludeEdge on a manual edge",
			[]MapOp{{Op: "excludeEdge", Edge: &maps.Edge{From: ok, To: ok, Kind: maps.KindManual}}},
		},
		{
			"excludeEdge without a kind",
			[]MapOp{{Op: "excludeEdge", Edge: &maps.Edge{From: ok, To: ok}}},
		},
		{
			"annotateEdge on a missing manual edge",
			[]MapOp{
				{
					Op:   "annotateEdge",
					Edge: &maps.Edge{From: ok, To: ok, Kind: maps.KindManual},
					Text: "x",
				},
			},
		},
		{
			"relinkNode missing old key",
			[]MapOp{{Op: "relinkNode", Key: maps.PlanKey("none"), NewKey: maps.PlanKey("new")}},
		},
		{
			"relinkNode changes type",
			[]MapOp{{Op: "relinkNode", Key: ok, NewKey: maps.TagKey("ok")}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _ := noteService(t)
			created, err := s.CreateMap(MapCreate{Title: "Invalid"})
			if err != nil {
				t.Fatal(err)
			}
			before := mainRevOf(t, s)
			_, err = s.EditMap(created.ID, created.Revision, append([]MapOp{validFirst}, c.ops...))
			if !errors.Is(err, ErrMapInvalid) {
				t.Fatalf("EditMap = %v, want ErrMapInvalid", err)
			}
			if after := mainRevOf(t, s); after != before {
				t.Fatalf("invalid edit moved main from %s to %s", before, after)
			}
			if m := mapFileOf(t, s, created.ID); len(m.Nodes) != 0 {
				t.Fatalf("invalid edit wrote a node from the valid op: %+v", m.Nodes)
			}
		})
	}
}

func TestEditRemoveNodeRejectsDiscovered(t *testing.T) {
	s, _ := noteService(t)
	a, err := s.CreateNote(NoteCreate{Title: "Alpha", Body: "alpha"})
	if err != nil {
		t.Fatal(err)
	}
	created, err := s.CreateMap(
		MapCreate{Title: "Discovered", Scope: maps.Scope{Library: maps.LibraryScope{Notes: true}}},
	)
	if err != nil {
		t.Fatal(err)
	}
	before := mainRevOf(t, s)
	_, err = s.EditMap(
		created.ID,
		created.Revision,
		[]MapOp{{Op: "removeNode", Key: maps.NoteKey(a.ID)}},
	)
	if !errors.Is(err, ErrMapInvalid) || !strings.Contains(err.Error(), "exclude") {
		t.Fatalf("removeNode discovered = %v, want ErrMapInvalid naming exclude", err)
	}
	if after := mainRevOf(t, s); after != before {
		t.Fatalf("rejected removeNode moved main")
	}
}

func TestEditRemoveNodeDropsManualEdges(t *testing.T) {
	s, _ := noteService(t)
	created, err := s.CreateMap(MapCreate{Title: "Remove"})
	if err != nil {
		t.Fatal(err)
	}
	old, other, third := maps.PlanKey("old"), maps.PlanKey("other"), maps.PlanKey("third")
	v := editMap(t, s, created.ID, created.Revision,
		MapOp{Op: "addNode", Node: &maps.Node{Key: old, Type: maps.Plan, Title: "Old"}},
		MapOp{Op: "addNode", Node: &maps.Node{Key: other, Type: maps.Plan, Title: "Other"}},
		MapOp{Op: "addNode", Node: &maps.Node{Key: third, Type: maps.Plan, Title: "Third"}},
		MapOp{Op: "addEdge", Edge: &maps.Edge{From: old, To: other}},
		MapOp{Op: "addEdge", Edge: &maps.Edge{From: other, To: third}},
	)
	v = editMap(t, s, created.ID, v.Revision, MapOp{Op: "removeNode", Key: old})
	m := mapFileOf(t, s, created.ID)
	if len(m.Nodes) != 2 || len(m.Edges) != 1 || m.Edges[0].From != other ||
		m.Edges[0].To != third {
		t.Fatalf("after removeNode nodes = %+v edges = %+v", m.Nodes, m.Edges)
	}
	if _, ok := graphNode(v.Graph, old); ok {
		t.Fatal("removed node is still drawn")
	}
}

func TestEditDismissEdge(t *testing.T) {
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
		MapCreate{Title: "Dismiss", Scope: maps.Scope{Library: maps.LibraryScope{Notes: true}}},
	)
	if err != nil {
		t.Fatal(err)
	}
	edge := maps.Edge{From: maps.NoteKey(a.ID), To: maps.NoteKey(b.ID), Kind: maps.KindNoteLink}
	v := editMap(
		t,
		s,
		created.ID,
		created.Revision,
		MapOp{Op: "annotateEdge", Edge: &edge, Text: "follow up"},
	)

	// The link goes away, so the annotated edge vanishes but stays drawn.
	body := "no link any more"
	if _, err := s.UpdateNote(a.ID, a.Revision, NoteEdit{Body: &body}); err != nil {
		t.Fatal(err)
	}
	if v, err = s.RefreshMap(created.ID); err != nil {
		t.Fatal(err)
	}
	if got, ok := graphEdge(v.Graph, edge.From, edge.To, edge.Kind); !ok || !got.Vanished {
		t.Fatalf("vanished edge before dismiss = %+v, %v", got, ok)
	}

	v = editMap(t, s, created.ID, v.Revision, MapOp{Op: "dismissEdge", Edge: &edge})
	if _, ok := graphEdge(v.Graph, edge.From, edge.To, edge.Kind); ok {
		t.Fatal("dismissed edge is still drawn")
	}
	m := mapFileOf(t, s, created.ID)
	if len(m.Dismissed) != 1 || m.Dismissed[0] != edge.ID() || len(m.Annotations) != 0 {
		t.Fatalf("Dismissed = %v, Annotations = %v", m.Dismissed, m.Annotations)
	}
}

func TestEditRelinkRewritesLayout(t *testing.T) {
	s, _ := noteService(t)
	created, err := s.CreateMap(MapCreate{Title: "Relink"})
	if err != nil {
		t.Fatal(err)
	}
	old, other, fresh := maps.PlanKey("old"), maps.PlanKey("other"), maps.PlanKey("new")
	v := editMap(
		t,
		s,
		created.ID,
		created.Revision,
		MapOp{Op: "addNode", Node: &maps.Node{Key: old, Type: maps.Plan, Title: "Old"}},
		MapOp{Op: "addNode", Node: &maps.Node{Key: other, Type: maps.Plan, Title: "Other"}},
		MapOp{Op: "addEdge", Edge: &maps.Edge{From: old, To: other}},
		MapOp{Op: "excludeEdge", Edge: &maps.Edge{From: old, To: other, Kind: maps.KindLink}},
		MapOp{
			Op:   "annotateEdge",
			Edge: &maps.Edge{From: old, To: other, Kind: maps.KindLink},
			Text: "note",
		},
		MapOp{Op: "dismissEdge", Edge: &maps.Edge{From: other, To: old, Kind: maps.KindLink}},
	)
	v, err = s.SaveMapLayout(created.ID, v.Revision, maps.Layout{
		Positions: map[string]maps.Position{old: {X: 1, Y: 2}, other: {X: 3, Y: 4}},
	})
	if err != nil {
		t.Fatal(err)
	}

	v = editMap(t, s, created.ID, v.Revision, MapOp{Op: "relinkNode", Key: old, NewKey: fresh})
	m := mapFileOf(t, s, created.ID)
	if len(m.Nodes) != 2 || m.Nodes[0].Key != fresh {
		t.Fatalf("nodes after relink = %+v", m.Nodes)
	}
	if len(m.Edges) != 1 || m.Edges[0].From != fresh || m.Edges[0].To != other {
		t.Fatalf("edges after relink = %+v", m.Edges)
	}
	if len(m.Exclusions) != 1 ||
		m.Exclusions[0] != (maps.Edge{From: fresh, To: other, Kind: maps.KindLink}).ID() {
		t.Fatalf("Exclusions after relink = %v", m.Exclusions)
	}
	if len(m.Dismissed) != 1 ||
		m.Dismissed[0] != (maps.Edge{From: other, To: fresh, Kind: maps.KindLink}).ID() {
		t.Fatalf("Dismissed after relink = %v", m.Dismissed)
	}
	if m.Annotations[(maps.Edge{From: fresh, To: other, Kind: maps.KindLink}).ID()] != "note" ||
		len(m.Annotations) != 1 {
		t.Fatalf("Annotations after relink = %v", m.Annotations)
	}
	l := layoutOf(t, s, created.ID)
	if p, ok := l.Positions[fresh]; !ok || p != (maps.Position{X: 1, Y: 2}) {
		t.Fatalf("layout at new key = %+v, %v", p, ok)
	}
	if _, ok := l.Positions[old]; ok {
		t.Fatal("layout still holds the old key")
	}
	if n, ok := graphNode(v.Graph, fresh); !ok || n.X == nil || *n.X != 1 {
		t.Fatalf("relinked node = %+v", n)
	}
}

func TestDraftPlanBecomesTheEntryNode(t *testing.T) {
	s, _ := noteService(t)
	created, err := s.CreateMap(MapCreate{Title: "Draft"})
	if err != nil {
		t.Fatal(err)
	}
	plan, other := maps.PlanKey("idea"), maps.PlanKey("other")
	entry := maps.EntryKey("site", "posts/2026-12-04-intro.md")
	v := editMap(
		t,
		s,
		created.ID,
		created.Revision,
		MapOp{Op: "addNode", Node: &maps.Node{Key: plan, Type: maps.Plan, Title: "Idea", Note: "keep"}},
		MapOp{Op: "addNode", Node: &maps.Node{Key: other, Type: maps.Plan, Title: "Other"}},
		MapOp{Op: "addEdge", Edge: &maps.Edge{From: plan, To: other}},
	)
	v, err = s.SaveMapLayout(created.ID, v.Revision, maps.Layout{
		Positions: map[string]maps.Position{plan: {X: 5, Y: 6}},
	})
	if err != nil {
		t.Fatal(err)
	}

	v = editMap(t, s, created.ID, v.Revision, MapOp{
		Op: "draftPlan", Key: plan, NewKey: entry, Text: "Intro draft",
	})
	m := mapFileOf(t, s, created.ID)
	n, ok := graphNode(v.Graph, entry)
	if !ok || n.Type != maps.Entry || n.Title != "Intro draft" || n.Note != "keep" {
		t.Fatalf("drafted node = %+v, %v", n, ok)
	}
	if _, still := graphNode(v.Graph, plan); still {
		t.Fatal("the planned key is still on the graph")
	}
	if len(m.Edges) != 1 || m.Edges[0].From != entry || m.Edges[0].To != other {
		t.Fatalf("edges after draft = %+v", m.Edges)
	}
	if p, ok := layoutOf(t, s, created.ID).Positions[entry]; !ok || p != (maps.Position{X: 5, Y: 6}) {
		t.Fatalf("layout at entry key = %+v, %v", p, ok)
	}
}

func TestDraftPlanRefusesWrongKinds(t *testing.T) {
	s, _ := noteService(t)
	created, err := s.CreateMap(MapCreate{Title: "Refuse"})
	if err != nil {
		t.Fatal(err)
	}
	plan, tag := maps.PlanKey("idea"), maps.TagKey("ok")
	entry := maps.EntryKey("site", "posts/a.md")
	v := editMap(t, s, created.ID, created.Revision,
		MapOp{Op: "addNode", Node: &maps.Node{Key: plan, Type: maps.Plan, Title: "Idea"}},
		MapOp{Op: "addNode", Node: &maps.Node{Key: tag, Type: maps.Tag, Title: "ok"}},
	)
	for _, tc := range []struct {
		name string
		op   MapOp
	}{
		{"source is not a planned node", MapOp{Op: "draftPlan", Key: tag, NewKey: entry}},
		{"target is not an entry", MapOp{Op: "draftPlan", Key: plan, NewKey: maps.TagKey("x")}},
		{"missing planned node", MapOp{Op: "draftPlan", Key: maps.PlanKey("none"), NewKey: entry}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := s.EditMap(created.ID, v.Revision, []MapOp{tc.op}); err == nil {
				t.Fatal("expected the op to be refused")
			}
		})
	}
}

func TestEditGoldenKeepsComments(t *testing.T) {
	s, _ := noteService(t)
	const id = "0123456789abcdef0123456789abcdef"
	src := []byte(`# Mind map for the spring series.
# Hand-edit freely; the app keeps these comments.
version: 1
id: 0123456789abcdef0123456789abcdef
title: Spring series # shown in the Maps list
purpose: How the posts connect
created: 2026-11-27T10:30:00Z
updated: 2026-11-27T10:30:00Z
# What discovery scans.
scope:
  sites: []
  library:
    notes: false
    saved: false
  tags: []
  seeds: []
nodes:
  - key: plan:intro
    type: plan
    title: Intro
edges: []
exclusions: []
dismissed: []
annotations: {}
# A key from a newer hand edit; the app must leave it alone.
x-layout: grid
`)
	writeLibraryFiles(t, s, map[string][]byte{"maps/" + id + "/map.yml": src})
	rev := mapRevision(src, nil)

	v, err := s.EditMap(
		id,
		rev,
		[]MapOp{
			{
				Op:   "addNode",
				Node: &maps.Node{Key: maps.PlanKey("p1"), Type: maps.Plan, Title: "Planned"},
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if v.Revision == rev {
		t.Fatal("Revision did not change")
	}
	got := readLibraryPath(t, s, "maps/"+id+"/map.yml")
	want, err := os.ReadFile("testdata/edit_commented.golden.yml")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("edited map.yml differs from golden:\n%s", got)
	}
}

func TestSaveLayoutLeavesMapYMLUntouched(t *testing.T) {
	s, _ := noteService(t)
	created, err := s.CreateMap(MapCreate{Title: "Layout"})
	if err != nil {
		t.Fatal(err)
	}
	mapBefore := readLibraryPath(t, s, "maps/"+created.ID+"/map.yml")
	v, err := s.SaveMapLayout(created.ID, created.Revision, maps.Layout{
		Positions: map[string]maps.Position{maps.PlanKey("x"): {X: 3, Y: 4}},
		View:      maps.View{X: 1, Y: 2, Zoom: 1.5},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := readLibraryPath(t, s, "maps/"+created.ID+"/map.yml"); string(
		got,
	) != string(
		mapBefore,
	) {
		t.Fatal("SaveMapLayout changed map.yml")
	}
	l := layoutOf(t, s, created.ID)
	if l.Version != maps.SupportedVersion ||
		l.Positions[maps.PlanKey("x")] != (maps.Position{X: 3, Y: 4}) ||
		l.View.Zoom != 1.5 {
		t.Fatalf("stored layout = %+v", l)
	}
	if v.Revision == created.Revision {
		t.Fatal("Revision did not change")
	}
}

func TestSaveLayoutRejectsNonFinite(t *testing.T) {
	s, _ := noteService(t)
	created, err := s.CreateMap(MapCreate{Title: "NaN"})
	if err != nil {
		t.Fatal(err)
	}
	before := mainRevOf(t, s)
	_, err = s.SaveMapLayout(created.ID, created.Revision, maps.Layout{
		Positions: map[string]maps.Position{maps.PlanKey("x"): {X: math.NaN(), Y: 1}},
	})
	if !errors.Is(err, ErrMapInvalid) {
		t.Fatalf("SaveMapLayout NaN = %v, want ErrMapInvalid", err)
	}
	if after := mainRevOf(t, s); after != before {
		t.Fatal("rejected layout moved main")
	}
}

func TestSaveLayoutMergesPositions(t *testing.T) {
	s, _ := noteService(t)
	created, err := s.CreateMap(MapCreate{Title: "Merge"})
	if err != nil {
		t.Fatal(err)
	}
	a, b := maps.PlanKey("a"), maps.PlanKey("b")
	v, err := s.SaveMapLayout(created.ID, created.Revision, maps.Layout{
		Positions: map[string]maps.Position{a: {X: 1, Y: 1}, b: {X: 2, Y: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	// A save that mentions only a: b, which is absent from it, keeps its position.
	v, err = s.SaveMapLayout(created.ID, v.Revision, maps.Layout{
		Positions: map[string]maps.Position{a: {X: 9, Y: 9}},
	})
	if err != nil {
		t.Fatal(err)
	}
	l := layoutOf(t, s, created.ID)
	if l.Positions[b] != (maps.Position{X: 2, Y: 2}) {
		t.Fatalf("absent key b = %+v, want kept at 2,2", l.Positions[b])
	}
	if l.Positions[a] != (maps.Position{X: 9, Y: 9}) {
		t.Fatalf("incoming a = %+v, want 9,9", l.Positions[a])
	}
	if v.Revision == created.Revision {
		t.Fatal("merged save did not commit")
	}
}

func TestSaveLayoutIdenticalMergedLayoutMakesNoCommit(t *testing.T) {
	s, _ := noteService(t)
	created, err := s.CreateMap(MapCreate{Title: "Same"})
	if err != nil {
		t.Fatal(err)
	}
	a := maps.PlanKey("a")
	v, err := s.SaveMapLayout(created.ID, created.Revision, maps.Layout{
		Positions: map[string]maps.Position{a: {X: 1, Y: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	// Sending a's position again, with nothing else, merges to what is stored: no commit.
	again, err := s.SaveMapLayout(created.ID, v.Revision, maps.Layout{
		Positions: map[string]maps.Position{a: {X: 1, Y: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if again.Revision != v.Revision {
		t.Fatalf("revision moved for an identical layout: %s -> %s", v.Revision, again.Revision)
	}
}

func TestUpdateScopeRefreshes(t *testing.T) {
	s, _ := noteService(t)
	b, err := s.CreateNote(NoteCreate{Title: "Beta", Body: "beta"})
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.CreateNote(NoteCreate{Title: "Alpha", Body: "alpha"})
	if err != nil {
		t.Fatal(err)
	}
	created, err := s.CreateMap(MapCreate{Title: "Scoped"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := graphNode(created.Graph, maps.NoteKey(a.ID)); ok {
		t.Fatal("note drawn before the scope selects notes")
	}

	v, err := s.UpdateMapScope(
		created.ID,
		created.Revision,
		maps.Scope{Library: maps.LibraryScope{Notes: true}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !v.Scope.Library.Notes {
		t.Fatalf("Scope = %+v", v.Scope)
	}
	for _, n := range []string{a.ID, b.ID} {
		if _, ok := graphNode(v.Graph, maps.NoteKey(n)); !ok {
			t.Fatalf("refresh did not draw note %s: %+v", n, v.Graph.Nodes)
		}
	}
	if m := mapFileOf(t, s, created.ID); !m.Scope.Library.Notes {
		t.Fatalf("map.yml scope = %+v", m.Scope)
	}

	if _, err := s.UpdateMapScope(created.ID, created.Revision, maps.Scope{}); !errors.Is(
		err,
		ErrMapStale,
	) {
		t.Fatalf("UpdateMapScope stale = %v, want ErrMapStale", err)
	}
}

func TestEditUnsupportedVersionReadOnly(t *testing.T) {
	s, _ := noteService(t)
	const id = "0123456789abcdef0123456789abcdef"
	future := []byte("version: 2\nid: " + id + "\ntitle: Future\n")
	writeLibraryFiles(t, s, map[string][]byte{"maps/" + id + "/map.yml": future})
	before := mainRevOf(t, s)

	_, err := s.EditMap(
		id,
		mapRevision(future, nil),
		[]MapOp{{Op: "addNode", Node: &maps.Node{Type: maps.Plan, Title: "x"}}},
	)
	if !errors.Is(err, ErrMapReadOnly) {
		t.Fatalf("EditMap future = %v, want ErrMapReadOnly", err)
	}
	if _, err := s.SaveMapLayout(id, mapRevision(future, nil), maps.Layout{}); !errors.Is(
		err,
		ErrMapReadOnly,
	) {
		t.Fatalf("SaveMapLayout future = %v, want ErrMapReadOnly", err)
	}
	if after := mainRevOf(t, s); after != before {
		t.Fatalf("edit changed the Library: %s -> %s", before, after)
	}
	if got := readLibraryPath(t, s, "maps/"+id+"/map.yml"); string(got) != string(future) {
		t.Fatalf("map.yml changed: %q", got)
	}
}
