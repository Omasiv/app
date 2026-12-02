package media

import (
	"image"
	"image/color"
	"testing"
)

// solid is an opaque picture of one colour.
func solid(w, h int, c color.NRGBA) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
	return img
}

func pixelAt(t *testing.T, data []byte, x, y int) color.NRGBA {
	t.Helper()
	img, _, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
}

var (
	red  = color.NRGBA{255, 0, 0, 255}
	blue = color.NRGBA{0, 0, 255, 255}
)

func TestInsetKeepsAMarginRoundThePicture(t *testing.T) {
	// A 200×100 picture on a 100×100 canvas with a 10% inset: the margin is 10px, so the picture
	// fits an 80×80 box and comes out 80×40, centred.
	r, err := Apply(
		pngOf(t, solid(200, 100, blue)),
		Edit{CanvasW: 100, CanvasH: 100, Inset: 10, Background: "#ff0000", Format: FormatPNG},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := pixelAt(t, r.Data, 5, 50); got != red {
		t.Errorf("margin = %+v, want the background", got)
	}
	if got := pixelAt(t, r.Data, 50, 50); got != blue {
		t.Errorf("centre = %+v, want the picture", got)
	}
	if got := pixelAt(t, r.Data, 50, 15); got != red {
		t.Errorf("above the picture = %+v, want the background", got)
	}
}

func TestOuterRadiusRoundsTheCanvasCorners(t *testing.T) {
	r, err := Apply(
		pngOf(t, solid(100, 100, blue)),
		Edit{CanvasW: 100, CanvasH: 100, OuterRadius: 50, Format: FormatPNG},
	)
	if err != nil {
		t.Fatal(err)
	}
	// A circle: the corners are cut away and the middle is kept.
	if a := pixelAt(t, r.Data, 0, 0).A; a != 0 {
		t.Errorf("corner alpha = %d, want 0", a)
	}
	if a := pixelAt(t, r.Data, 99, 99).A; a != 0 {
		t.Errorf("far corner alpha = %d, want 0", a)
	}
	if got := pixelAt(t, r.Data, 50, 50); got != blue {
		t.Errorf("centre = %+v, want the picture", got)
	}
	if a := pixelAt(t, r.Data, 50, 0).A; a != 255 {
		t.Errorf("edge midpoint alpha = %d, want 255", a)
	}
}

func TestInnerRadiusRoundsThePicture(t *testing.T) {
	r, err := Apply(
		pngOf(t, solid(100, 100, blue)),
		Edit{CanvasW: 100, CanvasH: 100, InnerRadius: 50, Background: "#ff0000", Format: FormatPNG},
	)
	if err != nil {
		t.Fatal(err)
	}
	// The picture's corners show the background; the middle is the picture.
	if got := pixelAt(t, r.Data, 0, 0); got != red {
		t.Errorf("picture corner = %+v, want the background", got)
	}
	if got := pixelAt(t, r.Data, 50, 50); got != blue {
		t.Errorf("centre = %+v, want the picture", got)
	}
}

func TestRadiusCornersAreSmoothNotStepped(t *testing.T) {
	r, err := Apply(
		pngOf(t, solid(100, 100, blue)),
		Edit{CanvasW: 100, CanvasH: 100, OuterRadius: 30, Format: FormatPNG},
	)
	if err != nil {
		t.Fatal(err)
	}
	// Along the diagonal of a 30px corner the edge pixel is partly covered, so its alpha is between
	// 0 and 255.
	var partial bool
	for i := range 30 {
		if a := pixelAt(t, r.Data, i, i).A; a > 0 && a < 255 {
			partial = true
		}
	}
	if !partial {
		t.Error("no anti-aliased pixel along the corner curve")
	}
}

func TestFrameOptionsAreChecked(t *testing.T) {
	src := pngOf(t, solid(20, 20, blue))
	for name, e := range map[string]Edit{
		"inset without a canvas":  {Inset: 10, Format: FormatPNG},
		"radius without a canvas": {OuterRadius: 10, Format: FormatPNG},
		"inset too big":           {CanvasW: 50, CanvasH: 50, Inset: MaxInset + 1, Format: FormatPNG},
		"negative inset":          {CanvasW: 50, CanvasH: 50, Inset: -1, Format: FormatPNG},
		"outer radius too big":    {CanvasW: 50, CanvasH: 50, OuterRadius: MaxRadius + 1, Format: FormatPNG},
		"inner radius negative":   {CanvasW: 50, CanvasH: 50, InnerRadius: -5, Format: FormatPNG},
	} {
		if _, err := Apply(src, e); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestHeightResizesExactlyAndNeverEnlarges(t *testing.T) {
	src := pngOf(t, solid(200, 100, blue))
	r, err := Apply(src, Edit{Width: 100, Height: 100, Format: FormatPNG})
	if err != nil || r.Width != 100 || r.Height != 100 {
		t.Fatalf("stretch = %d×%d, %v", r.Width, r.Height, err)
	}
	// Each side is capped at the original's: a bigger request gives the original's size.
	r, err = Apply(src, Edit{Width: 500, Height: 500, Format: FormatPNG})
	if err != nil || r.Width != 200 || r.Height != 100 {
		t.Fatalf("capped = %d×%d, %v", r.Width, r.Height, err)
	}
	if _, err := Apply(src, Edit{Height: 50, Format: FormatPNG}); err == nil {
		t.Error("height without a width accepted")
	}
}
