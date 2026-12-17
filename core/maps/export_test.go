package maps

import (
	"bytes"
	"encoding/xml"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var updateGoldens = flag.Bool("update", false, "rewrite export golden files")

// checkGolden compares got with testdata/name, or rewrites it with -update.
func checkGolden(t *testing.T, name string, got []byte) {
	t.Helper()
	p := filepath.Join("testdata", name)
	if *updateGoldens {
		if err := os.WriteFile(p, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("%s differs from golden (run with -update to review):\n%s", name, got)
	}
}

func fp(v float64) *float64 { return &v }

// exportGraph is a small graph with every node kind and edge kind. The note
// "Loose" has no saved position.
func exportGraph() Graph {
	return Graph{
		Nodes: []GraphNode{
			{
				Node: Node{
					Key:   "entry:blog:posts/2024-01-05-hello-world.md",
					Type:  Entry,
					Title: "Hello <World> & \"friends\"",
				},
				X: fp(0),
				Y: fp(0),
			},
			{
				Node:    Node{Key: "entry:blog:posts/gone.md", Type: Entry, Title: "Gone"},
				Missing: true,
				X:       fp(300),
				Y:       fp(0),
			},
			{
				Node: Node{
					Key:   "note:aaaa",
					Type:  Note,
					Title: "A note with a rather long title that overflows",
				},
				X: fp(0),
				Y: fp(120),
			},
			{Node: Node{Key: "note:loose", Type: Note, Title: "Loose"}},
			{
				Node: Node{Key: "saved:s1", Type: Saved, Title: "Saved thing"},
				X:    fp(300),
				Y:    fp(120),
			},
			{
				Node: Node{
					Key:   "url:https://www.example.com/blog/post/",
					Type:  URL,
					Title: "https://www.example.com/blog/post/",
					URL:   "https://www.example.com/blog/post/",
				},
				X: fp(150),
				Y: fp(240),
			},
			{Node: Node{Key: "tag:go", Type: Tag, Title: "go"}, X: fp(-200), Y: fp(60)},
			{
				Node:   Node{Key: "plan:p1", Type: Plan, Title: "Write intro", Color: "#d33682"},
				Manual: true,
				X:      fp(-200),
				Y:      fp(200),
			},
		},
		Edges: []GraphEdge{
			{
				Edge: Edge{
					From: "entry:blog:posts/2024-01-05-hello-world.md",
					To:   "note:aaaa",
					Kind: KindLink,
				},
			},
			{Edge: Edge{From: "note:aaaa", To: "saved:s1", Kind: KindNoteLink}},
			{
				Edge: Edge{
					From:   "saved:s1",
					To:     "url:https://www.example.com/blog/post/",
					Kind:   KindRelation,
					Reason: "same author",
				},
			},
			{
				Edge: Edge{
					From: "tag:go",
					To:   "entry:blog:posts/2024-01-05-hello-world.md",
					Kind: KindTag,
				},
			},
			{
				Edge: Edge{
					From:  "plan:p1",
					To:    "note:aaaa",
					Kind:  KindManual,
					Label: "draft <from> this",
				},
				Manual:    true,
				Annotated: true,
			},
			{
				Edge:      Edge{From: "entry:blog:posts/gone.md", To: "saved:s1", Kind: KindLink},
				Annotated: true,
				Vanished:  true,
			},
			{Edge: Edge{From: "note:loose", To: "note:aaaa", Kind: KindLink}},
		},
	}
}

func TestNodeLabelOrder(t *testing.T) {
	cases := []struct {
		name string
		n    Node
		want string
	}{
		{"title", Node{Key: "note:a", Type: Note, Title: "  Real title "}, "Real title"},
		{
			"note words",
			Node{Key: "note:a", Type: Note, Title: "083014", Note: "one two three four five six"},
			"one two three four five",
		},
		{
			"entry file",
			Node{Key: "entry:s:posts/2024-01-05-hello-world.md", Type: Entry, Title: "2024-01-05"},
			"hello world",
		},
		{
			"link domain",
			Node{
				Key:   "url:x",
				Type:  URL,
				Title: "https://www.example.com/",
				URL:   "https://www.example.com/",
			},
			"example.com",
		},
		{
			"link tail",
			Node{Key: "url:x", Type: URL, URL: "https://example.com/a/very/long/path/to/a/page"},
			"example.com…g/path/to/a/page",
		},
		{"fallback key", Node{Key: "saved:xy", Type: Saved, Title: ""}, "saved:xy"},
	}
	for _, c := range cases {
		if got := NodeLabel(c.n); got != c.want {
			t.Errorf("%s: NodeLabel = %q, want %q", c.name, got, c.want)
		}
	}
	long := Node{Key: "note:a", Type: Note, Title: strings.Repeat("a", 40)}
	if got := exportLabel(long); len([]rune(got)) != labelMax || !strings.HasSuffix(got, "…") {
		t.Errorf("exportLabel = %q", got)
	}
}

func TestRenderSVGGolden(t *testing.T) {
	g := exportGraph()
	out, warnings := RenderSVG("Spring <series>", g)
	checkGolden(t, "export_map.golden.svg", out)
	if len(warnings) != 1 || !strings.Contains(warnings[0], "1 node(s) had no saved position") {
		t.Fatalf("warnings = %v", warnings)
	}
	again, _ := RenderSVG("Spring <series>", g)
	if !bytes.Equal(out, again) {
		t.Fatal("RenderSVG is not deterministic")
	}
	// Input order does not change the bytes.
	rev := g
	rev.Nodes = append([]GraphNode(nil), g.Nodes...)
	for i, j := 0, len(rev.Nodes)-1; i < j; i, j = i+1, j-1 {
		rev.Nodes[i], rev.Nodes[j] = rev.Nodes[j], rev.Nodes[i]
	}
	if shuffled, _ := RenderSVG("Spring <series>", rev); !bytes.Equal(out, shuffled) {
		t.Fatal("RenderSVG depends on node order")
	}
}

func TestRenderSVGIsWellFormedAndSelfContained(t *testing.T) {
	out, _ := RenderSVG("T", exportGraph())
	dec := xml.NewDecoder(bytes.NewReader(out))
	for {
		if _, err := dec.Token(); err != nil {
			if err.Error() != "EOF" {
				t.Fatalf("not well-formed: %v", err)
			}
			break
		}
	}
	for _, bad := range []string{"<script", "http://www.w3.org/1999/xlink", "href=", "<image", "<style", "@import"} {
		if strings.Contains(string(out), bad) {
			t.Errorf("SVG contains %q", bad)
		}
	}
}

func TestRenderSVGNoPositionsUsesGrid(t *testing.T) {
	g := Graph{Nodes: []GraphNode{
		{Node: Node{Key: "note:b", Type: Note, Title: "B"}},
		{Node: Node{Key: "note:a", Type: Note, Title: "A"}},
		{Node: Node{Key: "note:c", Type: Note, Title: "C"}},
	}}
	out, warnings := RenderSVG("Grid", g)
	checkGolden(t, "export_grid.golden.svg", out)
	if len(warnings) != 1 {
		t.Fatalf("warnings = %v", warnings)
	}
	pos, _ := placeNodes(g.Nodes)
	seen := map[svgPoint]bool{}
	for _, p := range pos {
		if seen[p] {
			t.Fatalf("two nodes share %v", p)
		}
		seen[p] = true
	}
}

func TestRenderSVGStackedNodesWarnAndKeepTheirEdge(t *testing.T) {
	g := Graph{
		Nodes: []GraphNode{
			{Node: Node{Key: "note:a", Type: Note, Title: "A"}, X: fp(10), Y: fp(10)},
			{Node: Node{Key: "note:b", Type: Note, Title: "B"}, X: fp(10), Y: fp(10)},
			{Node: Node{Key: "note:c", Type: Note, Title: "C"}, X: fp(300), Y: fp(10)},
		},
		Edges: []GraphEdge{
			{Edge: Edge{From: "note:a", To: "note:b", Kind: KindLink, Label: "same spot"}},
			{Edge: Edge{From: "note:a", To: "note:c", Kind: KindLink}},
		},
	}
	out, warnings := RenderSVG("Stacked", g)
	checkGolden(t, "export_stacked.golden.svg", out)
	if len(warnings) != 1 ||
		warnings[0] != "2 nodes share a position and are drawn on top of each other" {
		t.Fatalf("warnings = %v", warnings)
	}
	if strings.Count(string(out), "<path d=\"M") < 1 ||
		!strings.Contains(string(out), "same spot") {
		t.Fatalf("the stacked edge was dropped:\n%s", out)
	}
	again, _ := RenderSVG("Stacked", g)
	if !bytes.Equal(out, again) {
		t.Fatal("not deterministic")
	}
}

func TestOverCapGraphKeepsTheSameNodesInBothRenders(t *testing.T) {
	g := Graph{}
	for i := 0; i < MaxNodes+3; i++ {
		key := fmt.Sprintf("note:%04d", i)
		g.Nodes = append(
			g.Nodes,
			GraphNode{Node: Node{Key: key, Type: Note, Title: key}, X: fp(float64(i)), Y: fp(0)},
		)
	}
	rev := Graph{Nodes: append([]GraphNode(nil), g.Nodes...)}
	for i, j := 0, len(rev.Nodes)-1; i < j; i, j = i+1, j-1 {
		rev.Nodes[i], rev.Nodes[j] = rev.Nodes[j], rev.Nodes[i]
	}
	svgA, _ := RenderSVG("Big", g)
	svgB, _ := RenderSVG("Big", rev)
	mmdA, _ := RenderMermaid("Big", g)
	mmdB, _ := RenderMermaid("Big", rev)
	if !bytes.Equal(svgA, svgB) || !bytes.Equal(mmdA, mmdB) {
		t.Fatal("the nodes kept depend on input order")
	}
	last := fmt.Sprintf("note:%04d", MaxNodes-1)
	cut := fmt.Sprintf("note:%04d", MaxNodes)
	if !strings.Contains(string(svgA), ">"+last+"<") ||
		strings.Contains(string(svgA), ">"+cut+"<") {
		t.Fatal("SVG did not cut after sorting by key")
	}
	if !strings.Contains(string(mmdA), "= "+last+"\n") ||
		strings.Contains(string(mmdA), "= "+cut+"\n") {
		t.Fatal("Mermaid did not cut after sorting by key")
	}
	if n := strings.Count(string(svgA), "<g transform"); n != MaxNodes {
		t.Fatalf("SVG drew %d nodes", n)
	}
}

func TestRenderSVGEmptyMap(t *testing.T) {
	out, warnings := RenderSVG("", Graph{})
	if len(warnings) != 0 || !strings.Contains(string(out), "This map has no nodes yet") ||
		!strings.Contains(string(out), "<title>Untitled map</title>") {
		t.Fatalf("empty: %v\n%s", warnings, out)
	}
}
