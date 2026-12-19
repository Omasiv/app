package maps

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// RenderSVG draws g as a static, self-contained SVG: no scripts, no external
// references, a transparent background and the system font. Nodes sit where the
// graph's saved positions put them; nodes without one are packed into a grid
// below (placeNodes). The same graph gives the same bytes. Warnings say what
// was dropped or placed by the fallback.
func RenderSVG(title string, g Graph) ([]byte, []string) {
	warnings := []string{}
	// Sort by key first, then cut, so the nodes kept do not depend on input order
	// and match the Mermaid render.
	nodes := append([]GraphNode(nil), g.Nodes...)
	sort.SliceStable(nodes, func(i, j int) bool { return nodes[i].Key < nodes[j].Key })
	if len(nodes) > MaxNodes {
		warnings = append(
			warnings,
			fmt.Sprintf(
				"%d node(s) beyond the %d-node cap were left out of the SVG",
				len(nodes)-MaxNodes,
				MaxNodes,
			),
		)
		nodes = nodes[:MaxNodes]
	}
	pos, unplaced := placeNodes(nodes)
	if unplaced > 0 {
		warnings = append(
			warnings,
			fmt.Sprintf("%d node(s) had no saved position and were placed in a grid", unplaced),
		)
	}
	at := make(map[svgPoint]int, len(pos))
	for _, p := range pos {
		at[p]++
	}
	stacked := 0
	for _, c := range at {
		if c > 1 {
			stacked += c
		}
	}
	if stacked > 0 {
		warnings = append(
			warnings,
			fmt.Sprintf("%d nodes share a position and are drawn on top of each other", stacked),
		)
	}
	byKey := make(map[string]GraphNode, len(nodes))
	for _, n := range nodes {
		byKey[n.Key] = n
	}
	edges := append([]GraphEdge(nil), g.Edges...)
	sort.SliceStable(edges, func(i, j int) bool { return edges[i].ID() < edges[j].ID() })

	// Bounds of everything drawn.
	minX, minY, maxX, maxY := 0.0, 0.0, 240.0, 80.0
	if len(nodes) > 0 {
		minX, minY, maxX, maxY = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, n := range nodes {
			p := pos[n.Key]
			hw, hh := svgExtent(n.Type)
			top := p.y - hh
			if n.Type == URL {
				top = p.y - svgR
			}
			minX, maxX = math.Min(minX, p.x-hw), math.Max(maxX, p.x+hw)
			minY, maxY = math.Min(minY, top), math.Max(maxY, p.y+hh)
		}
	}
	minX, minY, maxX, maxY = minX-svgPad, minY-svgPad, maxX+svgPad, maxY+svgPad
	w, h := maxX-minX, maxY-minY

	var b strings.Builder
	name := strings.TrimSpace(title)
	if name == "" {
		name = "Untitled map"
	}
	fmt.Fprintf(
		&b,
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s %s %s %s" width="%s" height="%s" role="img" font-family='%s'>`+"\n",
		num(minX),
		num(minY),
		num(w),
		num(h),
		num(w),
		num(h),
		escText(svgFont),
	)
	fmt.Fprintf(&b, "<title>%s</title>\n", escText(name))
	b.WriteString("<defs>\n")
	for _, k := range svgEdgeKinds {
		fmt.Fprintf(
			&b,
			`<marker id="arrow-%s" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path d="M0 0 L10 5 L0 10 Z" fill="%s"/></marker>`+"\n",
			k,
			edgeColour(k),
		)
	}
	b.WriteString("</defs>\n")
	if len(nodes) == 0 {
		fmt.Fprintf(
			&b,
			`<text x="%s" y="%s" text-anchor="middle" font-size="14" fill="%s">This map has no nodes yet</text>`+"\n",
			num(minX+w/2),
			num(minY+h/2),
			colMuted,
		)
	}

	b.WriteString(`<g fill="none">` + "\n")
	for _, e := range edges {
		from, okF := byKey[e.From]
		to, okT := byKey[e.To]
		if !okF || !okT || e.From == e.To {
			continue
		}
		pf, pt := pos[e.From], pos[e.To]
		// Nodes stacked at one point have no direction between them: their edge is a small
		// loop above the stack, so it is not silently dropped.
		var geom string
		if pf == pt {
			_, hh := svgExtent(from.Type)
			top := pf.y - hh
			geom = fmt.Sprintf(
				`<path d="M%s %s C%s %s %s %s %s %s"`,
				num(
					pf.x-12,
				),
				num(top),
				num(pf.x-26),
				num(top-26),
				num(pf.x+26),
				num(top-26),
				num(pf.x+12),
				num(top),
			)
		} else {
			a, z := clip(pf, pt, from.Type), clip(pt, pf, to.Type)
			geom = fmt.Sprintf(`<line x1="%s" y1="%s" x2="%s" y2="%s"`, num(a.x), num(a.y), num(z.x), num(z.y))
		}
		width := "1.5"
		if e.Kind == KindManual {
			width = "3"
		}
		attrs := fmt.Sprintf(
			` stroke="%s" stroke-width="%s" stroke-linecap="round"`,
			edgeColour(e.Kind),
			width,
		)
		if d := edgeDash(e.Kind, e.Vanished); d != "" {
			attrs += fmt.Sprintf(` stroke-dasharray="%s"`, d)
		}
		if e.Kind == KindTag {
			attrs += ` stroke-opacity="0.6"`
		}
		if directed(e.Kind) {
			attrs += fmt.Sprintf(` marker-end="url(#arrow-%s)"`, e.Kind)
		}
		desc := string(e.Kind)
		if e.Label != "" {
			desc += ": " + e.Label
		} else if e.Reason != "" {
			desc += ": " + e.Reason
		}
		if e.Vanished {
			desc += " (no longer found)"
		}
		closeTag := "line"
		if pf == pt {
			closeTag = "path"
		}
		fmt.Fprintf(&b, `%s%s><title>%s</title></%s>`+"\n", geom, attrs, escText(desc), closeTag)
	}
	b.WriteString("</g>\n")

	// Annotations sit on top of the lines, with a halo so they stay readable.
	for _, e := range edges {
		if e.Label == "" || e.From == e.To {
			continue
		}
		pf, okF := pos[e.From]
		pt, okT := pos[e.To]
		if !okF || !okT {
			continue
		}
		lx, ly := (pf.x+pt.x)/2, (pf.y+pt.y)/2
		if pf == pt {
			_, hh := svgExtent(byKey[e.From].Type)
			ly = pf.y - hh - 22
		}
		fmt.Fprintf(
			&b,
			`<text x="%s" y="%s" text-anchor="middle" font-size="11" fill="%s" stroke="#ffffff" stroke-width="3" paint-order="stroke">%s</text>`+"\n",
			num(lx),
			num(ly),
			colText,
			escText(truncateRunes(e.Label, labelMax)),
		)
	}

	for _, n := range nodes {
		p := pos[n.Key]
		colour := kindColour(n.Type)
		if n.Missing {
			colour = colMissing
		}
		stroke := colour
		if validHex(n.Color) && !n.Missing {
			stroke = n.Color
		}
		label := exportLabel(n.Node)
		attrs := ""
		if n.Missing {
			attrs = ` opacity="0.8"`
		}
		fmt.Fprintf(&b, `<g transform="translate(%s %s)"%s>`+"\n", num(p.x), num(p.y), attrs)
		desc := string(n.Type) + ": " + strings.Join(strings.Fields(NodeLabel(n.Node)), " ")
		if n.Missing {
			desc += " (source missing)"
		}
		fmt.Fprintf(&b, "<title>%s</title>\n", escText(desc))
		b.WriteString(shape(n.Type, tint(colour, 0.14), stroke, n.Type == Plan || n.Missing))
		b.WriteString("\n")
		ty := 4.0
		if n.Type == URL {
			ty = svgR + 16
		}
		fmt.Fprintf(
			&b,
			`<text y="%s" text-anchor="middle" font-size="12" fill="%s">%s</text>`+"\n",
			num(ty),
			colText,
			escText(label),
		)
		b.WriteString("</g>\n")
	}
	b.WriteString("</svg>\n")
	return []byte(b.String()), warnings
}

// truncateRunes cuts s on one line at n characters with an ellipsis.
func truncateRunes(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}
