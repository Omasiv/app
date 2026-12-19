package media

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/go-git/go-git/v5/plumbing"
	"golang.org/x/image/webp"
)

// ErrConvertTo: a conversion goes to JPEG or PNG; those are the formats the app can write.
var ErrConvertTo = errors.New("media: convert to JPEG or PNG")

// ErrSameFormat: the file is already in that format.
var ErrSameFormat = errors.New("media: the file is already in that format")

// ConvertResult is a conversion: the new file, the entries whose drafts now point at it, and the entries that use the
// original but were left alone because they already have a draft, which the author must update by hand.
type ConvertResult struct {
	Ref     Ref     `json:"ref"`
	Entries []Usage `json:"entries"`
	Skipped []Usage `json:"skipped"`
}

// Transcode decodes an image and encodes it as JPEG or PNG. A transparent picture goes onto white for JPEG, which has no
// transparency. Its EXIF orientation is applied, as Process does.
func Transcode(data []byte, ext string) ([]byte, int, int, error) {
	var img image.Image
	var err error
	switch Sniff(data) {
	case "jpeg":
		img, err = jpeg.Decode(bytes.NewReader(data))
		if err == nil {
			img = orient(img, jpegOrientation(data))
		}
	case "png":
		img, err = png.Decode(bytes.NewReader(data))
	case "gif":
		img, err = gif.Decode(bytes.NewReader(data))
	case "webp":
		img, err = webp.Decode(bytes.NewReader(data))
	default:
		return nil, 0, 0, fmt.Errorf("%w: this image cannot be converted", ErrUnsupported)
	}
	if err != nil {
		return nil, 0, 0, fmt.Errorf("%w: %v", ErrUnsupported, err)
	}
	b := img.Bounds()
	var out bytes.Buffer
	switch ext {
	case ".jpg":
		white := image.NewRGBA(b)
		draw.Draw(white, b, image.NewUniform(color.White), image.Point{}, draw.Src)
		draw.Draw(white, b, img, b.Min, draw.Over)
		err = jpeg.Encode(&out, white, &jpeg.Options{Quality: 85})
	case ".png":
		err = png.Encode(&out, img)
	default:
		return nil, 0, 0, ErrConvertTo
	}
	if err != nil {
		return nil, 0, 0, fmt.Errorf("media: encode: %w", err)
	}
	return out.Bytes(), b.Dx(), b.Dy(), nil
}

// Convert writes a copy of the repository image at p in another format (JPEG or PNG) on the publish branch. The
// original is kept. Each entry that refers to the image gets a draft that refers to the copy instead: the entries are
// not changed on the publish branch.
func Convert(ctx context.Context, t Target, snap content.Snapshot, p, toExt string, author repo.Signature, now time.Time) (ConvertResult, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return ConvertResult{}, err
	}
	m, ok := repoTargetFor(sc.Media, p)
	if !ok {
		return ConvertResult{}, invalid(ErrNotInMedia)
	}
	toExt = strings.ToLower(toExt)
	if toExt != ".jpg" && toExt != ".png" {
		return ConvertResult{}, invalid(ErrConvertTo)
	}
	if strings.EqualFold(path.Ext(p), toExt) {
		return ConvertResult{}, invalid(ErrSameFormat)
	}
	if err := snap.Ensure(p); err != nil {
		return ConvertResult{}, err
	}
	data, err := fs.ReadFile(snap.Main, p)
	if err != nil {
		return ConvertResult{}, invalid(ErrNotInMedia)
	}
	out, w, h, err := Transcode(data, toExt)
	if err != nil {
		return ConvertResult{}, invalid(err)
	}
	dir := path.Dir(p)
	file := FileName(path.Base(p), toExt, func(n string) bool { return taken(snap, path.Join(dir, n)) })
	np := path.Join(dir, file)
	if err := refuseLFS(snap, np); err != nil {
		return ConvertResult{}, err
	}
	if _, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev),
		[]repo.Change{{Path: np, Content: out}}, "Convert media "+p+" to "+np, author); err != nil {
		return ConvertResult{}, err
	}
	res := ConvertResult{
		Ref:     Ref{URL: pageURL(m, np), Path: np, Width: w, Height: h, Warnings: warnings(m)},
		Entries: []Usage{},
		Skipped: []Usage{},
	}
	// The entries are read again after the copy is committed, so each draft starts from the publish branch that holds it.
	oldURL, newURL := pageURL(m, p), pageURL(m, np)
	snap, err = content.Current(ctx, t.Site)
	if err != nil {
		return ConvertResult{}, err
	}
	for _, c := range sc.Collections {
		list, err := content.Entries(snap, c, 0)
		if err != nil {
			return ConvertResult{}, err
		}
		for _, s := range list.Entries {
			e, err := content.Open(snap, c, s.Ref.Path)
			if err != nil {
				continue
			}
			fields := cloneFields(e.Fields)
			changedFields := rewriteValues(fields, oldURL, newURL)
			body, changedBody := rewriteBody(e.Body, oldURL, newURL)
			if !changedFields && !changedBody {
				continue
			}
			if d := draftOf(snap, e.Ref.Path); d != "" {
				// The author is working on this entry in a draft: it is not changed under them.
				res.Skipped = append(res.Skipped, Usage{Collection: c.Name, Path: e.Ref.Path, Draft: d})
				continue
			}
			if !changedBody {
				body = e.Body
			}
			saved, err := content.Save(t.Site, snap, c, content.Edit{
				Ref: e.Ref, Base: e.Base, Fields: fields, Body: &body,
			}, author)
			if err != nil {
				return ConvertResult{}, err
			}
			res.Entries = append(res.Entries, Usage{Collection: c.Name, Path: e.Ref.Path, Draft: saved.Draft})
		}
	}
	return res, nil
}

// cloneFields copies the top level of an entry's fields, so a rewrite does not change the opened entry.
func cloneFields(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// rewriteValues replaces every string value equal to old, at any depth of maps and lists, with new. It reports whether
// anything changed. The maps and lists it walks are copies made by the caller.
func rewriteValues(v map[string]any, old, new string) bool {
	changed := false
	for k, val := range v {
		nv, ch := rewriteValue(val, old, new)
		if ch {
			v[k] = nv
			changed = true
		}
	}
	return changed
}

func rewriteValue(v any, old, new string) (any, bool) {
	switch x := v.(type) {
	case string:
		if x == old {
			return new, true
		}
	case map[string]any:
		return x, rewriteValues(x, old, new)
	case []any:
		changed := false
		for i, item := range x {
			if nv, ch := rewriteValue(item, old, new); ch {
				x[i] = nv
				changed = true
			}
		}
		return x, changed
	}
	return v, false
}

// rewriteBody replaces the destination of each link and image in a Markdown body that is old with new.
func rewriteBody(body, old, new string) (string, bool) {
	out := strings.ReplaceAll(body, "]("+old+")", "]("+new+")")
	out = strings.ReplaceAll(out, "]("+old+" ", "]("+new+" ")
	return out, out != body
}
