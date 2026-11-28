package maps

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Export node sizes in SVG units. A link is a circle of radius svgR.
const (
	svgW     = 184.0
	svgH     = 40.0
	svgR     = 20.0
	svgPad   = 28.0
	svgCellW = svgW + 40
	svgCellH = svgH + 44
)

// The light-mode map colours of ui/theme/src/tokens.ts (colors.light), copied
// as hex so the file is self-contained: mapEntry, mapNote, mapSaved, mapLink,
// mapTag, mapPlan, mapMissing; text, muted and accent for labels and edges.
const (
	colEntry   = "#0b62b5"
	colNote    = "#00785a"
	colSaved   = "#a8316f"
	colLink    = "#4a4f57"
	colTag     = "#7a6a00"
	colPlan    = "#6a3db5"
	colMissing = "#b45309"
	colText    = "#1b1b1a"
	colMuted   = "#55554f"
	colAccent  = "#3451b2"
)

const svgFont = `-apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif`

// kindColour is the colour of a node kind.
func kindColour(t NodeType) string {
	switch t {
	case Entry:
		return colEntry
	case Note:
		return colNote
	case Saved:
		return colSaved
	case Tag:
		return colTag
	case Plan:
		return colPlan
	default:
		return colLink
	}
}

// edgeColour is the colour of an edge kind.
func edgeColour(k EdgeKind) string {
	switch k {
	case KindNoteLink:
		return colNote
	case KindRelation:
		return colEntry
	case KindTag:
		return colTag
	case KindManual:
		return colAccent
	default:
		return colMuted
	}
}

// directed reports whether an edge kind has an arrowhead.
func directed(k EdgeKind) bool { return k != KindTag }

// validHex reports whether c is a #rgb, #rrggbb or #rrggbbaa colour.
func validHex(c string) bool {
	if len(c) < 2 || c[0] != '#' {
		return false
	}
	switch len(c) {
	case 4, 5, 7, 9:
	default:
		return false
	}
	for _, r := range c[1:] {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return false
		}
	}
	return true
}

// tint mixes hex colour c (#rrggbb) into white at the given share, as a #rrggbb.
func tint(c string, share float64) string {
	var rgb [3]int
	for i := 0; i < 3; i++ {
		v, _ := strconv.ParseUint(c[1+2*i:3+2*i], 16, 8)
		rgb[i] = int(math.Round(255 - (255-float64(v))*share))
	}
	return fmt.Sprintf("#%02x%02x%02x", rgb[0], rgb[1], rgb[2])
}

// num formats v with at most two decimals and no trailing zeros.
func num(v float64) string {
	s := strconv.FormatFloat(math.Round(v*100)/100, 'f', 2, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "-0" || s == "" {
		return "0"
	}
	return s
}

// escText escapes s for an XML text node or attribute value.
func escText(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// svgExtent is the half-size of a node's box, including a link's label below it.
func svgExtent(t NodeType) (hw, hh float64) {
	if t == URL {
		return svgR, svgR + 20
	}
	return svgW / 2, svgH / 2
}

type svgPoint struct{ x, y float64 }

// placeNodes returns the centre of every node. A node with a saved position
// keeps it. The others are packed into a grid, sorted by key, below the placed
// nodes; with no placed node the grid starts at the origin. Core has no force
// layout, so this is the deterministic fallback.
func placeNodes(nodes []GraphNode) (map[string]svgPoint, int) {
	pos := make(map[string]svgPoint, len(nodes))
	var unplaced []GraphNode
	minX, maxY := math.Inf(1), math.Inf(-1)
	for _, n := range nodes {
		if n.X == nil || n.Y == nil || math.IsNaN(*n.X) || math.IsNaN(*n.Y) ||
			math.IsInf(*n.X, 0) ||
			math.IsInf(*n.Y, 0) {
			unplaced = append(unplaced, n)
			continue
		}
		pos[n.Key] = svgPoint{*n.X, *n.Y}
		hw, hh := svgExtent(n.Type)
		minX = math.Min(minX, *n.X-hw)
		maxY = math.Max(maxY, *n.Y+hh)
	}
	if len(unplaced) == 0 {
		return pos, 0
	}
	sort.SliceStable(unplaced, func(i, j int) bool { return unplaced[i].Key < unplaced[j].Key })
	startX, startY := 0.0, 0.0
	if len(pos) > 0 {
		startX, startY = minX, maxY+svgCellH/2
	}
	cols := int(math.Ceil(math.Sqrt(float64(len(unplaced)))))
	if cols > 8 {
		cols = 8
	}
	for i, n := range unplaced {
		pos[n.Key] = svgPoint{
			startX + svgCellW/2 + float64(i%cols)*svgCellW,
			startY + svgCellH/2 + float64(i/cols)*svgCellH,
		}
	}
	return pos, len(unplaced)
}

// clip returns the point where the line from centre c toward p leaves node type t.
func clip(c, p svgPoint, t NodeType) svgPoint {
	dx, dy := p.x-c.x, p.y-c.y
	d := math.Hypot(dx, dy)
	if d == 0 {
		return c
	}
	if t == URL {
		return svgPoint{c.x + dx/d*svgR, c.y + dy/d*svgR}
	}
	s := math.Inf(1)
	if dx != 0 {
		s = math.Min(s, svgW/2/math.Abs(dx))
	}
	if dy != 0 {
		s = math.Min(s, svgH/2/math.Abs(dy))
	}
	return svgPoint{c.x + dx*s, c.y + dy*s}
}

// shape draws the outline of a node of type t, centred on 0,0.
func shape(t NodeType, fill, stroke string, dashed bool) string {
	hw, hh := svgW/2, svgH/2
	attrs := fmt.Sprintf(` fill="%s" stroke="%s" stroke-width="2"`, fill, stroke)
	if dashed {
		attrs += ` stroke-dasharray="5 4"`
	}
	switch t {
	case URL:
		return fmt.Sprintf(`<circle r="%s"%s/>`, num(svgR), attrs)
	case Tag:
		return fmt.Sprintf(
			`<rect x="%s" y="%s" width="%s" height="%s" rx="%s"%s/>`,
			num(-hw),
			num(-hh),
			num(svgW),
			num(svgH),
			num(hh),
			attrs,
		)
	case Note:
		return fmt.Sprintf(
			`<path d="M%s %s H%s L%s %s V%s H%s Z"%s/>`,
			num(-hw),
			num(-hh),
			num(hw-12),
			num(hw),
			num(-hh+12),
			num(hh),
			num(-hw),
			attrs,
		)
	case Saved:
		return fmt.Sprintf(
			`<path d="M%s %s H%s V%s L0 %s L%s %s Z"%s/>`,
			num(-hw),
			num(-hh),
			num(hw),
			num(hh),
			num(hh-12),
			num(-hw),
			num(hh),
			attrs,
		)
	case Plan:
		return fmt.Sprintf(
			`<rect x="%s" y="%s" width="%s" height="%s" rx="4"%s/>`,
			num(-hw),
			num(-hh),
			num(svgW),
			num(svgH),
			attrs,
		)
	case Reader:
		return fmt.Sprintf(
			`<rect x="%s" y="%s" width="%s" height="%s" rx="2"%s/>`,
			num(-hw),
			num(-hh),
			num(svgW),
			num(svgH),
			attrs,
		)
	default:
		return fmt.Sprintf(
			`<rect x="%s" y="%s" width="%s" height="%s" rx="10"%s/>`,
			num(-hw),
			num(-hh),
			num(svgW),
			num(svgH),
			attrs,
		)
	}
}

// edgeDash is the dash pattern of an edge kind; a vanished edge is always dashed.
func edgeDash(k EdgeKind, vanished bool) string {
	if vanished {
		return "4 4"
	}
	switch k {
	case KindNoteLink:
		return "8 4"
	case KindRelation:
		return "0.1 5"
	case KindTag:
		return "0.1 3"
	}
	return ""
}

var svgEdgeKinds = []EdgeKind{KindLink, KindNoteLink, KindRelation, KindManual}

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
