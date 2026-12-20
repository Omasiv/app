package maps

import (
	"math"
	"math/rand/v2"
	"sort"
)

const (
	// arrangeIdeal is the length that a line relaxes to, in map units.
	arrangeIdeal = 160.0
	// arrangeGap is the least distance between two nodes when one of them is placed here.
	arrangeGap = 80.0
	// arrangeWork bounds the pair steps of a large map: a pass costs about n*n.
	arrangeWork = 60000
)

// Arrange places every node of g that has no saved position, around the ones that have one (ADR 0142). Linked nodes come
// close together and the others move apart. A saved position is returned as it is. The same graph always gives the same
// places. It is a pure function, after pressroom's forceLayout.
func Arrange(g Graph) map[string]Position {
	out := make(map[string]Position, len(g.Nodes))
	var fixed, free []string
	for _, n := range g.Nodes {
		if n.X != nil && n.Y != nil {
			out[n.Key] = Position{X: *n.X, Y: *n.Y}
			fixed = append(fixed, n.Key)
		} else {
			free = append(free, n.Key)
		}
	}
	if len(free) == 0 {
		return out
	}
	sort.Strings(fixed)
	sort.Strings(free)
	keys := append(fixed, free...)
	nFixed, n := len(fixed), len(keys)
	index := make(map[string]int, n)
	at := make([]Position, n)
	var centre Position
	for i, k := range keys {
		index[k] = i
		if i < nFixed {
			at[i] = out[k]
			centre.X += at[i].X / float64(nFixed)
			centre.Y += at[i].Y / float64(nFixed)
		}
	}
	// The seed is fixed on purpose: the places must not differ between two reads.
	rnd := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // places on a canvas, not a secret
	radius := math.Max(arrangeIdeal, math.Sqrt(float64(len(free)))*arrangeIdeal*0.6)
	for i := nFixed; i < n; i++ {
		angle := 2*math.Pi*float64(i-nFixed)/float64(len(free)) + rnd.Float64()*0.2
		r := radius * (0.8 + rnd.Float64()*0.4)
		at[i] = Position{X: centre.X + math.Cos(angle)*r, Y: centre.Y + math.Sin(angle)*r}
	}
	var lines [][2]int
	for _, e := range g.Edges {
		a, okA := index[e.From]
		b, okB := index[e.To]
		if okA && okB && a != b {
			lines = append(lines, [2]int{a, b})
		}
	}
	// apart is the unit vector from b to a and their distance. Two nodes at one place get a direction at random.
	apart := func(a, b int) (ux, uy, d float64) {
		dx, dy := at[a].X-at[b].X, at[a].Y-at[b].Y
		d = math.Hypot(dx, dy)
		if d < 1e-6 {
			angle := rnd.Float64() * 2 * math.Pi
			return math.Cos(angle), math.Sin(angle), 1e-6
		}
		return dx / d, dy / d, d
	}
	passes := min(200, max(30, arrangeWork/n))
	push := make([]Position, n)
	for pass := range passes {
		clear(push)
		for i := range n {
			for j := max(i+1, nFixed); j < n; j++ {
				ux, uy, d := apart(i, j)
				f := arrangeIdeal * arrangeIdeal / math.Max(d, 1)
				push[i].X += ux * f
				push[i].Y += uy * f
				push[j].X -= ux * f
				push[j].Y -= uy * f
			}
		}
		for _, l := range lines {
			ux, uy, d := apart(l[0], l[1])
			f := d * d / arrangeIdeal
			push[l[0]].X -= ux * f
			push[l[0]].Y -= uy * f
			push[l[1]].X += ux * f
			push[l[1]].Y += uy * f
		}
		most := arrangeIdeal*(1-float64(pass)/float64(passes))*0.5 + 1
		for i := nFixed; i < n; i++ {
			// A light pull to the middle keeps nodes without a line from drifting away.
			dx := push[i].X - (at[i].X-centre.X)*0.5
			dy := push[i].Y - (at[i].Y-centre.Y)*0.5
			if d := math.Hypot(dx, dy); d > 0 {
				step := math.Min(d, most) / d
				at[i].X += dx * step
				at[i].Y += dy * step
			}
		}
	}
	for range 400 {
		moved := false
		for i := range n {
			for j := max(i+1, nFixed); j < n; j++ {
				ux, uy, d := apart(i, j)
				if d >= arrangeGap {
					continue
				}
				by := arrangeGap - d + 0.5
				if i >= nFixed {
					by /= 2
					at[i].X += ux * by
					at[i].Y += uy * by
				}
				at[j].X -= ux * by
				at[j].Y -= uy * by
				moved = true
			}
		}
		if !moved {
			break
		}
	}
	for i := nFixed; i < n; i++ {
		// Whole units are enough, and they keep layout.yml short.
		out[keys[i]] = Position{X: math.Round(at[i].X), Y: math.Round(at[i].Y)}
	}
	return out
}
