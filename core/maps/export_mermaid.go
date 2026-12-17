package maps

import (
	"fmt"
	"sort"
	"strings"
)

// mermaidSlowAbove is the node count above which Mermaid renders slowly.
const mermaidSlowAbove = 300

// mermaidEscaper makes text safe inside a double-quoted Mermaid label. A "#"
// starts an entity code in Mermaid, so it is escaped too; backticks would
// switch the label to Markdown.
var mermaidEscaper = strings.NewReplacer(
	"#", "#35;",
	`"`, "#quot;",
	"<", "#lt;",
	">", "#gt;",
	"&", "#amp;",
	"`", "#96;",
)

// mermaidText is s on one line and escaped for a double-quoted label.
func mermaidText(s string) string {
	return mermaidEscaper.Replace(strings.Join(strings.Fields(s), " "))
}

// mermaidComment is s on one line, safe after "%% ".
func mermaidComment(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// mermaidClass is the classDef name a node is drawn with.
func mermaidClass(n GraphNode) string {
	if n.Missing {
		return "missing"
	}
	switch n.Type {
	case Entry, Note, Saved, Tag, Plan, Reader:
		return string(n.Type)
	}
	return "link"
}

// mermaidShape wraps the escaped label in the node's shape.
func mermaidShape(t NodeType, label string) string {
	q := `"` + label + `"`
	switch t {
	case Note:
		return "[/" + q + "/]"
	case Saved:
		return ">" + q + "]"
	case URL:
		return "((" + q + "))"
	case Tag:
		return "([" + q + "])"
	}
	return "[" + q + "]"
}

// mermaidArrow is the line for an edge kind: an arrow, a dotted arrow for a
// note link or an edge that vanished, a thick one for the author's own, and an
// undirected dotted line for a tag.
func mermaidArrow(e GraphEdge) string {
	switch {
	case e.Kind == KindManual:
		return "==>"
	case e.Kind == KindTag:
		return "-.-"
	case e.Kind == KindNoteLink || e.Vanished:
		return "-.->"
	}
	return "-->"
}

var mermaidClassDefs = []struct{ name, fill, stroke, extra string }{
	{"entry", tint(colEntry, 0.14), colEntry, ""},
	{"link", tint(colLink, 0.14), colLink, ""},
	{"missing", tint(colMissing, 0.14), colMissing, ",stroke-dasharray:5 4"},
	{"note", tint(colNote, 0.14), colNote, ""},
	{"plan", tint(colPlan, 0.14), colPlan, ",stroke-dasharray:5 4"},
	{"reader", tint(colLink, 0.14), colLink, ""},
	{"saved", tint(colSaved, 0.14), colSaved, ""},
	{"tag", tint(colTag, 0.14), colTag, ""},
}

// RenderMermaid writes g as a Mermaid flowchart. Node ids are n1, n2, ... in
// key order, each explained by a "%% n1 = key" comment, so a label or key can
// never break the syntax. Positions are not representable in Mermaid and are
// dropped. The same graph gives the same bytes.
func RenderMermaid(title string, g Graph) ([]byte, []string) {
	warnings := []string{}
	nodes := append([]GraphNode(nil), g.Nodes...)
	sort.SliceStable(nodes, func(i, j int) bool { return nodes[i].Key < nodes[j].Key })
	if len(nodes) > MaxNodes {
		warnings = append(
			warnings,
			fmt.Sprintf(
				"%d node(s) beyond the %d-node cap were left out of the Mermaid diagram",
				len(nodes)-MaxNodes,
				MaxNodes,
			),
		)
		nodes = nodes[:MaxNodes]
	}
	if len(nodes) > mermaidSlowAbove {
		warnings = append(
			warnings,
			fmt.Sprintf("Mermaid renders slowly above %d nodes", mermaidSlowAbove),
		)
	}
	ids := make(map[string]string, len(nodes))
	for i, n := range nodes {
		ids[n.Key] = fmt.Sprintf("n%d", i+1)
	}
	edges := append([]GraphEdge(nil), g.Edges...)
	sort.SliceStable(edges, func(i, j int) bool { return edges[i].ID() < edges[j].ID() })

	name := mermaidComment(title)
	if name == "" {
		name = "Untitled map"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%%%% %s\n", name)
	b.WriteString(
		"%% Mermaid cannot place nodes, so the positions of the map are not in this file.\n",
	)
	b.WriteString("%% Each id stands for a map node key, listed below.\n")
	for _, n := range nodes {
		fmt.Fprintf(&b, "%%%% %s = %s\n", ids[n.Key], mermaidComment(n.Key))
	}
	b.WriteString("flowchart LR\n")
	for _, n := range nodes {
		fmt.Fprintf(
			&b,
			"  %s%s\n",
			ids[n.Key],
			mermaidShape(n.Type, mermaidText(exportLabel(n.Node))),
		)
	}
	for _, e := range edges {
		from, okF := ids[e.From]
		to, okT := ids[e.To]
		if !okF || !okT {
			continue
		}
		label := strings.TrimSpace(e.Label)
		if label == "" {
			label = string(e.Kind)
		}
		if e.Vanished {
			label += " (no longer found)"
		}
		fmt.Fprintf(
			&b,
			"  %s %s|\"%s\"| %s\n",
			from,
			mermaidArrow(e),
			mermaidText(truncateRunes(label, 60)),
			to,
		)
	}
	members := map[string][]string{}
	for _, n := range nodes {
		c := mermaidClass(n)
		members[c] = append(members[c], ids[n.Key])
	}
	for _, d := range mermaidClassDefs {
		fmt.Fprintf(
			&b,
			"  classDef %s fill:%s,stroke:%s,stroke-width:2px,color:%s%s\n",
			d.name,
			d.fill,
			d.stroke,
			colText,
			d.extra,
		)
	}
	for _, d := range mermaidClassDefs {
		if m := members[d.name]; len(m) > 0 {
			fmt.Fprintf(&b, "  class %s %s\n", strings.Join(m, ","), d.name)
		}
	}
	return []byte(b.String()), warnings
}
