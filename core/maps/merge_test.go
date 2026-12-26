package maps

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// graphKeys returns the keys of g's nodes in order.
func graphKeys(g Graph) []string {
	out := make([]string, 0, len(g.Nodes))
	for _, n := range g.Nodes {
		out = append(out, n.Key)
	}
	return out
}

// edgeIDs returns the IDs of g's edges in order.
func edgeIDs(g Graph) []string {
	out := make([]string, 0, len(g.Edges))
	for _, e := range g.Edges {
		out = append(out, e.ID())
	}
	return out
}

func findNode(t *testing.T, g Graph, key string) GraphNode {
	t.Helper()
	for _, n := range g.Nodes {
		if n.Key == key {
			return n
		}
	}
	t.Fatalf("node %q not in graph; have %v", key, graphKeys(g))
	return GraphNode{}
}

func findEdge(t *testing.T, g Graph, id string) GraphEdge {
	t.Helper()
	for _, e := range g.Edges {
		if e.ID() == id {
			return e
		}
	}
	t.Fatalf("edge %q not in graph; have %v", id, edgeIDs(g))
	return GraphEdge{}
}

func TestMergeUnionsManualAndDiscovered(t *testing.T) {
	a, b := EntryKey("s", "a.md"), EntryKey("s", "b.md")
	d := Discovered{
		Version: SupportedVersion,
		Nodes: []Node{
			{Key: a, Type: Entry, Title: "A"},
			{Key: b, Type: Entry, Title: "B"},
			{Key: TagKey("go"), Type: Tag, Title: "go"},
		},
		Edges: []Edge{
			{From: a, To: b, Kind: KindLink, Reason: "links to this entry"},
			{From: a, To: TagKey("go"), Kind: KindTag, Reason: `tagged "go"`},
		},
	}
	m := MapFile{
		Nodes: []Node{{Key: PlanKey("p1"), Type: Plan, Title: "Idea", Note: "draft"}},
		Edges: []Edge{{From: PlanKey("p1"), To: a, Kind: KindManual}},
	}
	live := Titles{a: "A renamed", b: "B", TagKey("go"): "go"}

	g := Merge(m, d, Layout{}, live)

	wantKeys := []string{a, b, PlanKey("p1"), TagKey("go")}
	if got := graphKeys(g); !reflect.DeepEqual(got, wantKeys) {
		t.Fatalf("node keys = %v, want %v", got, wantKeys)
	}
	wantEdges := []string{
		a + "|" + b + "|link",
		a + "|" + TagKey("go") + "|tag",
		PlanKey("p1") + "|" + a + "|manual",
	}
	if got := edgeIDs(g); !reflect.DeepEqual(got, wantEdges) {
		t.Fatalf("edge IDs = %v, want %v", got, wantEdges)
	}
	if got := findNode(t, g, a).Title; got != "A renamed" {
		t.Errorf("entry title = %q, want live title %q", got, "A renamed")
	}
	plan := findNode(t, g, PlanKey("p1"))
	if !plan.Manual || plan.Note != "draft" || plan.Missing {
		t.Errorf("plan node = %+v, want manual with note %q and not missing", plan, "draft")
	}
	if findNode(t, g, TagKey("go")).Manual {
		t.Errorf("tag node marked manual, want discovered")
	}
	manual := findEdge(t, g, PlanKey("p1")+"|"+a+"|manual")
	if !manual.Manual || manual.Kind != KindManual {
		t.Errorf("manual edge = %+v, want Manual true and kind manual", manual)
	}
	if findEdge(t, g, a+"|"+b+"|link").Manual {
		t.Errorf("discovered edge marked manual")
	}
	if g.Truncated || len(g.Warnings) != 0 {
		t.Errorf("Truncated=%v Warnings=%v, want false and none", g.Truncated, g.Warnings)
	}
}

func TestMergeHidesExcludedEdge(t *testing.T) {
	a, b, c := EntryKey("s", "a.md"), EntryKey("s", "b.md"), EntryKey("s", "c.md")
	d := Discovered{
		Version: SupportedVersion,
		Nodes: []Node{
			{Key: a, Type: Entry, Title: "A"},
			{Key: b, Type: Entry, Title: "B"},
			{Key: c, Type: Entry, Title: "C"},
		},
		Edges: []Edge{
			{From: a, To: b, Kind: KindLink, Reason: "links to this entry"},
			{From: a, To: c, Kind: KindLink, Reason: "links to this entry"},
		},
	}
	m := MapFile{Exclusions: []string{a + "|" + b + "|link"}}

	g := Merge(m, d, Layout{}, nil)

	if got, want := edgeIDs(g), []string{a + "|" + c + "|link"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("edge IDs = %v, want %v", got, want)
	}
	if len(g.Excluded) != 1 {
		t.Fatalf("Excluded = %+v, want one edge", g.Excluded)
	}
	if got := g.Excluded[0]; got.From != a || got.To != b || got.Kind != KindLink {
		t.Errorf("Excluded[0] = %+v, want %s -> %s link", got, a, b)
	}
}

func TestMergeKeepsAnnotatedVanishedEdge(t *testing.T) {
	a, b := EntryKey("s", "a.md"), EntryKey("s", "b.md")
	d := Discovered{
		Version: SupportedVersion,
		Nodes:   []Node{{Key: a, Type: Entry, Title: "A"}, {Key: b, Type: Entry, Title: "B"}},
	}
	id := a + "|" + b + "|link"
	m := MapFile{Annotations: map[string]string{id: "reviewed"}}
	live := Titles{a: "A", b: "B"}

	g := Merge(m, d, Layout{}, live)

	e := findEdge(t, g, id)
	if !e.Vanished || !e.Annotated {
		t.Errorf("edge = %+v, want Vanished and Annotated", e)
	}
	if e.Label != "reviewed" {
		t.Errorf("label = %q, want %q", e.Label, "reviewed")
	}
	if e.From != a || e.To != b || e.Kind != KindLink {
		t.Errorf("edge = %+v, want %s -> %s link rebuilt from its ID", e.Edge, a, b)
	}
	if got, want := VanishedAnnotated(m, d), []string{id}; !reflect.DeepEqual(got, want) {
		t.Errorf("VanishedAnnotated = %v, want %v", got, want)
	}
}

func TestMergeDropsUnannotatedVanishedEdge(t *testing.T) {
	a, b := EntryKey("s", "a.md"), EntryKey("s", "b.md")
	nodes := []Node{{Key: a, Type: Entry, Title: "A"}, {Key: b, Type: Entry, Title: "B"}}
	edge := Edge{From: a, To: b, Kind: KindLink, Reason: "links to this entry"}

	before := Merge(
		MapFile{},
		Discovered{Version: SupportedVersion, Nodes: nodes, Edges: []Edge{edge}},
		Layout{},
		nil,
	)
	if got := edgeIDs(before); len(got) != 1 {
		t.Fatalf("before refresh edge IDs = %v, want the discovered edge", got)
	}

	after := Discovered{Version: SupportedVersion, Nodes: nodes}
	g := Merge(MapFile{}, after, Layout{}, nil)
	if len(g.Edges) != 0 {
		t.Errorf("edges after refresh = %v, want none", edgeIDs(g))
	}
	if got := VanishedAnnotated(MapFile{}, after); len(got) != 0 {
		t.Errorf("VanishedAnnotated = %v, want none", got)
	}
}

func TestMergeDismissedVanishedEdgeGone(t *testing.T) {
	a, b := EntryKey("s", "a.md"), EntryKey("s", "b.md")
	d := Discovered{
		Version: SupportedVersion,
		Nodes:   []Node{{Key: a, Type: Entry, Title: "A"}, {Key: b, Type: Entry, Title: "B"}},
	}
	id := a + "|" + b + "|link"
	m := MapFile{
		Annotations: map[string]string{id: "reviewed"},
		Dismissed:   []string{id},
	}

	g := Merge(m, d, Layout{}, nil)

	if len(g.Edges) != 0 {
		t.Errorf("edges = %v, want the dismissed edge gone", edgeIDs(g))
	}
	if got := VanishedAnnotated(m, d); len(got) != 0 {
		t.Errorf("VanishedAnnotated = %v, want none", got)
	}
}

func TestMergeMissingNodeKeepsLastTitle(t *testing.T) {
	gone := EntryKey("s", "gone.md")
	m := MapFile{Scope: Scope{Sites: []SiteScope{{SiteID: "s"}}}, Nodes: []Node{
		{Key: gone, Type: Entry, Title: "Old title"},
		{Key: TagKey("go"), Type: Tag, Title: "go"},
	}}

	g := Merge(m, Discovered{Version: SupportedVersion}, Layout{}, Titles{})

	n := findNode(t, g, gone)
	if !n.Missing {
		t.Errorf("entry not in live titles: Missing = false, want true")
	}
	if n.Title != "Old title" {
		t.Errorf("Title = %q, want last stored title %q", n.Title, "Old title")
	}
	if !n.Manual {
		t.Errorf("manual node: Manual = false, want true")
	}
	if findNode(t, g, TagKey("go")).Missing {
		t.Errorf("tag node Missing = true, want false: tags are never missing")
	}
}

func TestMergeManualNodesOutsideScopeKept(t *testing.T) {
	outside := EntryKey("other", "x.md")
	m := MapFile{Nodes: []Node{{Key: outside, Type: Entry, Title: "Outside"}}}
	live := Titles{outside: "Outside"}

	g := Merge(m, Discovered{Version: SupportedVersion}, Layout{}, live)

	n := findNode(t, g, outside)
	if !n.Manual || n.Missing {
		t.Errorf("outside node = %+v, want manual and not missing", n)
	}
	if n.Title != "Outside" {
		t.Errorf("Title = %q, want %q", n.Title, "Outside")
	}
}

func TestMergeAppliesLayout(t *testing.T) {
	a, b := EntryKey("s", "a.md"), EntryKey("s", "b.md")
	d := Discovered{
		Version: SupportedVersion,
		Nodes:   []Node{{Key: a, Type: Entry, Title: "A"}, {Key: b, Type: Entry, Title: "B"}},
	}
	l := Layout{
		Version:   SupportedVersion,
		Positions: map[string]Position{a: {X: 1.5, Y: -2}},
		View:      CanvasView{X: 10, Y: 20, Zoom: 1.25},
	}

	g := Merge(MapFile{}, d, l, Titles{a: "A", b: "B"})

	na := findNode(t, g, a)
	if na.X == nil || na.Y == nil || *na.X != 1.5 || *na.Y != -2 {
		t.Errorf("positioned node X=%v Y=%v, want 1.5 and -2", na.X, na.Y)
	}
	nb := findNode(t, g, b)
	if nb.X != nil || nb.Y != nil {
		t.Errorf("unpositioned node X=%v Y=%v, want nil", nb.X, nb.Y)
	}
	if g.View != l.View {
		t.Errorf("View = %+v, want %+v", g.View, l.View)
	}
}

func TestMergeCapKeepsManualNodes(t *testing.T) {
	var discovered []Node
	for i := 0; i < MaxNodes+10; i++ {
		discovered = append(
			discovered,
			Node{Key: fmt.Sprintf("entry:s:n%04d", i), Type: Entry, Title: "n"},
		)
	}
	d := Discovered{Version: SupportedVersion, Nodes: discovered}
	m := MapFile{Nodes: []Node{
		{Key: PlanKey("p1"), Type: Plan, Title: "one"},
		{Key: PlanKey("p2"), Type: Plan, Title: "two"},
	}}

	g := Merge(m, d, Layout{}, nil)

	if len(g.Nodes) != MaxNodes {
		t.Fatalf("node count = %d, want %d", len(g.Nodes), MaxNodes)
	}
	if !g.Truncated {
		t.Errorf("Truncated = false, want true")
	}
	if len(g.Warnings) == 0 {
		t.Errorf("Warnings is empty, want a cap warning")
	}
	findNode(t, g, PlanKey("p1"))
	findNode(t, g, PlanKey("p2"))
	for _, dropped := range []string{"entry:s:n0509", "entry:s:n0498"} {
		for _, n := range g.Nodes {
			if n.Key == dropped {
				t.Errorf("node %q kept, want the largest keys dropped first", dropped)
			}
		}
	}
	findNode(t, g, "entry:s:n0497")
}

func TestMergeManualAloneOverCapWarns(t *testing.T) {
	var manual []Node
	for i := 0; i < MaxNodes+1; i++ {
		manual = append(manual, Node{Key: fmt.Sprintf("plan:p%04d", i), Type: Plan, Title: "p"})
	}

	g := Merge(MapFile{Nodes: manual}, Discovered{Version: SupportedVersion}, Layout{}, nil)

	if len(g.Nodes) != MaxNodes+1 {
		t.Errorf("node count = %d, want all %d manual nodes kept", len(g.Nodes), MaxNodes+1)
	}
	if len(g.Warnings) != 1 {
		t.Errorf("Warnings = %v, want one warning", g.Warnings)
	}
}

func TestMergeDropsEdgeWithoutEndpoint(t *testing.T) {
	a := EntryKey("s", "a.md")
	d := Discovered{Version: SupportedVersion, Nodes: []Node{{Key: a, Type: Entry, Title: "A"}}}
	m := MapFile{Edges: []Edge{{From: a, To: PlanKey("nowhere"), Kind: KindManual}}}

	g := Merge(m, d, Layout{}, nil)

	if len(g.Edges) != 0 {
		t.Errorf("edges = %v, want the edge to a missing node dropped", edgeIDs(g))
	}
	if len(g.Warnings) != 1 {
		t.Errorf("Warnings = %v, want one warning", g.Warnings)
	}
}

func TestVanishedAnnotatedSkipsExcluded(t *testing.T) {
	a, b := EntryKey("s", "a.md"), EntryKey("s", "b.md")
	id := a + "|" + b + "|link"
	m := MapFile{
		Annotations: map[string]string{id: "kept aside"},
		Exclusions:  []string{id},
	}
	d := Discovered{
		Version: SupportedVersion,
		Nodes:   []Node{{Key: a, Type: Entry, Title: "A"}, {Key: b, Type: Entry, Title: "B"}},
	}

	if got := VanishedAnnotated(m, d); len(got) != 0 {
		t.Errorf("VanishedAnnotated = %v, want none: an excluded edge must not reappear", got)
	}
	if g := Merge(m, d, Layout{}, nil); len(g.Edges) != 0 {
		t.Errorf("edges = %v, want the excluded vanished edge not drawn", edgeIDs(g))
	}
}

func TestVanishedAnnotatedSorted(t *testing.T) {
	m := MapFile{Annotations: map[string]string{
		"entry:s:b.md|entry:s:c.md|link": "x",
		"entry:s:a.md|entry:s:c.md|link": "y",
		"entry:s:z.md|entry:s:c.md|link": "z",
	}, Dismissed: []string{"entry:s:z.md|entry:s:c.md|link"}}

	got := VanishedAnnotated(m, Discovered{Version: SupportedVersion})

	want := []string{"entry:s:a.md|entry:s:c.md|link", "entry:s:b.md|entry:s:c.md|link"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("VanishedAnnotated = %v, want %v", got, want)
	}
}

func TestGraphJSONIsCamelCase(t *testing.T) {
	x, y := 1.5, 2.5
	g := Graph{
		Nodes: []GraphNode{
			{Node: Node{Key: "note:a", Type: Note, Title: "A"}, Missing: true, X: &x, Y: &y},
		},
		Edges:    []GraphEdge{{Edge: Edge{From: "a", To: "b", Kind: KindLink}, Annotated: true}},
		Excluded: []Edge{},
		Warnings: []string{},
	}
	b, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	out := string(b)
	for _, want := range []string{`"nodes"`, `"missing":true`, `"x":1.5`, `"edges"`, `"annotated":true`, `"excluded"`, `"warnings"`, `"truncated"`, `"view"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("json missing %s: %s", want, out)
		}
	}
	for _, bad := range []string{`"Nodes"`, `"Missing"`, `"Edges"`, `"Manual"`, `"X"`, `"Y"`, `"Excluded"`, `"Warnings"`} {
		if strings.Contains(out, bad) {
			t.Fatalf("json has PascalCase key %s: %s", bad, out)
		}
	}
	unset := Graph{Nodes: []GraphNode{{Node: Node{Key: "tag:x", Type: Tag}}}}
	b, _ = json.Marshal(unset)
	if !strings.Contains(string(b), `"x":null`) || !strings.Contains(string(b), `"y":null`) {
		t.Fatalf("unset position should be null: %s", b)
	}
}
