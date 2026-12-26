package media

import (
	"context"
	"errors"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

// ErrConvertTo: a conversion goes to a format the app can write.
var ErrConvertTo = errors.New("media: convert to JPEG, PNG, WebP or AVIF")

// ErrSameFormat: the file is already in that format.
var ErrSameFormat = errors.New("media: the file is already in that format")

// ConvertResult is a conversion: the new file, the entries whose drafts now point at it, and the entries that use the
// original but were left alone because they already have a draft, which the author must update by hand.
type ConvertResult struct {
	Ref     Ref     `json:"ref"`
	Entries []Usage `json:"entries"`
	Skipped []Usage `json:"skipped"`
}

// writable are the formats the app can write, by a file's extension.
var writable = map[string]string{
	".jpg": FormatJPEG, ".jpeg": FormatJPEG, ".png": FormatPNG, ".webp": FormatWebP, ".avif": FormatAVIF,
}

// sameFormat reports whether two extensions name one format: ".jpg" and ".jpeg" do.
func sameFormat(a, b string) bool {
	norm := func(ext string) string {
		if ext = strings.ToLower(ext); ext == ".jpeg" {
			return ".jpg"
		}
		return ext
	}
	return norm(a) == norm(b)
}

// Convert writes a copy of the repository image at p in another format (JPEG, PNG, WebP or AVIF) on the publish branch. The
// original is kept. Each entry that refers to the image gets a draft that refers to the copy instead: the entries are
// not changed on the publish branch.
func Convert(ctx context.Context, t Target, snap content.Snapshot, p, toExt string, author repo.Signature, now time.Time) (ConvertResult, error) {
	toExt = strings.ToLower(toExt)
	format, ok := writable[toExt]
	if !ok {
		return ConvertResult{}, invalid(ErrConvertTo)
	}
	if sameFormat(path.Ext(p), toExt) {
		return ConvertResult{}, invalid(ErrSameFormat)
	}
	return copyInto(ctx, t, snap, p, Edit{Format: format}, "Convert media", author)
}

// SaveEditInEntries applies e to the repository image at p, saves the result beside it as SaveEdit does, and drafts each
// entry that refers to the image so it refers to the copy, as Convert does (ADR 0235).
func SaveEditInEntries(ctx context.Context, t Target, snap content.Snapshot, p string, e Edit, author repo.Signature) (ConvertResult, error) {
	return copyInto(ctx, t, snap, p, e, "Edit media", author)
}

// copyInto saves an edit of the repository image at p as a copy beside it, and drafts the entries that refer to the image.
func copyInto(ctx context.Context, t Target, snap content.Snapshot, p string, edit Edit, verb string, author repo.Signature) (ConvertResult, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return ConvertResult{}, err
	}
	m, ok := repoTargetFor(sc.Media, p)
	if !ok {
		return ConvertResult{}, invalid(ErrNotInMedia)
	}
	ref, err := saveCopy(ctx, t, snap, m, p, edit, verb, author)
	if err != nil {
		return ConvertResult{}, err
	}
	np, file := ref.Path, path.Base(ref.Path)
	res := ConvertResult{Ref: ref, Entries: []Usage{}, Skipped: []Usage{}}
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
			// The copy is beside the original, so a reference in another form, such as a relative one, changes its name only.
			rename := func(ref string) (string, bool) {
				if !slices.Contains(resolve(sc.Media, e.Ref.Path, ref), repoID(p)) {
					return ref, false
				}
				return renamed(ref, file), true
			}
			changedFields := rewriteValues(fields, oldURL, newURL)
			changedFields = renameFields(c.Fields, fields, rename) || changedFields
			body, changedBody := rewriteBody(e.Body, oldURL, newURL)
			body, renamedBody := renameBody(body, rename)
			changedBody = changedBody || renamedBody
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

// renamed is a reference with its file name changed. Its folders, and a query or fragment after it, stay.
func renamed(ref, name string) string {
	end := len(ref)
	if i := strings.IndexAny(ref, "?#"); i >= 0 {
		end = i
	}
	return ref[:strings.LastIndex(ref[:end], "/")+1] + name + ref[end:]
}

// renameFields applies rename to every image reference in the declared fields, as fieldRefs finds them.
func renameFields(fields []schema.Field, values map[string]any, rename func(string) (string, bool)) bool {
	changed := false
	one := func(v any) (any, bool) {
		if s, ok := v.(string); ok {
			return rename(s)
		}
		return v, false
	}
	for _, f := range fields {
		switch f.Type {
		case schema.Image:
			if v, ok := one(values[f.Name]); ok {
				values[f.Name], changed = v, true
			}
		case schema.Object:
			if m, ok := values[f.Name].(map[string]any); ok {
				changed = renameFields(f.Fields, m, rename) || changed
			}
		case schema.List:
			items, _ := values[f.Name].([]any)
			for i, item := range items {
				if f.Of == schema.Image {
					if v, ok := one(item); ok {
						items[i], changed = v, true
					}
				} else if m, ok := item.(map[string]any); ok && f.Of == schema.Object {
					changed = renameFields(f.Fields, m, rename) || changed
				}
			}
		}
	}
	return changed
}

// renameBody applies rename to the destination of every link and image in a Markdown body.
func renameBody(body string, rename func(string) (string, bool)) (string, bool) {
	var out strings.Builder
	last := 0
	for _, m := range markdownDest.FindAllStringSubmatchIndex(body, -1) {
		start, end := m[2], m[3]
		if start < 0 {
			start, end = m[4], m[5]
		}
		if ref, ok := rename(body[start:end]); ok {
			out.WriteString(body[last:start])
			out.WriteString(ref)
			last = end
		}
	}
	if last == 0 {
		return body, false
	}
	out.WriteString(body[last:])
	return out.String(), true
}
