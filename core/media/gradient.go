package media

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"
)

// Gradient kinds.
const (
	GradientLinear = "linear"
	GradientRadial = "radial"
	GradientMesh   = "mesh"
)

// Stop is one colour of a linear or radial gradient, Pos percent (0 to 100) along it.
type Stop struct {
	Color string `json:"color"` // #rrggbb
	Pos   int    `json:"pos"`
}

// Gradient is a background that is not one flat colour. Like Edit.Background it fills transparent
// areas and any canvas padding.
type Gradient struct {
	Kind string `json:"kind"` // linear, radial or mesh
	// Angle is for linear, in degrees as in CSS: 0 runs bottom to top, 90 left to right, 180 top to bottom.
	Angle int `json:"angle,omitempty"`
	// Stops (2 to 8) are for linear and radial.
	Stops []Stop `json:"stops,omitempty"`
	// Center is for radial: "middle" (the default), "top" or "corner" (top left). The circle reaches the farthest corner.
	Center string `json:"center,omitempty"`
	// Colors is for mesh: four #rrggbb corners, top left, top right, bottom left, bottom right, blended smoothly.
	Colors []string `json:"colors,omitempty"`
}

const maxStops = 8

type stop struct {
	at float64
	c  color.NRGBA
}

func (g Gradient) parsed() (stops []stop, mesh [4]color.NRGBA, err error) {
	switch g.Kind {
	case GradientLinear, GradientRadial:
		if len(g.Stops) < 2 || len(g.Stops) > maxStops {
			return nil, mesh, fmt.Errorf("%w: a gradient needs 2 to %d colours", ErrEdit, maxStops)
		}
		for _, s := range g.Stops {
			c, err := ParseColor(s.Color)
			if err != nil {
				return nil, mesh, err
			}
			if s.Pos < 0 || s.Pos > 100 {
				return nil, mesh, fmt.Errorf("%w: a colour position is 0 to 100 percent", ErrEdit)
			}
			stops = append(stops, stop{float64(s.Pos) / 100, c})
		}
		sort.SliceStable(stops, func(i, j int) bool { return stops[i].at < stops[j].at })
		if g.Kind == GradientRadial {
			switch g.Center {
			case "", "middle", "top", "corner":
			default:
				return nil, mesh, fmt.Errorf("%w: the centre is middle, top or corner", ErrEdit)
			}
		}
	case GradientMesh:
		if len(g.Colors) != 4 {
			return nil, mesh, fmt.Errorf("%w: a mesh gradient needs four corner colours", ErrEdit)
		}
		for i, s := range g.Colors {
			c, err := ParseColor(s)
			if err != nil {
				return nil, mesh, err
			}
			mesh[i] = c
		}
	default:
		return nil, mesh, fmt.Errorf("%w: the gradient is linear, radial or mesh", ErrEdit)
	}
	return stops, mesh, nil
}

func mix(a, b color.NRGBA, t float64) color.NRGBA {
	l := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return color.NRGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), 255}
}

func at(stops []stop, t float64) color.NRGBA {
	if t <= stops[0].at {
		return stops[0].c
	}
	for i := 1; i < len(stops); i++ {
		if t <= stops[i].at {
			span := stops[i].at - stops[i-1].at
			if span <= 0 {
				return stops[i].c
			}
			return mix(stops[i-1].c, stops[i].c, (t-stops[i-1].at)/span)
		}
	}
	return stops[len(stops)-1].c
}

func smooth(t float64) float64 { return t * t * (3 - 2*t) }

// render paints the gradient on a new w×h image.
func (g Gradient) render(w, h int) (*image.NRGBA, error) {
	stops, mesh, err := g.parsed()
	if err != nil {
		return nil, err
	}
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	fw, fh := float64(w), float64(h)
	switch g.Kind {
	case GradientLinear:
		rad := float64(g.Angle) * math.Pi / 180
		dx, dy := math.Sin(rad), -math.Cos(rad)
		length := math.Abs(fw*dx) + math.Abs(fh*dy)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				t := ((float64(x)+0.5-fw/2)*dx+(float64(y)+0.5-fh/2)*dy)/length + 0.5
				dst.SetNRGBA(x, y, at(stops, t))
			}
		}
	case GradientRadial:
		cx, cy := fw/2, fh/2
		switch g.Center {
		case "top":
			cy = 0
		case "corner":
			cx, cy = 0, 0
		}
		r := math.Max(
			math.Max(math.Hypot(cx, cy), math.Hypot(fw-cx, cy)),
			math.Max(math.Hypot(cx, fh-cy), math.Hypot(fw-cx, fh-cy)),
		)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				dst.SetNRGBA(x, y, at(stops, math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)/r))
			}
		}
	case GradientMesh:
		for y := 0; y < h; y++ {
			v := smooth(math.Min(1, (float64(y)+0.5)/fh))
			for x := 0; x < w; x++ {
				u := smooth(math.Min(1, (float64(x)+0.5)/fw))
				dst.SetNRGBA(x, y, mix(mix(mesh[0], mesh[1], u), mix(mesh[2], mesh[3], u), v))
			}
		}
	}
	return dst, nil
}
