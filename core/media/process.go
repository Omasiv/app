package media

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"path"
	"strings"
	"unicode/utf8"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/webp"
)

// MaxInput is the largest file the library accepts.
const MaxInput = 20 << 20

// DefaultMaxWidth is the width images are shrunk to when the target names none.
const DefaultMaxWidth = 2000

var (
	// ErrTooLarge: the file is over MaxInput bytes.
	ErrTooLarge = fmt.Errorf("media: the file is larger than %d MB", MaxInput>>20)
	// ErrUnsupported: the data is not an image this app can store.
	ErrUnsupported = errors.New("media: not a supported image (JPEG, PNG, GIF, WebP, AVIF or SVG)")
)

// Options control Process.
type Options struct {
	MaxWidth int // images wider are shrunk to it; 0 = no limit
}

// Result is a processed file.
type Result struct {
	Data          []byte
	Ext           string // ".jpg", ".png", ".gif", ".webp", ".avif", ".svg", or the attachment's own
	MIME          string
	Width, Height int  // 0 for SVG and attachments
	Changed       bool // re-encoded (metadata dropped); false = stored as given
}

// Sniff names the image format from its bytes, never from a file name: "jpeg", "png", "gif", "webp", "avif",
// "svg" or "".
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
	if strings.Contains(strings.ToLower(string(head)), "<svg") {
		return "svg"
	}
	return ""
}

var formats = map[string]struct{ ext, mime string }{
	"jpeg": {".jpg", "image/jpeg"},
	"png":  {".png", "image/png"},
	"gif":  {".gif", "image/gif"},
	"webp": {".webp", "image/webp"},
	"avif": {".avif", "image/avif"},
	"svg":  {".svg", "image/svg+xml"},
}

// MIMEOf is the media type of an image's bytes, "" if not an image.
func MIMEOf(data []byte) string { return formats[Sniff(data)].mime }

// Process prepares an image for the site. JPEG and PNG are turned upright (EXIF orientation), shrunk to MaxWidth if
// wider, and re-encoded, which drops EXIF, XMP, GPS and text metadata. GIF (may be animated), WebP, AVIF and SVG are
// stored unchanged.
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
	case "jpeg", "png":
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

// stretch resizes img to exactly w×h, each side capped at the picture's own size (never larger).
func stretch(img image.Image, w, h int) image.Image {
	b := img.Bounds()
	w, h = min(w, b.Dx()), min(h, b.Dy())
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, xdraw.Src, nil)
	return dst
}

// shrink scales img down to maxWidth, keeping its aspect; never up.
func shrink(img image.Image, maxWidth int) image.Image {
	b := img.Bounds()
	if maxWidth <= 0 || b.Dx() <= maxWidth {
		return img
	}
	h := b.Dy() * maxWidth / b.Dx()
	if h < 1 {
		h = 1
	}
	dst := image.NewNRGBA(image.Rect(0, 0, maxWidth, h))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, xdraw.Src, nil)
	return dst
}

// jpegOrientation returns the EXIF orientation (1–8) of a JPEG, 1 if it has none or it cannot be read. Only this one
// tag is read.
func jpegOrientation(data []byte) int {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return 1
	}
	for i := 2; i+4 <= len(data); {
		if data[i] != 0xFF {
			return 1
		}
		marker := data[i+1]
		if marker == 0xDA || marker == 0xD9 { // start of scan, end of image
			return 1
		}
		n := int(binary.BigEndian.Uint16(data[i+2:]))
		end := i + 2 + n
		if n < 2 || end > len(data) {
			return 1
		}
		seg := data[i+4 : end]
		if marker == 0xE1 && len(seg) > 14 && string(seg[:6]) == "Exif\x00\x00" {
			if o := tiffOrientation(seg[6:]); o >= 1 && o <= 8 {
				return o
			}
			return 1
		}
		i = end
	}
	return 1
}

func tiffOrientation(t []byte) int {
	if len(t) < 8 {
		return 1
	}
	var bo binary.ByteOrder
	switch string(t[:2]) {
	case "II":
		bo = binary.LittleEndian
	case "MM":
		bo = binary.BigEndian
	default:
		return 1
	}
	ifd := int(bo.Uint32(t[4:]))
	if ifd < 8 || ifd+2 > len(t) {
		return 1
	}
	count := int(bo.Uint16(t[ifd:]))
	for k := 0; k < count; k++ {
		e := ifd + 2 + 12*k
		if e+12 > len(t) {
			return 1
		}
		if bo.Uint16(t[e:]) == 0x0112 && bo.Uint16(t[e+2:]) == 3 { // orientation, SHORT
			return int(bo.Uint16(t[e+8:]))
		}
	}
	return 1
}

// orient turns img so it displays upright for EXIF orientation o.
func orient(img image.Image, o int) image.Image {
	if o <= 1 || o > 8 {
		return img
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	src := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(src, src.Bounds(), img, b.Min, draw.Src)
	dw, dh := w, h
	if o >= 5 {
		dw, dh = h, w
	}
	dst := image.NewNRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		for x := 0; x < dw; x++ {
			var sx, sy int
			switch o {
			case 2:
				sx, sy = w-1-x, y
			case 3:
				sx, sy = w-1-x, h-1-y
			case 4:
				sx, sy = x, h-1-y
			case 5:
				sx, sy = y, x
			case 6:
				sx, sy = y, h-1-x
			case 7:
				sx, sy = w-1-y, h-1-x
			case 8:
				sx, sy = w-1-y, x
			}
			si, di := src.PixOffset(sx, sy), dst.PixOffset(x, y)
			copy(dst.Pix[di:di+4], src.Pix[si:si+4])
		}
	}
	return dst
}

// Attachment validates a downloadable file and returns its original bytes.
func Attachment(name string, data []byte) (Result, error) {
	if len(data) == 0 || len(data) > MaxInput {
		return Result{}, errors.New("attachments must contain between 1 byte and 20 MiB")
	}
	ext := strings.ToLower(path.Ext(name))
	var mime string
	var valid bool
	switch ext {
	case ".pdf":
		mime, valid = "application/pdf", bytes.HasPrefix(data, []byte("%PDF-"))
	case ".zip":
		mime = "application/zip"
		valid = bytes.HasPrefix(data, []byte("PK\x03\x04")) || bytes.HasPrefix(data, []byte("PK\x05\x06"))
	case ".txt", ".csv":
		mime = "text/plain; charset=utf-8"
		if ext == ".csv" {
			mime = "text/csv; charset=utf-8"
		}
		valid = utf8.Valid(data) && bytes.IndexByte(data, 0) < 0
	default:
		return Result{}, errors.New("choose a PDF, TXT, CSV, or ZIP attachment")
	}
	if !valid {
		return Result{}, fmt.Errorf("attachment content does not match its %s extension", ext)
	}
	return Result{Data: data, Ext: ext, MIME: mime}, nil
}
