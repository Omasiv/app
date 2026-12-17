package maps

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestRenderMermaidGolden(t *testing.T) {
	g := exportGraph()
	out, warnings := RenderMermaid("Spring <series>", g)
	checkGolden(t, "export_map.golden.mmd", out)
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	rev := g
	rev.Edges = append([]GraphEdge(nil), g.Edges...)
	for i, j := 0, len(rev.Edges)-1; i < j; i, j = i+1, j-1 {
		rev.Edges[i], rev.Edges[j] = rev.Edges[j], rev.Edges[i]
	}
	if again, _ := RenderMermaid("Spring <series>", rev); !bytes.Equal(out, again) {
		t.Fatal("RenderMermaid depends on edge order")
	}
}

func TestRenderMermaidNeverBreaksOnHostileText(t *testing.T) {
	g := Graph{
		Nodes: []GraphNode{
			{
				Node: Node{
					Key:   "note:a",
					Type:  Note,
					Title: "Say \"hi\" #1 `code` <b>[x](y)</b> | & end;\nnext line",
				},
			},
			{Node: Node{Key: "note:b", Type: Note, Title: "B"}},
		},
		Edges: []GraphEdge{
			{
				Edge: Edge{
					From:  "note:a",
					To:    "note:b",
					Kind:  KindManual,
					Label: "a \"quoted\" | pipe\nline",
				},
			},
		},
	}
	out, _ := RenderMermaid("t\nitle", g)
	for i, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if strings.HasPrefix(line, "%%") || line == "flowchart LR" ||
			strings.HasPrefix(strings.TrimSpace(line), "class") {
			continue
		}
		// Past the quoted parts, only ids, shapes and arrows remain.
		if strings.Count(line, `"`)%2 != 0 {
			t.Errorf("line %d has an unbalanced quote: %s", i, line)
		}
		inner := line
		for {
			s := strings.Index(inner, `"`)
			if s < 0 {
				break
			}
			e := strings.Index(inner[s+1:], `"`)
			if strings.ContainsAny(inner[s+1:s+1+e], "\"\n`<>") {
				t.Errorf("line %d: unescaped text in quotes: %s", i, line)
			}
			inner = inner[:s] + inner[s+1+e+1:]
		}
	}
	if !strings.Contains(string(out), "#quot;hi#quot; #35;1") {
		t.Fatalf("label not escaped:\n%s", out)
	}
}

func TestRenderMermaidSizeGuard(t *testing.T) {
	g := Graph{}
	for i := 0; i < 301; i++ {
		g.Nodes = append(
			g.Nodes,
			GraphNode{Node: Node{Key: fmt.Sprintf("note:%04d", i), Type: Note, Title: "n"}},
		)
	}
	out, warnings := RenderMermaid("Big", g)
	if len(warnings) != 1 || warnings[0] != "Mermaid renders slowly above 300 nodes" {
		t.Fatalf("warnings = %v", warnings)
	}
	if !strings.Contains(string(out), "n301") {
		t.Fatal("nodes were dropped below the cap")
	}
	if _, w := RenderMermaid("Small", exportGraph()); len(w) != 0 {
		t.Fatalf("small graph warned: %v", w)
	}
}

func TestRenderMermaidEmptyMap(t *testing.T) {
	out, _ := RenderMermaid("", Graph{})
	if !strings.Contains(string(out), "flowchart LR") ||
		!strings.Contains(string(out), "%% Untitled map") {
		t.Fatalf("empty: %s", out)
	}
}
