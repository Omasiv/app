package bridge

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Omasiv/app/core/media"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// Image edits and metadata (ADRs 0056). An edit crosses as a wire.MediaEdit in JSON; a preview comes back base64; a saved
// edit is a new file beside the original. Metadata is saved in a draft, and a save from an old base is refused as stale.

// mediaEditFromWire is the core's edit for a wire edit.
func mediaEditFromWire(w wire.MediaEdit) media.Edit {
	e := media.Edit{
		Rotate: w.Rotate, FlipH: w.FlipH, FlipV: w.FlipV,
		Width: w.Width, Height: w.Height, CanvasW: w.CanvasW, CanvasH: w.CanvasH,
		Inset: w.Inset, OuterRadius: w.OuterRadius, InnerRadius: w.InnerRadius,
		Background: w.Background, Format: w.Format, Quality: w.Quality, Lossless: w.Lossless,
	}
	if w.CropSet {
		e.Crop = &media.Rect{X: w.Crop.X, Y: w.Crop.Y, W: w.Crop.W, H: w.Crop.H}
	}
	if w.GradientSet {
		g := &media.Gradient{Kind: w.Gradient.Kind, Angle: w.Gradient.Angle, Center: w.Gradient.Center, Colors: w.Gradient.Colors}
		for _, s := range w.Gradient.Stops {
			g.Stops = append(g.Stops, media.Stop{Color: s.Color, Pos: s.Pos})
		}
		e.Gradient = g
	}
	return e
}

// decodeMediaEdit reads an edit sent as JSON; "" is an edit with no changes.
func decodeMediaEdit(s string) (media.Edit, error) {
	var w wire.MediaEdit
	if s != "" {
		if err := json.Unmarshal([]byte(s), &w); err != nil {
			return media.Edit{}, &repo.Error{Code: repo.CodeInvalid, Err: err}
		}
	}
	return mediaEditFromWire(w), nil
}

// MediaEditPreview applies an edit to the repository image at path and returns the result. Nothing is saved.
func MediaEditPreview(dir, branch, prefix, username, token, path, editJSON string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	e, err := decodeMediaEdit(editJSON)
	if err != nil {
		return failureReply(err)
	}
	res, err := media.EditPreview(st.snap, path, e)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.MediaPreview{
		MIME: res.MIME, Ext: res.Ext, DataBase64: base64.StdEncoding.EncodeToString(res.Data),
		Width: res.Width, Height: res.Height, Size: len(res.Data),
	})}
}

// MediaMeasureEdit applies an edit to an image's bytes and returns the size of the result: Value is a wire.MediaPreview
// with no data. It reads and saves nothing, so the shell can ask after each change (ADR 0238).
func MediaMeasureEdit(data []byte, editJSON string) *Reply { return applyEdit(data, editJSON, false) }

// MediaApplyEdit applies an edit to an image's bytes, for a picture that is edited before it is added to the site (ADR
// 0243). Value is a wire.MediaPreview with the result's data. It reads and saves nothing.
func MediaApplyEdit(data []byte, editJSON string) *Reply { return applyEdit(data, editJSON, true) }

func applyEdit(data []byte, editJSON string, withData bool) *Reply {
	e, err := decodeMediaEdit(editJSON)
	if err != nil {
		return failureReply(err)
	}
	res, err := media.Apply(data, e)
	if err != nil {
		return failureReply(err)
	}
	out := wire.MediaPreview{MIME: res.MIME, Ext: res.Ext, Width: res.Width, Height: res.Height, Size: len(res.Data)}
	if withData {
		out.DataBase64 = base64.StdEncoding.EncodeToString(res.Data)
	}
	return &Reply{Value: encode(out)}
}

// MediaSaveEdit saves an edit of an image as a new file beside it. A repository image is named by path; an object is named
// by target and key, and needs the device's storage for the target in identitiesJSON (a JSON array of
// wire.MediaS3Identity).
//
// how says what the edit does to the original and to the posts (ADR 0235). "copy" changes neither. "update" also drafts each
// post that uses the original so it uses the new file. "replace" puts the edit in the original's place, in its format.
// The last two are for a repository image only. Value is a wire.MediaConvertResult, whose lists are empty except after
// "update".
func MediaSaveEdit(dir, branch, prefix, username, token, identitiesJSON, path, target, key, editJSON, how, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	e, err := decodeMediaEdit(editJSON)
	if err != nil {
		return failureReply(err)
	}
	if how != "copy" && how != "update" && how != "replace" {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: fmt.Errorf("media: unknown way to save an edit %q", how)})
	}
	if how != "copy" && key != "" {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errors.New("media: an edit of an object is saved as a copy")})
	}
	src := media.EditSource{Path: path, Target: target, Key: key}
	if key != "" {
		src.S3, err = s3IdentityFor(st.snap, identitiesJSON, target)
		if err != nil {
			return failureReply(err)
		}
	}
	ctx, to, author := context.Background(), media.Target{Site: st.s}, signature(name, email)
	var res media.ConvertResult
	switch how {
	case "update":
		res, err = media.SaveEditInEntries(ctx, to, st.snap, path, e, author)
	case "replace":
		res.Ref, err = media.ReplaceWithEdit(ctx, to, st.snap, path, e, author)
	default:
		res.Ref, err = media.SaveEdit(ctx, to, st.snap, src, e, author, time.Now())
	}
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(convertResultWire(res))}
}

// MediaSaveMetadata saves an asset's alt text and focal point in a draft. id is the asset's ID; base is the MetaBase the
// library gave for it; metadataJSON is a wire.MediaMetadata. A save from an older base is refused as stale.
func MediaSaveMetadata(dir, branch, prefix, username, token, id, base, metadataJSON, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	var w wire.MediaMetadata
	if err := json.Unmarshal([]byte(metadataJSON), &w); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	m := media.Metadata{}
	if w.AltSet {
		alt := w.Alt
		m.Alt = &alt
	}
	if w.FocalSet {
		m.Focal = &media.Focal{X: w.FocalX, Y: w.FocalY}
	}
	saved, err := media.SaveMetadata(st.snap, media.Target{Site: st.s},
		media.MetadataEdit{ID: id, Base: base, Metadata: m}, signature(name, email))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.MediaMetadataSaved{Draft: saved.Draft, Changed: saved.Changed})}
}
