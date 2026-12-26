package overview

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/validate"
)

// entryChecks reads each entry of each collection once, and reports what it finds: a missing description (seo), a value the
// collection's rules reject (validation, ADR 0080) an image the entry refers to that is not in the site (missingImage),
// and a relation to an entry that is not in its collection (relation, ADR 0242). It counts the entries it listed, and the
// ones it could not open, which are skipped.
func entryChecks(snap content.Snapshot, sch schema.Schema) (seo, validation, missing, relations []Issue, entries, skipped int, truncated bool, err error) {
	seo, validation, missing, relations = []Issue{}, []Issue{}, []Issue{}, []Issue{}
	// Every collection is listed before any entry is checked, since a relation can point at a later one.
	lists := make([]content.List, len(sch.Collections))
	known := map[string]map[string]bool{}
	for i, c := range sch.Collections {
		list, err := content.Entries(snap, c, content.MaxEntries)
		if err != nil {
			return nil, nil, nil, nil, 0, 0, false, err
		}
		lists[i] = list
		// An entry missing from a list that was cut short may still exist, so such a collection is not checked against.
		if !list.Truncated {
			known[c.Name] = map[string]bool{}
			for _, sum := range list.Entries {
				known[c.Name][sum.Ref.Path] = true
			}
		}
	}
	for i, c := range sch.Collections {
		list := lists[i]
		truncated = truncated || list.Truncated
		entries += len(list.Entries)

		var opened []content.Entry
		for _, sum := range list.Entries {
			e, err := content.Open(snap, c, sum.Ref.Path)
			if err != nil {
				skipped++
				continue
			}
			opened = append(opened, e)
		}

		// The unique index is built from every opened entry before any is checked, so a duplicate is found whichever
		// comes first.
		var ix *validate.Index
		if validate.HasUnique(c.Fields) {
			ix = validate.NewIndex()
			for _, e := range opened {
				ix.Add(e.Ref.Path, c.Fields, e.Fields)
			}
		}

		field := descriptionField(c)
		for _, e := range opened {
			ref := content.Ref{Collection: c.Name, Path: e.Ref.Path}
			title := content.TitleOf(e.Fields, e.Slug)
			if field != "" {
				if v, _ := e.Fields[field].(string); strings.TrimSpace(v) == "" {
					seo = append(seo, Issue{Check: CheckSEO, Ref: ref, Title: title, Detail: "No description"})
				}
			}

			rules, err := validate.Entry(c.Fields, withBody(c, e), ix, e.Ref.Path)
			if err != nil {
				return nil, nil, nil, nil, 0, 0, false, fmt.Errorf("overview: %s: %w", e.Ref.Path, err)
			}
			for _, r := range rules {
				validation = append(validation, Issue{
					Check: CheckValidation, Ref: ref, Title: title, Field: r.Field, Detail: r.Message,
				})
			}

			imgs, err := missingImages(snap.Main, sch, c, e)
			if err != nil {
				return nil, nil, nil, nil, 0, 0, false, err
			}
			for _, is := range imgs {
				is.Ref, is.Title = ref, title
				missing = append(missing, is)
			}
			for _, is := range brokenRelations(known, c, e) {
				is.Ref, is.Title = ref, title
				relations = append(relations, is)
			}
		}
	}
	return seo, validation, missing, relations, entries, skipped, truncated, nil
}

// withBody returns the entry's fields with its file body under "body" when the collection has a markdown field named
// body: the body is not a front-matter key, so the rule check would otherwise find it missing in every entry.
func withBody(c schema.Collection, e content.Entry) map[string]any {
	out := make(map[string]any, len(e.Fields)+1)
	for k, v := range e.Fields {
		out[k] = v
	}
	for _, f := range c.Fields {
		if f.Name == "body" && f.Type == schema.Markdown {
			out["body"] = e.Body
		}
	}
	return out
}

// fieldRef is an image or an entry that an entry refers to: the field it is in, "" for the body, and the reference as
// written. to is a relation's collection.
type fieldRef struct {
	field, src, to string
}

var (
	// markdownImage is an image's destination: in angle brackets, where it may hold spaces, or bare.
	markdownImage = regexp.MustCompile(`!\[[^\]]*\]\(\s*(?:<([^<>\n]+)>|([^)\s<>][^)\s>]*))`)
	htmlImage     = regexp.MustCompile(`(?i)<img[^>]*?\ssrc\s*=\s*["']([^"']+)["']`)
)

// missingImages reports the images an entry refers to, in its body or in an image field, that resolve to no file in the site.
func missingImages(site fs.FS, sch schema.Schema, c schema.Collection, e content.Entry) ([]Issue, error) {
	var refs []fieldRef
	for _, m := range markdownImage.FindAllStringSubmatch(e.Body, -1) {
		refs = append(refs, fieldRef{src: m[1] + m[2]}) // only one of the two matches
	}
	for _, m := range htmlImage.FindAllStringSubmatch(e.Body, -1) {
		refs = append(refs, fieldRef{src: m[1]})
	}
	refs = fieldRefs(schema.Image, c.Fields, e.Fields, "", refs)

	out := []Issue{}
	for _, r := range refs {
		ok, err := resolves(site, sch.Media, sch.Public, e.Ref.Path, r.src)
		if err != nil {
			return nil, fmt.Errorf("overview: image %s: %w", r.src, err)
		}
		if !ok {
			out = append(out, Issue{Check: CheckMissingImage, File: r.src, Field: r.field, Detail: r.src + " is not in the site"})
		}
	}
	return out, nil
}

// brokenRelations reports the relation values of an entry that name no entry of the field's collection. known has the paths
// of each collection that was listed in full; a relation to any other is not checked.
func brokenRelations(known map[string]map[string]bool, c schema.Collection, e content.Entry) []Issue {
	var out []Issue
	for _, r := range fieldRefs(schema.Relation, c.Fields, e.Fields, "", nil) {
		if paths, ok := known[r.to]; ok && !paths[r.src] {
			out = append(out, Issue{Check: CheckRelation, Field: r.field, Detail: r.src + " is not in " + r.to})
		}
	}
	return out
}

// fieldRefs adds the values of the fields of a type (and of lists of it, and inside objects) to refs.
func fieldRefs(typ schema.FieldType, fields []schema.Field, values map[string]any, prefix string, refs []fieldRef) []fieldRef {
	for _, f := range fields {
		path := prefix + f.Name
		v := values[f.Name]
		switch {
		case f.Type == typ:
			if s, ok := v.(string); ok && s != "" {
				refs = append(refs, fieldRef{field: path, src: s, to: f.To})
			}
		case f.Type == schema.List && f.Of == typ:
			if items, ok := v.([]any); ok {
				for _, it := range items {
					if s, ok := it.(string); ok && s != "" {
						refs = append(refs, fieldRef{field: path, src: s, to: f.To})
					}
				}
			}
		case f.Type == schema.Object:
			sub, _ := v.(map[string]any)
			refs = fieldRefs(typ, f.Fields, sub, path+".", refs)
		}
	}
	return refs
}

// resolves reports whether src is a file in the site, as the entry at entryPath refers to it: under a repository media target
// whose output path it names, in the site's public folder (ADR 0211), or (for a relative reference) in the entry's folder. An external address,
// a data: address, a templated reference and an empty one are not checked and count as resolving. A reference that leaves the
// site does not resolve.
func resolves(site fs.FS, targets []schema.Media, public, entryPath, src string) (bool, error) {
	ref := strings.TrimSpace(src)
	if i := strings.IndexAny(ref, "?#"); i >= 0 {
		ref = ref[:i]
	}
	if ref == "" || strings.Contains(ref, "://") || strings.HasPrefix(ref, "//") || strings.HasPrefix(ref, "data:") ||
		strings.Contains(ref, "{{") || strings.Contains(ref, "{%") {
		return true, nil
	}
	dec, err := url.PathUnescape(ref)
	if err != nil {
		return false, nil
	}

	var cands []string
	for _, m := range targets {
		if m.Storage != schema.StorageRepo || m.Input == "" || m.Output == "" {
			continue
		}
		prefix := strings.TrimSuffix(m.Output, "/") + "/"
		if strings.HasPrefix(dec, prefix) {
			cands = append(cands, path.Join(m.Input, strings.TrimPrefix(dec, prefix)))
		}
	}
	if public == "" {
		public = schema.PublicRoot
	}
	cands = append(cands, schema.PublicPath(public, dec))
	if !strings.HasPrefix(dec, "/") {
		cands = append(cands, path.Join(path.Dir(entryPath), dec))
	}
	for _, c := range cands {
		if !fs.ValidPath(c) {
			continue // a reference that leaves the site
		}
		_, err := fs.Stat(site, c)
		if err == nil {
			return true, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return false, err
		}
	}
	return false, nil
}
