package maps

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"testing"
)

// editSiteWithMap is a site with one tagged post, and a posts map of it.
func editSiteWithMap(t *testing.T) (*Target, View) {
	t.Helper()
	s := storeSite(t, nil)
	view, err := Create(context.Background(), Target{Site: s}, storeSnap(t, s),
		NewMap{Title: "Editing", Scope: Scope{Collections: []string{"posts"}}}, storeAuthor, storeAt)
	if err != nil {
		t.Fatal(err)
	}
	return &Target{Site: s}, view
}

// editAt applies ops to the map at its current revision, failing the test on error.
func editAt(t *testing.T, tg *Target, view View, ops ...Op) View {
	t.Helper()
	next, err := Edit(context.Background(), *tg, storeSnap(t, tg.Site), view.ID, view.Revision, ops, storeAuthor, storeAt)
	if err != nil {
		t.Fatalf("Edit(%v): %v", ops, err)
	}
	return next
}

func planNode(title string) *Node {
	return &Node{Type: Plan, Title: title}
}

// manualPlanKeys are the keys of the plan nodes the author added.
func manualPlanKeys(v View) []string {
	var out []string
	for _, n := range v.Graph.Nodes {
		if n.Manual && n.Type == Plan {
			out = append(out, n.Key)
		}
	}
	return out
}

func entryKeyOf(t *testing.T, v View) string {
	t.Helper()
	return entryNodeOf(t, v).Key
}

func TestEditAddPlannedNode(t *testing.T) {
	tg, view := editSiteWithMap(t)
	next := editAt(t, tg, view, Op{Name: "addNode", Node: planNode("Idea")})
	keys := manualPlanKeys(next)
	if len(keys) != 1 || !strings.HasPrefix(keys[0], "plan:") {
		t.Fatalf("manual plan nodes = %v", keys)
	}
}

func TestEditAddManualEdgeAndLabel(t *testing.T) {
	tg, view := editSiteWithMap(t)
	view = editAt(t, tg, view, Op{Name: "addNode", Node: planNode("A")}, Op{Name: "addNode", Node: planNode("B")})
	keys := manualPlanKeys(view)
	a, b := keys[0], keys[1]
	view = editAt(t, tg, view,
		Op{Name: "addEdge", Edge: &Edge{From: a, To: b, Kind: KindLink}},
		Op{Name: "annotateEdge", Edge: &Edge{From: a, To: b, Kind: KindManual}, Text: "about"})
	found := false
	for _, e := range view.Graph.Edges {
		if e.From == a && e.To == b && e.Manual && e.Label == "about" {
			found = true
		}
	}
	if !found {
		t.Fatalf("the manual edge with its label is not drawn: %+v", view.Graph.Edges)
	}
}

func TestEditExcludeAndRestoreDiscoveredEdge(t *testing.T) {
	tg, view := editSiteWithMap(t)
	entry := entryKeyOf(t, view)
	edge := &Edge{From: entry, To: TagKey("go"), Kind: KindTag}
	view = editAt(t, tg, view, Op{Name: "excludeEdge", Edge: edge})
	if len(view.Graph.Excluded) != 1 {
		t.Fatalf("excluded = %+v", view.Graph.Excluded)
	}
	for _, e := range view.Graph.Edges {
		if e.Kind == KindTag {
			t.Fatal("an excluded edge is still drawn")
		}
	}
	view = editAt(t, tg, view, Op{Name: "restoreEdge", Edge: edge})
	if len(view.Graph.Excluded) != 0 {
		t.Fatalf("after restore, excluded = %+v", view.Graph.Excluded)
	}
}

func TestEditStaleRevisionRejected(t *testing.T) {
	tg, view := editSiteWithMap(t)
	before := storeSnap(t, tg.Site).Rev
	_, err := Edit(context.Background(), *tg, storeSnap(t, tg.Site), view.ID, "old-revision", []Op{{Name: "addNode", Node: planNode("X")}}, storeAuthor, storeAt)
	if !errors.Is(err, ErrStale) {
		t.Fatalf("err = %v, want ErrStale", err)
	}
	if storeSnap(t, tg.Site).Rev != before {
		t.Fatal("a stale edit moved the branch")
	}
}

func TestEditInvalidOpWritesNothing(t *testing.T) {
	tg, view := editSiteWithMap(t)
	before := storeSnap(t, tg.Site).Rev
	_, err := Edit(context.Background(), *tg, storeSnap(t, tg.Site), view.ID, view.Revision,
		[]Op{{Name: "addNode", Node: planNode("fine")}, {Name: "removeEdge", Edge: &Edge{From: "plan:a", To: "plan:b"}}},
		storeAuthor, storeAt)
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v, want ErrInvalid", err)
	}
	if storeSnap(t, tg.Site).Rev != before {
		t.Fatal("an invalid edit moved the branch; the first op must not be kept")
	}
}

func TestEditRemoveNodeRefusesDiscoveredAndDropsManualEdges(t *testing.T) {
	tg, view := editSiteWithMap(t)
	entry := entryKeyOf(t, view)
	if _, err := Edit(context.Background(), *tg, storeSnap(t, tg.Site), view.ID, view.Revision,
		[]Op{{Name: "removeNode", Key: entry}}, storeAuthor, storeAt); !errors.Is(err, ErrInvalid) {
		t.Fatalf("removing a discovered node: err = %v, want ErrInvalid", err)
	}
	view = editAt(t, tg, view, Op{Name: "addNode", Node: planNode("A")}, Op{Name: "addNode", Node: planNode("B")})
	keys := manualPlanKeys(view)
	view = editAt(t, tg, view,
		Op{Name: "addEdge", Edge: &Edge{From: keys[0], To: keys[1], Kind: KindLink}},
		Op{Name: "removeNode", Key: keys[0]})
	for _, e := range view.Graph.Edges {
		if e.Manual {
			t.Fatalf("a manual edge of a removed node is still drawn: %+v", e)
		}
	}
}

func TestEditRelinkMovesEverythingThatNamesTheNode(t *testing.T) {
	tg, view := editSiteWithMap(t)
	view = editAt(t, tg, view, Op{Name: "addNode", Node: planNode("A")}, Op{Name: "addNode", Node: planNode("B")})
	keys := manualPlanKeys(view)
	a, b := keys[0], keys[1]
	view = editAt(t, tg, view, Op{Name: "addEdge", Edge: &Edge{From: a, To: b, Kind: KindLink}})
	// Save a position for a, then relink a to a new key.
	view, err := SaveLayout(context.Background(), *tg, storeSnap(t, tg.Site), view.ID, view.Revision,
		CanvasLayout{Positions: map[string]Position{a: {X: 7, Y: 8}}}, storeAuthor)
	if err != nil {
		t.Fatal(err)
	}
	newKey := PlanKey("0123456789abcdef0123456789abcdef")
	view = editAt(t, tg, view, Op{Name: "relinkNode", Key: a, NewKey: newKey})
	var moved bool
	for _, n := range view.Graph.Nodes {
		if n.Key == newKey && n.X != nil && *n.X == 7 {
			moved = true
		}
		if n.Key == a {
			t.Fatal("the old key is still on the map")
		}
	}
	if !moved {
		t.Fatalf("the position did not follow the node: %+v", view.Graph.Nodes)
	}
	for _, e := range view.Graph.Edges {
		if e.From == a {
			t.Fatal("an edge still names the old key")
		}
	}
}

func TestEditDismissesAVanishedAnnotatedEdge(t *testing.T) {
	tg, view := editSiteWithMap(t)
	entry := entryKeyOf(t, view)
	edge := &Edge{From: entry, To: TagKey("go"), Kind: KindTag}
	view = editAt(t, tg, view, Op{Name: "annotateEdge", Edge: edge, Text: "keep this"})
	// The author draws both endpoints, so the edge can still be shown once discovery stops finding it.
	view = editAt(t, tg, view,
		Op{Name: "addNode", Node: &Node{Key: entry, Type: Entry, Title: "Hello"}},
		Op{Name: "addNode", Node: &Node{Key: TagKey("go"), Type: Tag, Title: "go"}})
	// Narrow the scope so the tag edge is no longer discovered.
	view, err := UpdateScope(context.Background(), *tg, storeSnap(t, tg.Site), view.ID, view.Revision, Scope{Collections: []string{"guides"}}, storeAuthor, storeAt)
	if err != nil {
		t.Fatal(err)
	}
	vanished := false
	for _, e := range view.Graph.Edges {
		if e.Vanished {
			vanished = true
		}
	}
	if !vanished {
		t.Fatalf("the annotated edge is not shown as vanished: %+v", view.Graph.Edges)
	}
	view = editAt(t, tg, view, Op{Name: "dismissEdge", Edge: edge})
	for _, e := range view.Graph.Edges {
		if e.Vanished {
			t.Fatal("a dismissed edge is still shown")
		}
	}
}

func TestEditKeepsCommentsInTheFile(t *testing.T) {
	s := storeSite(t, fixtureFiles(t))
	view, err := Get(context.Background(), storeSnap(t, s), fixtureID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Edit(context.Background(), Target{Site: s}, storeSnap(t, s), fixtureID, view.Revision,
		[]Op{{Name: "addNode", Node: planNode("New")}}, storeAuthor, storeAt); err != nil {
		t.Fatal(err)
	}
	data, err := fs.ReadFile(storeSnap(t, s).Main, "maps/"+fixtureID+"/map.yml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "# Mind map for the spring series.") || !strings.Contains(string(data), "x-layout: grid") {
		t.Fatalf("the edit lost the author's comments or unknown keys:\n%s", data)
	}
}

func TestEditOfAnUnsupportedMapIsReadOnly(t *testing.T) {
	const id = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	s := storeSite(t, map[string][]byte{"maps/" + id + "/map.yml": []byte("version: 2\nid: " + id + "\n")})
	rev := revisionOf([]byte("version: 2\nid: "+id+"\n"), nil)
	_, err := Edit(context.Background(), Target{Site: s}, storeSnap(t, s), id, rev, []Op{{Name: "addNode", Node: planNode("X")}}, storeAuthor, storeAt)
	if !errors.Is(err, ErrReadOnly) {
		t.Fatalf("err = %v, want ErrReadOnly", err)
	}
}

func TestEditWithNoChangesMakesNoCommit(t *testing.T) {
	tg, view := editSiteWithMap(t)
	before := storeSnap(t, tg.Site).Rev
	view = editAt(t, tg, view)
	if storeSnap(t, tg.Site).Rev != before {
		t.Fatal("an edit with no ops moved the branch")
	}
	if view.Revision == "" {
		t.Fatal("no revision")
	}
}
