package maps

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"
)

// arrangeGraph is n nodes, each with a line to the node at a tenth of its number.
func arrangeGraph(n int) Graph {
	var g Graph
	key := func(i int) string { return PlanKey(fmt.Sprintf("%032d", i)) }
	for i := range n {
		g.Nodes = append(g.Nodes, GraphNode{Node: Node{Key: key(i), Type: Plan}})
		if i > 0 {
			g.Edges = append(g.Edges, GraphEdge{Edge: Edge{From: key(i), To: key(i / 10), Kind: KindManual}})
		}
	}
	return g
}

func TestArrangePlacesEveryNodeApartAndTheSameWayEachTime(t *testing.T) {
	g := arrangeGraph(120)
	got := Arrange(g)
	if len(got) != 120 {
		t.Fatalf("%d places, want 120", len(got))
	}
	for a, p := range got {
		for b, q := range got {
			// The places are rounded, which can take a little off.
			if a < b && math.Hypot(p.X-q.X, p.Y-q.Y) < arrangeGap-2 {
				t.Fatalf("%s and %s are at %v and %v", a, b, p, q)
			}
		}
	}
	slices.Reverse(g.Nodes)
	if again := Arrange(g); !reflect.DeepEqual(got, again) {
		t.Fatal("the same graph in another order was placed differently")
	}
}

func TestArrangeKeepsSavedPositions(t *testing.T) {
	g := arrangeGraph(12)
	x, y := 1000.5, -2000.25
	g.Nodes[3].X, g.Nodes[3].Y = &x, &y
	got := Arrange(g)
	if got[g.Nodes[3].Key] != (Position{X: x, Y: y}) {
		t.Fatalf("a saved position moved to %v", got[g.Nodes[3].Key])
	}
	if p := got[g.Nodes[4].Key]; math.Hypot(p.X-x, p.Y-y) > 2000 {
		t.Fatalf("a new node is far from the placed one: %v", p)
	}
	if len(Arrange(Graph{})) != 0 {
		t.Fatal("an empty graph has places")
	}
}

func TestArrangeOfAFullMap(t *testing.T) {
	start := time.Now()
	if got := Arrange(arrangeGraph(MaxNodes)); len(got) != MaxNodes {
		t.Fatalf("%d places", len(got))
	}
	t.Logf("%d nodes in %v", MaxNodes, time.Since(start))
}
