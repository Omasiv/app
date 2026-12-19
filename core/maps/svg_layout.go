package maps

import (
	"fmt"
	"math"
	"sort"
)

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
