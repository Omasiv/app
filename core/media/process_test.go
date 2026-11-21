package media

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"
)

func testImage(w, h int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.NRGBA{uint8(x), uint8(y), 128, 255})
		}
	}
	// A red mark in the top-left corner, to check orientation.
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.NRGBA{255, 0, 0, 255})
		}
	}
	return img
}

// exifSegment is an APP1 segment with orientation o and a fake GPS string.
func exifSegment(o uint16) []byte {
	var t bytes.Buffer
	t.WriteString("MM\x00\x2a")
	binary.Write(&t, binary.BigEndian, uint32(8))
	binary.Write(&t, binary.BigEndian, uint16(1))
	binary.Write(&t, binary.BigEndian, []uint16{0x0112, 3})
	binary.Write(&t, binary.BigEndian, uint32(1))
	binary.Write(&t, binary.BigEndian, []uint16{o, 0})
	binary.Write(&t, binary.BigEndian, uint32(0))
	t.WriteString("GPS 51.5007N 0.1246W SECRET")
	payload := append([]byte("Exif\x00\x00"), t.Bytes()...)
	seg := []byte{0xFF, 0xE1, 0, 0}
	binary.BigEndian.PutUint16(seg[2:], uint16(len(payload)+2))
	return append(seg, payload...)
}

func jpegWithExif(t *testing.T, w, h int, o uint16) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, testImage(w, h), &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	data := b.Bytes()
	return append(append(append([]byte{}, data[:2]...), exifSegment(o)...), data[2:]...)
}

func TestProcessJPEGStripsAndRotates(t *testing.T) {
	in := jpegWithExif(t, 40, 20, 6)
	if jpegOrientation(in) != 6 {
		t.Fatalf("orientation = %d", jpegOrientation(in))
	}
	r, err := Process(in, Options{MaxWidth: 2400})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(r.Data, []byte("Exif")) || bytes.Contains(r.Data, []byte("SECRET")) {
		t.Fatal("EXIF survived")
	}
	if r.Width != 20 || r.Height != 40 || r.Ext != ".jpg" || r.MIME != "image/jpeg" || !r.Changed {
		t.Fatalf("result %dx%d %s %s changed=%v", r.Width, r.Height, r.Ext, r.MIME, r.Changed)
	}
	img, err := jpeg.Decode(bytes.NewReader(r.Data))
	if err != nil {
		t.Fatal(err)
	}
	// Rotated 90° clockwise: the red top-left mark is now top-right.
	if c := color.NRGBAModel.Convert(img.At(18, 1)).(color.NRGBA); c.R < 200 || c.G > 60 {
		t.Fatalf("top-right = %v, want red", c)
	}
}

func TestOrientAll(t *testing.T) {
	src := testImage(6, 3)
	for o := 1; o <= 8; o++ {
		b := orient(src, o).Bounds()
		w, h := 6, 3
		if o >= 5 {
			w, h = 3, 6
		}
		if b.Dx() != w || b.Dy() != h {
			t.Errorf("orientation %d: %v", o, b)
		}
	}
}

func TestProcessShrinksNeverGrows(t *testing.T) {
	var b bytes.Buffer
	jpeg.Encode(&b, testImage(300, 100), nil)
	r, err := Process(b.Bytes(), Options{MaxWidth: 150})
	if err != nil || r.Width != 150 || r.Height != 50 {
		t.Fatalf("shrink: %dx%d, %v", r.Width, r.Height, err)
	}
	r, err = Process(b.Bytes(), Options{MaxWidth: 1000})
	if err != nil || r.Width != 300 || r.Height != 100 {
		t.Fatalf("no upscale: %dx%d, %v", r.Width, r.Height, err)
	}
}

func pngChunk(typ string, data []byte) []byte {
	out := binary.BigEndian.AppendUint32(nil, uint32(len(data)))
	out = append(out, typ...)
	out = append(out, data...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(append([]byte(typ), data...)))
}

func TestProcessPNGStrips(t *testing.T) {
	var b bytes.Buffer
	png.Encode(&b, testImage(10, 10))
	data := b.Bytes()
	iend := len(data) - 12
	in := append(
		append(
			append([]byte{}, data[:iend]...),
			pngChunk("tEXt", []byte("Author\x00SECRETNAME"))...),
		pngChunk("eXIf", []byte("MM\x00\x2aSECRETEXIF"))...)
	in = append(in, data[iend:]...)
	if _, err := png.Decode(bytes.NewReader(in)); err != nil {
		t.Fatalf("test PNG invalid: %v", err)
	}
	r, err := Process(in, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(r.Data, []byte("SECRET")) || r.Ext != ".png" || r.Width != 10 {
		t.Fatalf("PNG metadata survived or wrong result: %s %d", r.Ext, r.Width)
	}
}

func TestProcessStoresOthersUnchanged(t *testing.T) {
	var g bytes.Buffer
	gif.Encode(&g, testImage(8, 5), nil)
	webpHead := append([]byte("RIFF\x00\x00\x00\x00WEBPVP8 "), make([]byte, 20)...)
	avif := append([]byte("\x00\x00\x00\x1cftypavif"), make([]byte, 20)...)
	svg := []byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"/>`)
	for name, c := range map[string]struct {
		data []byte
		ext  string
	}{"gif": {g.Bytes(), ".gif"}, "webp": {webpHead, ".webp"}, "avif": {avif, ".avif"}, "svg": {svg, ".svg"}} {
		r, err := Process(c.data, Options{MaxWidth: 2})
		if err != nil || !bytes.Equal(r.Data, c.data) || r.Ext != c.ext || r.Changed {
			t.Errorf("%s: %+v, %v", name, r.Ext, err)
		}
	}
}

func TestProcessRefuses(t *testing.T) {
	if _, err := Process(make([]byte, MaxInput+1), Options{}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("too large: %v", err)
	}
	if _, err := Process([]byte("hello, not an image"), Options{}); !errors.Is(
		err,
		ErrUnsupported,
	) {
		t.Errorf("garbage: %v", err)
	}
	// A JPEG header with broken data.
	if _, err := Process([]byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 2}, Options{}); !errors.Is(
		err,
		ErrUnsupported,
	) {
		t.Errorf("broken jpeg: %v", err)
	}
}
