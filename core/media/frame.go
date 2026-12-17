package media

import (
	"fmt"
	"image"
	"math"
)

// Limits on the frame options, as percents of the shorter side.
const (
	MaxInset  = 40  // the gap between the canvas edge and the picture
	MaxRadius = 50  // a radius of half the side is a circle or a pill
	hundred   = 100 // the divisor for a percent
)

// frame is the framing of a picture on a canvas: each value a percent.
type frame struct {
	inset, outer, inner int
}

func (f frame) any() bool { return f.inset > 0 || f.outer > 0 || f.inner > 0 }

// check refuses values outside the limits.
func (f frame) check() error {
	if f.inset < 0 || f.inset > MaxInset {
		return fmt.Errorf("%w: inset must be 0 to %d", ErrEdit, MaxInset)
	}
	if f.outer < 0 || f.outer > MaxRadius || f.inner < 0 || f.inner > MaxRadius {
		return fmt.Errorf("%w: radius must be 0 to %d", ErrEdit, MaxRadius)
	}
	return nil
}

// radius turns a percent of a side (in pixels) into a corner radius in pixels.
func radius(percent, side int) float64 {
	return float64(percent) * float64(side) / hundred
}

// roundCorners makes the four corners of img round with radius r, by cutting their alpha. Only the
// corner squares are touched, and only pixels near the curve are sampled, so big images stay quick.
func roundCorners(img *image.NRGBA, r float64) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	// Capped so the two corner squares on a side never overlap.
	r = math.Min(r, float64(min(w, h)-1)/2)
	if r <= 0 {
		return
	}
	n := int(math.Ceil(r))
	for y := 0; y < h; y++ {
		cy, okY := cornerCentre(y, h, n, r)
		if !okY {
			continue
		}
		for x := 0; x < w; x++ {
			cx, okX := cornerCentre(x, w, n, r)
			if !okX {
				continue
			}
			// Pixel centre against the corner's circle; the half-diagonal of a pixel is about 0.71.
			d := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)
			i := img.PixOffset(b.Min.X+x, b.Min.Y+y) + 3
			switch {
			case d <= r-0.71:
			case d >= r+0.71:
				img.Pix[i] = 0
			default:
				img.Pix[i] = uint8(float64(img.Pix[i]) * coverage(x, y, cx, cy, r))
			}
		}
	}
}

// cornerCentre says, for a pixel row or column p in a side of length size, the centre of the corner
// circle it lies in, if it lies in a corner square at all.
func cornerCentre(p, size, n int, r float64) (float64, bool) {
	switch {
	case p < n:
		return r, true
	case p >= size-n:
		return float64(size) - r, true
	}
	return 0, false
}

// coverage is the share of a pixel's 4×4 sample points inside the circle.
func coverage(x, y int, cx, cy, r float64) float64 {
	in := 0
	for i := range 4 {
		for j := range 4 {
			sx := float64(x) + (float64(i)+0.5)/4
			sy := float64(y) + (float64(j)+0.5)/4
			if math.Hypot(sx-cx, sy-cy) <= r {
				in++
			}
		}
	}
	return float64(in) / 16
}
