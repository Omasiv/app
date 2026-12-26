package maps

import (
	"context"
	"errors"
	"io/fs"
	"math"
	"strings"
	"testing"
)

// libraryWithMap is a Library with one tagged note, and a map of it.
func libraryWithMap(t *testing.T) (*fakeStore, View) {
	t.Helper()
	s := newStore(nil)
	view, err := Create(context.Background(), s,
		NewMap{Title: "Editing", Scope: postScope}, storeAt)
	if err != nil {
		t.Fatal(err)
	}
	return s, view
}

// editAt applies ops to the map at its current revision, failing the test on error.
func editAt(t *testing.T, tg *fakeStore, view View, ops ...Op) View {
	t.Helper()
	next, err := Edit(context.Background(), tg, view.ID, view.Revision, ops, storeAt)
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

func noteKeyOf(t *testing.T, v View) string {
	t.Helper()
	return noteNodeOf(t, v).Key
}

func TestEditAddPlannedNode(t *testing.T) {
	tg, view := libraryWithMap(t)
	next := editAt(t, tg, view, Op{Name: "addNode", Node: planNode("Idea")})
	keys := manualPlanKeys(next)
	if len(keys) != 1 || !strings.HasPrefix(keys[0], "plan:") {
		t.Fatalf("manual plan nodes = %v", keys)
	}
}

// nodeOf is the node of v with key.
func nodeOf(t *testing.T, v View, key string) GraphNode {
	t.Helper()
	for _, n := range v.Graph.Nodes {
		if n.Key == key {
			return n
		}
	}
	t.Fatalf("no node %q on the map", key)
	return GraphNode{}
}

func TestEditPlacesNodesInTheSameCommit(t *testing.T) {
	tg, view := libraryWithMap(t)
	note := noteKeyOf(t, view)
	next := editAt(t, tg, view,
		Op{Name: "placeNode", Key: note, Place: &Position{X: 5, Y: 6}},
		Op{Name: "addNode", Node: &Node{Key: "plan:a", Type: Plan, Title: "Idea"}, Place: &Position{X: 7, Y: 8}},
		Op{Name: "addEdge", Edge: &Edge{From: note, To: "plan:a"}})
	if n := nodeOf(t, next, note); n.X == nil || *n.X != 5 || *n.Y != 6 {
		t.Fatalf("the note is at %v, %v", n.X, n.Y)
	}
	if n := nodeOf(t, next, "plan:a"); n.X == nil || *n.X != 7 || *n.Y != 8 {
		t.Fatalf("the idea is at %v, %v", n.X, n.Y)
	}
	gone := editAt(t, tg, next, Op{Name: "removeNode", Key: "plan:a"})
	again := editAt(t, tg, gone, Op{Name: "addNode", Node: &Node{Key: "plan:a", Type: Plan, Title: "Idea"}})
	if n := nodeOf(t, again, "plan:a"); n.X != nil {
		t.Fatal("a removed idea left its place behind")
	}
	for name, op := range map[string]Op{
		"no place":     {Name: "placeNode", Key: note},
		"unknown key":  {Name: "placeNode", Key: "x", Place: &Position{}},
		"not a number": {Name: "placeNode", Key: note, Place: &Position{X: math.NaN()}},
	} {
		if _, err := Edit(context.Background(), tg, again.ID, again.Revision, []Op{op}, storeAt); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: err = %v, want ErrInvalid", name, err)
		}
	}
}

func TestEditGivesAWebAddressTheKeyOfDiscovery(t *testing.T) {
	tg, view := libraryWithMap(t)
	next := editAt(t, tg, view, Op{Name: "addNode", Node: &Node{Type: URL, URL: "HTTPS://Example.com/a/#top"}})
	if n := nodeOf(t, next, "url:https://example.com/a"); !n.Manual {
		t.Fatal("the address is not the author's")
	}
	if _, err := Edit(context.Background(), tg, next.ID, next.Revision,
		[]Op{{Name: "addNode", Node: &Node{Type: URL}}}, storeAt); !errors.Is(err, ErrInvalid) {
		t.Fatalf("no address: err = %v, want ErrInvalid", err)
	}
}

func TestEditAddManualEdgeAndLabel(t *testing.T) {
	tg, view := libraryWithMap(t)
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
	tg, view := libraryWithMap(t)
	entry := noteKeyOf(t, view)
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
	tg, view := libraryWithMap(t)
	before := tg.commits
	_, err := Edit(context.Background(), tg, view.ID, "old-revision", []Op{{Name: "addNode", Node: planNode("X")}}, storeAt)
	if !errors.Is(err, ErrStale) {
		t.Fatalf("err = %v, want ErrStale", err)
	}
	if tg.commits != before {
		t.Fatal("a stale edit moved the branch")
	}
}

func TestEditInvalidOpWritesNothing(t *testing.T) {
	tg, view := libraryWithMap(t)
	before := tg.commits
	_, err := Edit(context.Background(), tg, view.ID, view.Revision,
		[]Op{{Name: "addNode", Node: planNode("fine")}, {Name: "removeEdge", Edge: &Edge{From: "plan:a", To: "plan:b"}}},
		storeAt)
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v, want ErrInvalid", err)
	}
	if tg.commits != before {
		t.Fatal("an invalid edit moved the branch; the first op must not be kept")
	}
}

func TestEditRemoveNodeRefusesDiscoveredAndDropsManualEdges(t *testing.T) {
	tg, view := libraryWithMap(t)
	entry := noteKeyOf(t, view)
	if _, err := Edit(context.Background(), tg, view.ID, view.Revision,
		[]Op{{Name: "removeNode", Key: entry}}, storeAt); !errors.Is(err, ErrInvalid) {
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
	tg, view := libraryWithMap(t)
	view = editAt(t, tg, view, Op{Name: "addNode", Node: planNode("A")}, Op{Name: "addNode", Node: planNode("B")})
	keys := manualPlanKeys(view)
	a, b := keys[0], keys[1]
	view = editAt(t, tg, view, Op{Name: "addEdge", Edge: &Edge{From: a, To: b, Kind: KindLink}})
	// Save a position for a, then relink a to a new key.
	view, err := SaveLayout(context.Background(), tg, view.ID, view.Revision,
		CanvasLayout{Positions: map[string]Position{a: {X: 7, Y: 8}}})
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
	tg, view := libraryWithMap(t)
	entry := noteKeyOf(t, view)
	edge := &Edge{From: entry, To: TagKey("go"), Kind: KindTag}
	view = editAt(t, tg, view, Op{Name: "annotateEdge", Edge: edge, Text: "keep this"})
	// The author draws both endpoints, so the edge can still be shown once discovery stops finding it.
	view = editAt(t, tg, view,
		Op{Name: "addNode", Node: &Node{Key: entry, Type: Note, Title: "Hello"}},
		Op{Name: "addNode", Node: &Node{Key: TagKey("go"), Type: Tag, Title: "go"}})
	// Narrow the scope so the tag edge is no longer discovered.
	view, err := UpdateScope(context.Background(), tg, view.ID, view.Revision, Scope{Library: LibraryScope{Saved: true}}, storeAt)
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
	s := newStore(fixtureFiles(t))
	view, err := Get(context.Background(), s, fixtureID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Edit(context.Background(), s, fixtureID, view.Revision,
		[]Op{{Name: "addNode", Node: planNode("New")}}, storeAt); err != nil {
		t.Fatal(err)
	}
	data, err := fs.ReadFile(s.files, "maps/"+fixtureID+"/map.yml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "# Mind map for the spring series.") || !strings.Contains(string(data), "x-layout: grid") {
		t.Fatalf("the edit lost the author's comments or unknown keys:\n%s", data)
	}
}

func TestEditOfAnUnsupportedMapIsReadOnly(t *testing.T) {
	const id = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	s := newStore(map[string][]byte{"maps/" + id + "/map.yml": []byte("version: 2\nid: " + id + "\n")})
	rev := revisionOf([]byte("version: 2\nid: "+id+"\n"), nil)
	_, err := Edit(context.Background(), s, id, rev, []Op{{Name: "addNode", Node: planNode("X")}}, storeAt)
	if !errors.Is(err, ErrReadOnly) {
		t.Fatalf("err = %v, want ErrReadOnly", err)
	}
}

func TestEditWithNoChangesMakesNoCommit(t *testing.T) {
	tg, view := libraryWithMap(t)
	before := tg.commits
	view = editAt(t, tg, view)
	if tg.commits != before {
		t.Fatal("an edit with no ops moved the branch")
	}
	if view.Revision == "" {
		t.Fatal("no revision")
	}
}

func TestRenderPutsNodesWhereTheScreenShowsThem(t *testing.T) {
	tg, view := libraryWithMap(t)
	r, err := RenderOf(context.Background(), tg, view.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.SVGWarnings) != 0 {
		t.Fatalf("warnings = %v: nodes without a saved position are in a grid", r.SVGWarnings)
	}
	places := Arrange(view.Graph)
	placed := view.Graph
	placed.Nodes = append([]GraphNode(nil), view.Graph.Nodes...)
	for i, n := range placed.Nodes {
		at := places[n.Key]
		placed.Nodes[i].X, placed.Nodes[i].Y = &at.X, &at.Y
	}
	if want, _ := RenderSVG(view.Title, placed); string(r.SVG) != string(want) {
		t.Fatal("the drawing is not the arranged map")
	}
}

func TestEditDraftPlanTurnsAnIdeaIntoItsEntry(t *testing.T) {
	tg, view := libraryWithMap(t)
	idea := planNode("Sauna")
	idea.Note = "Ask about the stove"
	view = editAt(t, tg, view, Op{Name: "addNode", Node: idea, Place: &Position{X: 7, Y: 8}}, Op{Name: "addNode", Node: planNode("B")})
	var a, b string
	for _, n := range view.Graph.Nodes {
		switch n.Title {
		case "Sauna":
			a = n.Key
		case "B":
			b = n.Key
		}
	}
	view = editAt(t, tg, view, Op{Name: "addEdge", Edge: &Edge{From: a, To: b, Kind: KindManual, Label: "after"}})
	entry := EntryKey("s1", "posts/sauna.md")
	view = editAt(t, tg, view, Op{Name: "draftPlan", Key: a, NewKey: entry, Text: "Building a sauna"})
	found := false
	for _, n := range view.Graph.Nodes {
		if n.Key == a {
			t.Fatal("the idea is still on the map")
		}
		if n.Key != entry {
			continue
		}
		found = true
		if n.Type != Entry || n.Title != "Building a sauna" || n.Note != "Ask about the stove" || n.X == nil || *n.X != 7 || *n.Y != 8 {
			t.Fatalf("the entry is %+v", n)
		}
		if n.Missing {
			t.Fatal("an entry of a site the map does not read is not known to be missing")
		}
	}
	if !found {
		t.Fatal("the entry is not on the map")
	}
	kept := false
	for _, e := range view.Graph.Edges {
		kept = kept || e.From == entry && e.To == b && e.Label == "after"
	}
	if !kept {
		t.Fatalf("the line did not follow: %+v", view.Graph.Edges)
	}

	for name, op := range map[string]Op{
		"not an idea":      {Name: "draftPlan", Key: entry, NewKey: EntryKey("s1", "posts/x.md")},
		"not to an entry":  {Name: "draftPlan", Key: b, NewKey: NoteKey("n")},
		"an idea gone":     {Name: "draftPlan", Key: PlanKey("gone"), NewKey: EntryKey("s1", "posts/x.md")},
		"an entry there":   {Name: "draftPlan", Key: b, NewKey: entry},
		"without an entry": {Name: "draftPlan", Key: b},
	} {
		if _, err := Edit(context.Background(), tg, view.ID, view.Revision, []Op{op}, storeAt); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	view = editAt(t, tg, view, Op{Name: "draftPlan", Key: b, NewKey: EntryKey("s1", "posts/b.md")})
	for _, n := range view.Graph.Nodes {
		if n.Key == EntryKey("s1", "posts/b.md") && n.Title != "B" {
			t.Fatalf("without a new title the idea's is kept, got %q", n.Title)
		}
	}
}

func TestMergeKnowsAnEntryIsMissingOnlyWhereItLooked(t *testing.T) {
	key := EntryKey("s1", "posts/a.md")
	for name, c := range map[string]struct {
		sites []SiteScope
		live  Titles
		want  bool
	}{
		"site not read":     {nil, nil, false},
		"another site read": {[]SiteScope{{SiteID: "s2"}}, nil, false},
		"some collections":  {[]SiteScope{{SiteID: "s1", Collections: []string{"notes"}}}, nil, false},
		"whole site, gone":  {[]SiteScope{{SiteID: "s1"}}, nil, true},
		"whole site, there": {[]SiteScope{{SiteID: "s1"}}, Titles{key: "A"}, false},
	} {
		m := MapFile{Scope: Scope{Sites: c.sites}, Nodes: []Node{{Key: key, Type: Entry, Title: "A"}}}
		g := Merge(m, Discovered{}, Layout{}, c.live)
		if len(g.Nodes) != 1 || g.Nodes[0].Missing != c.want {
			t.Errorf("%s: %+v", name, g.Nodes)
		}
	}
}
