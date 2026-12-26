package maps

import (
	"fmt"
	"sort"
	"strings"
)

// Titles maps a node key to its current title. A key absent from Titles means
// its source is missing.
type Titles map[string]string

// GraphNode is a node as drawn: a discovered or manual node with its saved
// canvas position, if any. Missing is set for a source node whose source is
// gone; Manual is set for a node the author added or overrode.
type GraphNode struct {
	Node
	Missing bool     `json:"missing"`
	Manual  bool     `json:"manual"`
	X       *float64 `json:"x"`
	Y       *float64 `json:"y"`
}

// GraphEdge is an edge as drawn. Vanished is set for an annotated edge that
// discovery no longer finds. Excluded edges are not in Graph.Edges; they are
// listed in Graph.Excluded so the author can restore them.
type GraphEdge struct {
	Edge
	Manual    bool `json:"manual"`
	Annotated bool `json:"annotated"`
	Vanished  bool `json:"vanished"`
	Excluded  bool `json:"excluded"`
}

// Graph is a map as drawn: discovered and manual nodes and edges merged,
// exclusions applied, and layout attached. Nodes are sorted by key and edges by
// ID; no slice is nil.
type Graph struct {
	Nodes     []GraphNode `json:"nodes"`
	Edges     []GraphEdge `json:"edges"`
	Excluded  []Edge      `json:"excluded"`
	View      CanvasView  `json:"view"`
	Truncated bool        `json:"truncated"`
	Warnings  []string    `json:"warnings"`
}

// Merge builds the drawn graph from the author's map, the discovered layer,
// the canvas layout and the current titles. It is a pure function.
func Merge(m MapFile, d Discovered, l Layout, live Titles) Graph {
	g := Graph{
		Nodes:     []GraphNode{},
		Edges:     []GraphEdge{},
		Excluded:  []Edge{},
		View:      l.View,
		Truncated: d.Truncated,
		Warnings:  []string{},
	}

	nodes := mergeNodes(m, d)
	dropped := capNodes(nodes, &g)
	if d.Truncated && dropped == 0 {
		g.Warnings = append(
			g.Warnings,
			fmt.Sprintf("discovery was cut at the %d-node cap; narrow the scope", MaxNodes),
		)
	}
	for _, key := range sortedNodeKeys(nodes) {
		n := nodes[key]
		title, present := live[key]
		if present {
			n.Title = title
		}
		n.Missing = !present && (n.Type == Note || n.Type == Saved || n.Type == Entry && readsEntry(m.Scope, key))
		if p, ok := l.Positions[key]; ok {
			x, y := p.X, p.Y
			n.X, n.Y = &x, &y
		}
		g.Nodes = append(g.Nodes, n)
	}

	edges := mergeEdges(m, d, &g)
	for _, e := range vanishedEdges(m, d) {
		edges[e.ID()] = e
	}

	ids := make([]string, 0, len(edges))
	for id := range edges {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	hidden := 0
	for _, id := range ids {
		e := edges[id]
		if _, ok := nodes[e.From]; !ok {
			hidden++
			continue
		}
		if _, ok := nodes[e.To]; !ok {
			hidden++
			continue
		}
		g.Edges = append(g.Edges, e)
	}
	if hidden > 0 {
		g.Warnings = append(
			g.Warnings,
			fmt.Sprintf("%d edge(s) hidden because an endpoint is not on the map", hidden),
		)
	}
	sort.SliceStable(
		g.Excluded,
		func(i, j int) bool { return g.Excluded[i].ID() < g.Excluded[j].ID() },
	)
	return g
}

// readsEntry reports whether the map reads every entry of the site that key names. An entry of another site, or of one the
// map reads only some collections of, is not known to be gone when discovery does not have it.
func readsEntry(scope Scope, key string) bool {
	id, _, _ := strings.Cut(strings.TrimPrefix(key, "entry:"), ":")
	for _, s := range scope.Sites {
		if s.SiteID == id {
			return len(s.Collections) == 0
		}
	}
	return false
}

// VanishedAnnotated returns the IDs of annotated edges that discovery no
// longer finds, sorted. Manual, dismissed and excluded edges are not included:
// an edge the author excluded must not reappear as "no longer found".
func VanishedAnnotated(m MapFile, d Discovered) []string {
	found := make(map[string]bool, len(d.Edges))
	for _, e := range d.Edges {
		found[e.ID()] = true
	}
	manual := make(map[string]bool, len(m.Edges))
	for _, e := range m.Edges {
		manual[manualEdge(e).ID()] = true
	}
	dismissed := make(map[string]bool, len(m.Dismissed))
	for _, id := range m.Dismissed {
		dismissed[id] = true
	}
	excluded := make(map[string]bool, len(m.Exclusions))
	for _, id := range m.Exclusions {
		excluded[id] = true
	}
	out := []string{}
	for id := range m.Annotations {
		if found[id] || manual[id] || dismissed[id] || excluded[id] {
			continue
		}
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// mergeNodes returns the union of discovered nodes and manual nodes. A manual
// node replaces a discovered node with the same key.
func mergeNodes(m MapFile, d Discovered) map[string]GraphNode {
	nodes := make(map[string]GraphNode, len(d.Nodes)+len(m.Nodes))
	for _, n := range d.Nodes {
		nodes[n.Key] = GraphNode{Node: n}
	}
	for _, n := range m.Nodes {
		nodes[n.Key] = GraphNode{Node: n, Manual: true}
	}
	return nodes
}

// capNodes removes discovered-only nodes, largest keys first, until the map is
// within MaxNodes. Manual nodes are never removed. It returns how many nodes it
// removed and records the outcome in g.
func capNodes(nodes map[string]GraphNode, g *Graph) int {
	if len(nodes) <= MaxNodes {
		return 0
	}
	var discovered []string
	manual := 0
	for key, n := range nodes {
		if n.Manual {
			manual++
		} else {
			discovered = append(discovered, key)
		}
	}
	if manual > MaxNodes {
		g.Warnings = append(
			g.Warnings,
			fmt.Sprintf(
				"manual nodes alone (%d) exceed the %d-node cap; all are kept",
				manual,
				MaxNodes,
			),
		)
		return 0
	}
	sort.Strings(discovered)
	drop := len(nodes) - MaxNodes
	for i := 0; i < drop; i++ {
		delete(nodes, discovered[len(discovered)-1-i])
	}
	g.Truncated = true
	g.Warnings = append(
		g.Warnings,
		fmt.Sprintf(
			"map is over the %d-node cap: %d discovered node(s) are hidden; narrow the scope to see them",
			MaxNodes,
			drop,
		),
	)
	return drop
}

// mergeEdges returns the discovered edges that are not excluded, plus the
// manual edges, annotated where the author labelled them. Excluded discovered
// edges are appended to g.Excluded.
func mergeEdges(m MapFile, d Discovered, g *Graph) map[string]GraphEdge {
	excluded := make(map[string]bool, len(m.Exclusions))
	for _, id := range m.Exclusions {
		excluded[id] = true
	}
	edges := make(map[string]GraphEdge, len(d.Edges)+len(m.Edges))
	for _, e := range d.Edges {
		if excluded[e.ID()] {
			g.Excluded = append(g.Excluded, e)
			continue
		}
		edges[e.ID()] = GraphEdge{Edge: e}
	}
	for _, e := range m.Edges {
		me := manualEdge(e)
		if _, dup := edges[me.ID()]; !dup {
			edges[me.ID()] = GraphEdge{Edge: me, Manual: true}
		}
	}
	for id, ge := range edges {
		if label, ok := m.Annotations[id]; ok {
			ge.Annotated = true
			ge.Label = label
			edges[id] = ge
		}
	}
	return edges
}

// vanishedEdges rebuilds the annotated edges that discovery no longer finds,
// from their IDs.
func vanishedEdges(m MapFile, d Discovered) []GraphEdge {
	var out []GraphEdge
	for _, id := range VanishedAnnotated(m, d) {
		e, ok := parseEdgeID(id)
		if !ok {
			continue
		}
		out = append(
			out,
			GraphEdge{
				Edge:      Edge{From: e.From, To: e.To, Kind: e.Kind, Label: m.Annotations[id]},
				Annotated: true,
				Vanished:  true,
			},
		)
	}
	return out
}

// parseEdgeID splits an edge ID "from|to|kind". The kind is taken after the
// last '|' and the endpoints are split on the first '|' of the rest.
func parseEdgeID(id string) (Edge, bool) {
	cut := strings.LastIndex(id, "|")
	if cut < 0 {
		return Edge{}, false
	}
	kind, rest := id[cut+1:], id[:cut]
	sep := strings.Index(rest, "|")
	if sep < 0 {
		return Edge{}, false
	}
	return Edge{From: rest[:sep], To: rest[sep+1:], Kind: EdgeKind(kind)}, true
}

// manualEdge returns e as an author-drawn edge: its kind is always manual.
func manualEdge(e Edge) Edge {
	e.Kind = KindManual
	return e
}

// sortedNodeKeys returns the keys of nodes in ascending order.
func sortedNodeKeys(nodes map[string]GraphNode) []string {
	keys := make([]string, 0, len(nodes))
	for k := range nodes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
