package media

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"strings"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/webp"
)

// MaxInput is the largest image Process accepts.
const MaxInput = 20 << 20

var (
	// ErrTooLarge: the image is over MaxInput bytes.
	ErrTooLarge = fmt.Errorf("media: the image is larger than %d MB", MaxInput>>20)
	// ErrUnsupported: the data is not an image this app can store.
	ErrUnsupported = errors.New("media: not a supported image (JPEG, PNG, GIF, WebP, AVIF or SVG)")
)

// Options control Process.
type Options struct {
	MaxWidth int // images wider are shrunk to it; 0 = no limit
}

// Result is a processed image.
type Result struct {
	Data          []byte
	Ext           string // ".jpg", ".png", ".gif", ".webp", ".avif", ".svg"
	MIME          string
	Width, Height int  // 0 for SVG
	Changed       bool // re-encoded (metadata dropped); false = stored as given
}

// Sniff names the image format from its bytes, never from a file name:
// "jpeg", "png", "gif", "webp", "avif", "svg" or "".
func Sniff(data []byte) string {
	switch {
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}):
		return "jpeg"
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return "png"
	case bytes.HasPrefix(data, []byte("GIF87a")), bytes.HasPrefix(data, []byte("GIF89a")):
		return "gif"
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return "webp"
	case len(data) >= 12 && string(data[4:8]) == "ftyp" && (string(data[8:12]) == "avif" || string(data[8:12]) == "avis"):
		return "avif"
	}
	head := data
	if len(head) > 1024 {
		head = head[:1024]
	}
	if s := strings.ToLower(string(head)); strings.Contains(s, "<svg") {
		return "svg"
	}
	return ""
}

var formats = map[string]struct{ ext, mime string }{
	"jpeg": {".jpg", "image/jpeg"}, "png": {".png", "image/png"}, "gif": {".gif", "image/gif"},
	"webp": {
		".webp",
		"image/webp",
	}, "avif": {".avif", "image/avif"}, "svg": {".svg", "image/svg+xml"},
}

// MIMEOf is the media type of an image's bytes, "" if not an image.
func MIMEOf(data []byte) string { return formats[Sniff(data)].mime }

// Process prepares an image for the site. JPEG and PNG are turned upright
// (EXIF orientation), shrunk to MaxWidth if wider, and re-encoded, which
// drops EXIF, XMP, GPS and text metadata. GIF (may be animated), WebP, AVIF
// and SVG are stored unchanged.
func Process(data []byte, opts Options) (Result, error) {
	if len(data) > MaxInput {
		return Result{}, ErrTooLarge
	}
	kind := Sniff(data)
	f, ok := formats[kind]
	if !ok {
		return Result{}, ErrUnsupported
	}
	r := Result{Data: data, Ext: f.ext, MIME: f.mime}
	switch kind {
	case "jpeg", "png":
	case "gif":
		cfg, err := gif.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return Result{}, fmt.Errorf("%w: %v", ErrUnsupported, err)
		}
		r.Width, r.Height = cfg.Width, cfg.Height
		return r, nil
	case "webp":
		if cfg, err := webp.DecodeConfig(bytes.NewReader(data)); err == nil {
			r.Width, r.Height = cfg.Width, cfg.Height
		}
		return r, nil
	default:
		return r, nil
	}

	var img image.Image
	var err error
	if kind == "jpeg" {
		img, err = jpeg.Decode(bytes.NewReader(data))
		if err == nil {
			img = orient(img, jpegOrientation(data))
		}
	} else {
		img, err = png.Decode(bytes.NewReader(data))
	}
	if err != nil {
		return Result{}, fmt.Errorf("%w: %v", ErrUnsupported, err)
	}
	img = shrink(img, opts.MaxWidth)
	var out bytes.Buffer
	if kind == "jpeg" {
		err = jpeg.Encode(&out, img, &jpeg.Options{Quality: 85})
	} else {
		err = (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&out, img)
	}
	if err != nil {
		return Result{}, fmt.Errorf("media: encode: %w", err)
	}
	b := img.Bounds()
	r.Data, r.Width, r.Height, r.Changed = out.Bytes(), b.Dx(), b.Dy(), true
	return r, nil
}

// shrink scales img down to maxWidth, keeping its aspect; never up.
// stretch resizes to exactly w×h, each side capped at the picture's own size (never larger).
func stretch(img image.Image, w, h int) image.Image {
	b := img.Bounds()
	w, h = min(w, b.Dx()), min(h, b.Dy())
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, xdraw.Src, nil)
	return dst
}

func shrink(img image.Image, maxWidth int) image.Image {
	b := img.Bounds()
	if maxWidth <= 0 || b.Dx() <= maxWidth {
		return img
	}
	h := max(1, b.Dy()*maxWidth/b.Dx())
	dst := image.NewNRGBA(image.Rect(0, 0, maxWidth, h))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, xdraw.Src, nil)
	return dst
}
