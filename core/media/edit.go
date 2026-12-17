package media

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"strconv"
	"strings"

	"github.com/gen2brain/avif"
	"github.com/gen2brain/webp"
	xdraw "golang.org/x/image/draw"
)

// Output formats the editor can write.
const (
	FormatJPEG = "jpeg"
	FormatPNG  = "png"
	FormatWebP = "webp"
	FormatAVIF = "avif"
)

// Rect is a crop box in pixels of the image after rotating and flipping.
type Rect struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

// Edit says how to change an image. Steps run in this order: rotate, flip,
// crop, resize, canvas (padding), background, then encode.
type Edit struct {
	Rotate int   `json:"rotate,omitempty"` // clockwise degrees: 0, 90, 180 or 270
	FlipH  bool  `json:"flipH,omitempty"`
	FlipV  bool  `json:"flipV,omitempty"`
	Crop   *Rect `json:"crop,omitempty"`
	// Width resizes to this many pixels wide, keeping the aspect (never larger than the original); 0 keeps the size.
	Width int `json:"width,omitempty"`
	// Height, with Width, resizes to exactly Width×Height, which may change the aspect; each side is
	// capped at the original's. Without Width it is an error.
	Height int `json:"height,omitempty"`
	// CanvasW and CanvasH, both set, put the image centred on a canvas that size (scaled down to fit, never up).
	CanvasW int `json:"canvasW,omitempty"`
	CanvasH int `json:"canvasH,omitempty"`
	// Inset is the gap between the canvas edge and the picture, 0 to 40 as a percent of the canvas's shorter side.
	Inset int `json:"inset,omitempty"`
	// OuterRadius rounds the canvas corners, and InnerRadius the picture's, each 0 to 50 as a percent of its shorter side.
	OuterRadius int `json:"outerRadius,omitempty"`
	InnerRadius int `json:"innerRadius,omitempty"`
	// Background is a #rrggbb colour put behind the image: it fills transparent areas and any canvas padding. "" leaves transparency (padding is then transparent too).
	Background string `json:"background,omitempty"`
	// Gradient is a background that is not one flat colour; it replaces Background (setting both is an error).
	Gradient *Gradient `json:"gradient,omitempty"`
	Format   string    `json:"format"`
	// Quality is 1-100 for JPEG, WebP and AVIF (0 = a good default). PNG ignores it.
	Quality  int  `json:"quality,omitempty"`
	Lossless bool `json:"lossless,omitempty"` // WebP and AVIF
}

// ErrEdit is returned for an edit that cannot be applied.
var ErrEdit = errors.New("media: cannot apply this edit")

// MaxEditPixels caps what the editor will decode, to keep memory bounded.
const MaxEditPixels = 40_000_000

// Decode reads any image the editor accepts (JPEG, PNG, GIF's first frame,
// WebP, AVIF), turned upright if a JPEG says it is rotated.
func Decode(data []byte) (image.Image, string, error) {
	if len(data) > MaxInput {
		return nil, "", ErrTooLarge
	}
	kind := Sniff(data)
	var img image.Image
	var err error
	switch kind {
	case "jpeg":
		img, err = jpeg.Decode(bytes.NewReader(data))
		if err == nil {
			img = orient(img, jpegOrientation(data))
		}
	case "png":
		img, err = png.Decode(bytes.NewReader(data))
	case "gif":
		img, _, err = image.Decode(bytes.NewReader(data))
	case "webp":
		img, err = webp.Decode(bytes.NewReader(data))
	case "avif":
		img, err = avif.Decode(bytes.NewReader(data))
	default:
		return nil, "", ErrUnsupported
	}
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrUnsupported, err)
	}
	if b := img.Bounds(); b.Dx()*b.Dy() > MaxEditPixels {
		return nil, "", fmt.Errorf(
			"media: the image is %d×%d pixels, too big to edit",
			b.Dx(),
			b.Dy(),
		)
	}
	return img, kind, nil
}

// ParseColor reads #rgb or #rrggbb.
func ParseColor(s string) (color.NRGBA, error) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return color.NRGBA{}, fmt.Errorf("%w: %q is not a colour like #ffffff", ErrEdit, s)
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return color.NRGBA{}, fmt.Errorf("%w: %q is not a colour like #ffffff", ErrEdit, s)
	}
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}, nil
}

// Apply edits data and encodes the result. It never changes data.
func Apply(data []byte, e Edit) (Result, error) {
	img, _, err := Decode(data)
	if err != nil {
		return Result{}, err
	}
	if e.Background != "" && e.Gradient != nil {
		return Result{}, fmt.Errorf(
			"%w: choose a background colour or a gradient, not both",
			ErrEdit,
		)
	}
	var bg func(w, h int) (image.Image, error)
	if e.Background != "" {
		c, err := ParseColor(e.Background)
		if err != nil {
			return Result{}, err
		}
		bg = func(w, h int) (image.Image, error) { return image.NewUniform(c), nil }
	} else if e.Gradient != nil {
		if _, _, err := e.Gradient.parsed(); err != nil {
			return Result{}, err
		}
		bg = func(w, h int) (image.Image, error) { return e.Gradient.render(w, h) }
	}
	switch e.Rotate {
	case 0, 90, 180, 270:
	default:
		return Result{}, fmt.Errorf("%w: rotate must be 0, 90, 180 or 270", ErrEdit)
	}
	img = transform(img, e.Rotate, e.FlipH, e.FlipV)
	if e.Crop != nil {
		b := img.Bounds()
		c := image.Rect(e.Crop.X, e.Crop.Y, e.Crop.X+e.Crop.W, e.Crop.Y+e.Crop.H).
			Intersect(image.Rect(0, 0, b.Dx(), b.Dy()))
		if c.Empty() {
			return Result{}, fmt.Errorf("%w: the crop is outside the image", ErrEdit)
		}
		img = crop(img, c.Add(b.Min))
	}
	if e.Width < 0 || e.Height < 0 || e.CanvasW < 0 || e.CanvasH < 0 ||
		(e.CanvasW > 0) != (e.CanvasH > 0) {
		return Result{}, fmt.Errorf(
			"%w: width and canvas sizes must be positive, and the canvas needs both sides",
			ErrEdit,
		)
	}
	if e.Height > 0 && e.Width == 0 {
		return Result{}, fmt.Errorf("%w: a height needs a width", ErrEdit)
	}
	if e.Height > 0 {
		img = stretch(img, e.Width, e.Height)
	} else if e.Width > 0 {
		img = shrink(img, e.Width)
	}
	if e.CanvasW > 8000 || e.CanvasH > 8000 {
		return Result{}, fmt.Errorf("%w: the canvas is limited to 8000 pixels a side", ErrEdit)
	}
	fr := frame{inset: e.Inset, outer: e.OuterRadius, inner: e.InnerRadius}
	if err := fr.check(); err != nil {
		return Result{}, err
	}
	if fr.any() && e.CanvasW == 0 {
		return Result{}, fmt.Errorf("%w: an inset or a radius needs a canvas", ErrEdit)
	}
	if e.CanvasW > 0 {
		img, err = onCanvas(img, e.CanvasW, e.CanvasH, fr, bg)
	} else if bg != nil {
		b := img.Bounds()
		img, err = flatten(img, bg, b.Dx(), b.Dy())
	}
	if err != nil {
		return Result{}, err
	}
	return encode(img, e)
}

// transform rotates clockwise by r degrees, then flips.
func transform(src image.Image, r int, flipH, flipV bool) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if r == 0 && !flipH && !flipV {
		return src
	}
	dw, dh := w, h
	if r == 90 || r == 270 {
		dw, dh = h, w
	}
	dst := image.NewNRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var nx, ny int
			switch r {
			case 90:
				nx, ny = h-1-y, x
			case 180:
				nx, ny = w-1-x, h-1-y
			case 270:
				nx, ny = y, w-1-x
			default:
				nx, ny = x, y
			}
			if flipH {
				nx = dw - 1 - nx
			}
			if flipV {
				ny = dh - 1 - ny
			}
			dst.Set(nx, ny, src.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

func crop(src image.Image, r image.Rectangle) image.Image {
	dst := image.NewNRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(dst, dst.Bounds(), src, r.Min, draw.Src)
	return dst
}

// flatten puts img on a w×h background (a flat colour or a gradient).
func flatten(
	img image.Image,
	bg func(w, h int) (image.Image, error),
	w, h int,
) (image.Image, error) {
	fill, err := bg(w, h)
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), fill, image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Over)
	return dst, nil
}

// onCanvas centres img on a w×h canvas, scaled down to fit (never up). The inset keeps a margin
// round the picture, the inner radius rounds the picture's corners and the outer radius the canvas's.
func onCanvas(
	img image.Image,
	w, h int,
	fr frame,
	bg func(w, h int) (image.Image, error),
) (image.Image, error) {
	b := img.Bounds()
	margin := min(w, h) * fr.inset / hundred
	aw, ah := max(1, w-2*margin), max(1, h-2*margin)
	iw, ih := b.Dx(), b.Dy()
	if iw > aw || ih > ah {
		scale := min(float64(aw)/float64(iw), float64(ah)/float64(ih))
		iw, ih = max(1, int(float64(iw)*scale)), max(1, int(float64(ih)*scale))
		scaled := image.NewNRGBA(image.Rect(0, 0, iw, ih))
		xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), img, b, xdraw.Src, nil)
		img, b = scaled, scaled.Bounds()
	}
	if fr.inner > 0 {
		pic := image.NewNRGBA(image.Rect(0, 0, iw, ih))
		draw.Draw(pic, pic.Bounds(), img, b.Min, draw.Src)
		roundCorners(pic, radius(fr.inner, min(iw, ih)))
		img, b = pic, pic.Bounds()
	}
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	if bg != nil {
		fill, err := bg(w, h)
		if err != nil {
			return nil, err
		}
		draw.Draw(dst, dst.Bounds(), fill, image.Point{}, draw.Src)
	}
	at := image.Pt((w-iw)/2, (h-ih)/2)
	draw.Draw(dst, image.Rectangle{Min: at, Max: at.Add(image.Pt(iw, ih))}, img, b.Min, draw.Over)
	if fr.outer > 0 {
		roundCorners(dst, radius(fr.outer, min(w, h)))
	}
	return dst, nil
}

func hasAlpha(img image.Image) bool {
	if o, ok := img.(interface{ Opaque() bool }); ok {
		return !o.Opaque()
	}
	return true
}

func encode(img image.Image, e Edit) (Result, error) {
	var out bytes.Buffer
	var err error
	q := e.Quality
	if q < 0 || q > 100 {
		return Result{}, fmt.Errorf("%w: quality must be 1 to 100", ErrEdit)
	}
	var ext, mime string
	switch e.Format {
	case FormatJPEG:
		ext, mime = ".jpg", "image/jpeg"
		if q == 0 {
			q = 85
		}
		// JPEG has no transparency: what is left goes onto white.
		if hasAlpha(img) {
			white := color.NRGBA{255, 255, 255, 255}
			b := img.Bounds()
			img, err = flatten(
				img,
				func(int, int) (image.Image, error) { return image.NewUniform(white), nil },
				b.Dx(),
				b.Dy(),
			)
			if err != nil {
				return Result{}, err
			}
		}
		err = jpeg.Encode(&out, img, &jpeg.Options{Quality: q})
	case FormatPNG:
		ext, mime = ".png", "image/png"
		err = (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&out, img)
	case FormatWebP:
		ext, mime = ".webp", "image/webp"
		if q == 0 {
			q = 80
		}
		err = webp.Encode(&out, img, webp.Options{Quality: q, Lossless: e.Lossless, Method: 4})
	case FormatAVIF:
		ext, mime = ".avif", "image/avif"
		if q == 0 {
			q = 60
		}
		err = avif.Encode(
			&out,
			img,
			avif.Options{
				Quality:           q,
				QualityAlpha:      q,
				Speed:             8,
				Lossless:          e.Lossless,
				ChromaSubsampling: image.YCbCrSubsampleRatio420,
			},
		)
	default:
		return Result{}, fmt.Errorf("%w: the format must be jpeg, png, webp or avif", ErrEdit)
	}
	if err != nil {
		return Result{}, fmt.Errorf("media: encode %s: %w", e.Format, err)
	}
	b := img.Bounds()
	return Result{
		Data:    out.Bytes(),
		Ext:     ext,
		MIME:    mime,
		Width:   b.Dx(),
		Height:  b.Dy(),
		Changed: true,
	}, nil
}
