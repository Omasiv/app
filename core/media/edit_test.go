package media

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

// photo is a gradient with noise-free detail, so lossy formats have something to compress.
func photo(w, h int, alpha uint8) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(
				x,
				y,
				color.NRGBA{uint8(x * 255 / w), uint8(y * 255 / h), uint8((x + y) % 256), alpha},
			)
		}
	}
	return img
}

func pngOf(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestApplyConvertsBetweenFormats(t *testing.T) {
	src := pngOf(t, photo(160, 120, 255))
	var jb bytes.Buffer
	if err := jpeg.Encode(&jb, photo(160, 120, 255), &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, format string
		in           []byte
		sniff        string
	}{
		{"png to webp", FormatWebP, src, "webp"},
		{"png to avif", FormatAVIF, src, "avif"},
		{"png to jpeg", FormatJPEG, src, "jpeg"},
		{"jpeg to png", FormatPNG, jb.Bytes(), "png"},
		{"jpeg to webp", FormatWebP, jb.Bytes(), "webp"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, err := Apply(c.in, Edit{Format: c.format, Quality: 70})
			if err != nil {
				t.Fatal(err)
			}
			if Sniff(r.Data) != c.sniff || r.Width != 160 || r.Height != 120 {
				t.Fatalf("sniff = %q, %d×%d", Sniff(r.Data), r.Width, r.Height)
			}
			// What was written can be read back.
			img, _, err := Decode(r.Data)
			if err != nil || img.Bounds().Dx() != 160 {
				t.Fatalf("read back: %v", err)
			}
		})
	}
}

func TestLossyWebPIsSmallerThanJPEGAtSimilarQuality(t *testing.T) {
	var jb bytes.Buffer
	if err := jpeg.Encode(&jb, photo(400, 300, 255), &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	r, err := Apply(jb.Bytes(), Edit{Format: FormatWebP, Quality: 75})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Data) >= jb.Len() {
		t.Errorf(
			"webp %d bytes, jpeg %d bytes: lossy webp should be smaller",
			len(r.Data),
			jb.Len(),
		)
	}
}

func TestApplyGeometryAndBackground(t *testing.T) {
	src := pngOf(t, photo(100, 50, 0)) // fully transparent
	// Rotate swaps the sides; crop then limits them.
	r, err := Apply(src, Edit{Rotate: 90, Crop: &Rect{X: 0, Y: 0, W: 30, H: 40}, Format: FormatPNG})
	if err != nil || r.Width != 30 || r.Height != 40 {
		t.Fatalf("rotate+crop = %d×%d, %v", r.Width, r.Height, err)
	}
	// A background fills transparency, so the first pixel is opaque and the colour asked for.
	r, err = Apply(src, Edit{Background: "#ff0000", Format: FormatPNG})
	if err != nil {
		t.Fatal(err)
	}
	img, _, _ := Decode(r.Data)
	if c := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA); c.R != 255 || c.G != 0 ||
		c.A != 255 {
		t.Fatalf("pixel = %+v, want solid red", c)
	}
	// A canvas pads the image to the size asked for, in the background colour.
	r, err = Apply(
		pngOf(t, photo(40, 40, 255)),
		Edit{CanvasW: 100, CanvasH: 60, Background: "#ffffff", Format: FormatPNG},
	)
	if err != nil || r.Width != 100 || r.Height != 60 {
		t.Fatalf("canvas = %d×%d, %v", r.Width, r.Height, err)
	}
	img, _, _ = Decode(r.Data)
	if c := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA); c.R != 255 || c.G != 255 ||
		c.B != 255 {
		t.Fatalf("padding = %+v, want white", c)
	}
	// Resizing never enlarges.
	r, err = Apply(src, Edit{Width: 400, Format: FormatPNG})
	if err != nil || r.Width != 100 {
		t.Fatalf("resize = %d, %v", r.Width, err)
	}
	r, err = Apply(src, Edit{Width: 40, Format: FormatPNG})
	if err != nil || r.Width != 40 || r.Height != 20 {
		t.Fatalf("shrink = %d×%d, %v", r.Width, r.Height, err)
	}
}

func TestApplyRefusesBadEdits(t *testing.T) {
	src := pngOf(t, photo(20, 20, 255))
	for name, e := range map[string]Edit{
		"rotate 45":        {Rotate: 45, Format: FormatPNG},
		"unknown format":   {Format: "bmp"},
		"bad colour":       {Background: "red", Format: FormatPNG},
		"crop outside":     {Crop: &Rect{X: 50, Y: 50, W: 5, H: 5}, Format: FormatPNG},
		"half a canvas":    {CanvasW: 50, Format: FormatPNG},
		"huge canvas":      {CanvasW: 9000, CanvasH: 9000, Format: FormatPNG},
		"quality too high": {Quality: 101, Format: FormatJPEG},
	} {
		if _, err := Apply(src, e); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := Apply([]byte("not an image"), Edit{Format: FormatPNG}); err == nil {
		t.Error("garbage accepted")
	}
}
