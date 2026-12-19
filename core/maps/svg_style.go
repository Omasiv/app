package maps

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"math"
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
