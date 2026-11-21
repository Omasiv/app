package media

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func decodePNG(t *testing.T, data []byte) image.Image {
	t.Helper()
	img, _, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func sameColor(a, b color.Color) bool {
	r1, g1, b1, _ := a.RGBA()
	r2, g2, b2, _ := b.RGBA()
	return r1 == r2 && g1 == g2 && b1 == b2
}

func near(a color.Color, r, g, b uint8, tol int) bool {
	x, y, z, _ := a.RGBA()
	d := func(p uint32, q uint8) bool {
		v := int(p >> 8)
		return v-int(q) <= tol && int(q)-v <= tol
	}
	return d(x, r) && d(y, g) && d(z, b)
}

func TestGradientBackgroundsFillTheCanvas(t *testing.T) {
	// A 10×10 fully transparent picture on a 100×50 canvas shows only the gradient.
	empty := image.NewNRGBA(image.Rect(0, 0, 10, 10))
	src := pngOf(t, empty)
	base := Edit{Format: FormatPNG, CanvasW: 100, CanvasH: 50}

	lin := base
	lin.Gradient = &Gradient{
		Kind:  GradientLinear,
		Angle: 90,
		Stops: []Stop{{"#ff0000", 0}, {"#0000ff", 100}},
	}
	res, err := Apply(src, lin)
	if err != nil {
		t.Fatal(err)
	}
	img := decodePNG(t, res.Data)
	if b := img.Bounds(); b.Dx() != 100 || b.Dy() != 50 {
		t.Fatalf("size = %v", b)
	}
	// Left to right: red at the left edge, blue at the right, the same down a column.
	if !near(img.At(0, 25), 255, 0, 0, 8) || !near(img.At(99, 25), 0, 0, 255, 8) ||
		!sameColor(img.At(0, 0), img.At(0, 49)) {
		t.Errorf("linear 90deg wrong: left %v right %v", img.At(0, 25), img.At(99, 25))
	}

	// 180 degrees runs top to bottom.
	lin.Gradient.Angle = 180
	res, _ = Apply(src, lin)
	img = decodePNG(t, res.Data)
	if !near(img.At(50, 0), 255, 0, 0, 10) || !near(img.At(50, 49), 0, 0, 255, 10) {
		t.Errorf("linear 180deg wrong: top %v bottom %v", img.At(50, 0), img.At(50, 49))
	}

	rad := base
	rad.Gradient = &Gradient{Kind: GradientRadial, Stops: []Stop{{"#ffffff", 0}, {"#000000", 100}}}
	res, err = Apply(src, rad)
	if err != nil {
		t.Fatal(err)
	}
	img = decodePNG(t, res.Data)
	if !near(img.At(50, 25), 255, 255, 255, 12) || !near(img.At(0, 0), 0, 0, 0, 12) {
		t.Errorf("radial wrong: middle %v corner %v", img.At(50, 25), img.At(0, 0))
	}
	rad.Gradient.Center = "corner"
	res, _ = Apply(src, rad)
	if c := decodePNG(t, res.Data).At(0, 0); !near(c, 255, 255, 255, 12) {
		t.Errorf("radial from the corner: top left = %v", c)
	}

	mesh := base
	mesh.Gradient = &Gradient{
		Kind:   GradientMesh,
		Colors: []string{"#ff0000", "#00ff00", "#0000ff", "#ffff00"},
	}
	res, err = Apply(src, mesh)
	if err != nil {
		t.Fatal(err)
	}
	img = decodePNG(t, res.Data)
	if !near(img.At(0, 0), 255, 0, 0, 25) || !near(img.At(99, 0), 0, 255, 0, 25) ||
		!near(img.At(0, 49), 0, 0, 255, 25) ||
		!near(img.At(99, 49), 255, 255, 0, 25) {
		t.Errorf(
			"mesh corners wrong: %v %v %v %v",
			img.At(0, 0),
			img.At(99, 0),
			img.At(0, 49),
			img.At(99, 49),
		)
	}
}

func TestGradientFillsTransparencyWithoutACanvasAndLeavesOpaquePixels(t *testing.T) {
	// Half transparent, half opaque green: the gradient shows only through the transparent half.
	img := image.NewNRGBA(image.Rect(0, 0, 20, 10))
	for y := 0; y < 10; y++ {
		for x := 10; x < 20; x++ {
			img.SetNRGBA(x, y, color.NRGBA{0, 200, 0, 255})
		}
	}
	res, err := Apply(
		pngOf(t, img),
		Edit{
			Format: FormatPNG,
			Gradient: &Gradient{
				Kind:  GradientLinear,
				Angle: 0,
				Stops: []Stop{{"#ff0000", 0}, {"#ff0000", 100}},
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	out := decodePNG(t, res.Data)
	if !near(out.At(2, 5), 255, 0, 0, 2) || !near(out.At(15, 5), 0, 200, 0, 2) {
		t.Errorf("transparent %v opaque %v", out.At(2, 5), out.At(15, 5))
	}
}

func TestGradientIsChecked(t *testing.T) {
	src := pngOf(t, photo(20, 20, 255))
	two := []Stop{{"#000000", 0}, {"#ffffff", 100}}
	for name, e := range map[string]Edit{
		"both a colour and a gradient": {Format: FormatPNG, Background: "#ffffff", Gradient: &Gradient{Kind: GradientLinear, Stops: two}},
		"unknown kind":                 {Format: FormatPNG, Gradient: &Gradient{Kind: "conic", Stops: two}},
		"one stop":                     {Format: FormatPNG, Gradient: &Gradient{Kind: GradientLinear, Stops: two[:1]}},
		"too many stops":               {Format: FormatPNG, Gradient: &Gradient{Kind: GradientLinear, Stops: make([]Stop, 9)}},
		"bad colour":                   {Format: FormatPNG, Gradient: &Gradient{Kind: GradientRadial, Stops: []Stop{{"red", 0}, {"#fff", 100}}}},
		"position out of range":        {Format: FormatPNG, Gradient: &Gradient{Kind: GradientLinear, Stops: []Stop{{"#000", 0}, {"#fff", 120}}}},
		"mesh needs four":              {Format: FormatPNG, Gradient: &Gradient{Kind: GradientMesh, Colors: []string{"#000", "#fff"}}},
		"bad radial centre":            {Format: FormatPNG, Gradient: &Gradient{Kind: GradientRadial, Stops: two, Center: "left"}},
	} {
		if _, err := Apply(src, e); !errors.Is(err, ErrEdit) {
			t.Errorf("%s: err = %v, want ErrEdit", name, err)
		}
	}
	// Stops out of order are sorted, not refused.
	if _, err := Apply(src, Edit{Format: FormatPNG, CanvasW: 40, CanvasH: 40, Gradient: &Gradient{Kind: GradientLinear, Stops: []Stop{{"#fff", 100}, {"#000", 0}}}}); err != nil {
		t.Errorf("unordered stops: %v", err)
	}
}
