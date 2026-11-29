package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"strings"

	"github.com/webxsid/pressroom/core/feed"
	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
	"github.com/webxsid/pressroom/core/sitecopy"
)

type siteCopySnapshot struct {
	rev          string
	schema       schema.Schema
	collection   schema.Collection
	entry        Entry
	data         []byte
	fields       map[string]any
	fsys         fs.FS
	published    Entry
	hasPublished bool
	publicBase   string
	canonicalURL string
}

func (s *Service) PrepareSiteCopy(
	ctx context.Context,
	req SiteCopyPrepareRequest,
) (SiteCopyPlan, error) {
	if req.Source.SiteID == "" || req.Destination.SiteID == "" ||
		req.Source.SiteID == req.Destination.SiteID {
		return SiteCopyPlan{}, fmt.Errorf(
			"source and destination must be different connected sites",
		)
	}
	src, err := s.snapshotSiteCopySource(req.Source)
	if err != nil {
		return SiteCopyPlan{}, err
	}
	entry := src.entry
	if entry.ReadOnly || strings.EqualFold(path.Ext(entry.Ref.Path), ".mdx") {
		return SiteCopyPlan{}, ErrReadOnly
	}
	dst, err := s.snapshotSiteCopyDestination(req.Destination)
	if err != nil {
		return SiteCopyPlan{}, err
	}
	if err := ctx.Err(); err != nil {
		return SiteCopyPlan{}, err
	}
	plan := SiteCopyPlan{
		Source:         req.Source,
		Destination:    req.Destination,
		SourceRev:      src.rev,
		DestinationRev: dst.rev,
		SchemaDigest: digestJSON(
			struct{ Source, Destination schema.Schema }{src.schema, dst.schema},
		),
		CanonicalURL:      src.canonicalURL,
		DestinationFields: dst.collection.Fields,
		InitialFields:     map[string]any{},
		Diagnostics:       []SiteCopyDiagnostic{},
		Assets:            []SiteCopyAsset{},
		MediaGroups:       []SiteCopyMediaGroup{},
	}
	reserved := siteCopyReserved(src.schema, dst.schema)
	copyableSourceFields := siteCopyFieldsWithoutReserved(src.collection.Fields, reserved)
	copyableSourceValues := make(map[string]any, len(src.fields))
	for key, value := range src.fields {
		if !siteCopyReservedPath([]string{key}, reserved) {
			copyableSourceValues[key] = value
		}
	}
	appendSiteCopySourceFields(&plan.SourceFields, copyableSourceFields, copyableSourceValues, nil)
	plan.SuggestedMappings = sitecopy.SuggestMappingsWithReserved(
		copyableSourceFields,
		dst.collection.Fields,
		copyableSourceValues,
		reserved,
	)
	inv := sitecopy.InventoryReferences(
		[]byte(entry.Body),
		copyableSourceValues,
		copyableSourceFields,
	)
	plan.Diagnostics = append(plan.Diagnostics, inv.Diagnostics...)
	for _, a := range inv.Assets {
		asset := SiteCopyAsset{
			ID:          a.ID,
			GroupIDs:    []string{a.ID},
			Reference:   a.Reference,
			Kind:        a.Kind,
			SourcePath:  a.SourcePath,
			ObjectKey:   a.ObjectKey,
			Occurrences: a.Occurrences,
		}
		if target, key := managedS3Reference(a.Reference, src.schema.Media); target != nil {
			asset.Kind = "s3"
			asset.SourceTarget = target.Name
			asset.ObjectKey = key
			asset.PublicURL, _ = splitSiteCopySuffix(a.Reference)
		} else if target, sourcePath := managedRepoReference(a.Reference, src.schema.Media); target != nil {
			asset.SourcePath, asset.SourceTarget = sourcePath, target.Name
		}
		if resolved := resolveSiteCopyReference(src.publicBase, entryPublicURL(src.publicBase, src.collection, src.published), a.Reference); resolved != "" &&
			asset.PublicURL == "" &&
			(asset.Kind == "contentLink" || asset.Kind == "image" || asset.Kind == "attachment") {
			asset.PublicURL, _ = splitSiteCopySuffix(resolved)
		}
		plan.Assets = append(plan.Assets, asset)
	}
	for _, a := range plan.Assets {
		if a.Kind == "external" || a.Kind == "contentLink" {
			continue
		}
		group := SiteCopyMediaGroup{
			ID:              a.ID,
			SourceStorage:   "repo",
			SourceTarget:    a.SourceTarget,
			EligibleTargets: []MediaTarget{},
		}
		if a.Kind == "s3" {
			group.SourceStorage = "s3"
		}
		for _, m := range dst.schema.Media {
			if m.Inferred || string(m.Storage) != group.SourceStorage {
				continue
			}
			t := MediaTarget{
				Name:    m.Name,
				Storage: string(m.Storage),
				Input:   m.Input,
				Output:  m.Output,
			}
			if m.S3 != nil {
				t.Bucket = m.S3.Bucket
				t.Endpoint = m.S3.Endpoint
				t.BoundTo, _ = s.boundStorage(req.Destination.SiteID, m.Name)
			}
			group.EligibleTargets = append(group.EligibleTargets, t)
		}
		plan.MediaGroups = append(plan.MediaGroups, group)
	}
	plan.SchemaDigest = digestJSON(
		struct{ Source, Destination schema.Schema }{src.schema, dst.schema},
	)
	plan.Token = digestJSON(struct {
		Source      SiteCopySource
		Destination SiteCopyDestination
		SR, DR, SD  string
		Fields      map[string]any
		Body        string
	}{req.Source, req.Destination, src.rev, dst.rev, plan.SchemaDigest, entry.Fields, entry.Body})
	plan.Token = digestJSON(
		struct{ Base, Canonical, Previous string }{src.publicBase, plan.CanonicalURL, plan.Token},
	)
	return plan, nil
}

func splitSiteCopySuffix(raw string) (string, string) {
	i := strings.IndexAny(raw, "?#")
	if i < 0 {
		return raw, ""
	}
	return raw[:i], raw[i:]
}

func managedS3Reference(raw string, targets []schema.Media) (*schema.Media, string) {
	u, err := url.Parse(raw)
	if err != nil || !u.IsAbs() {
		return nil, ""
	}
	for i := range targets {
		m := &targets[i]
		if m.Storage != schema.StorageS3 || m.S3 == nil {
			continue
		}
		base, e := url.Parse(m.S3.PublicURL)
		if e != nil || !strings.EqualFold(base.Scheme, u.Scheme) ||
			!strings.EqualFold(base.Host, u.Host) {
			continue
		}
		prefix := strings.TrimSuffix(base.EscapedPath(), "/")
		escaped := u.EscapedPath()
		if escaped != prefix && !strings.HasPrefix(escaped, prefix+"/") {
			continue
		}
		keyPath := strings.TrimPrefix(strings.TrimPrefix(escaped, prefix), "/")
		keyPath, e = url.PathUnescape(keyPath)
		if e == nil && keyPath != "" {
			return m, keyPath
		}
	}
	return nil, ""
}

func managedRepoReference(raw string, targets []schema.Media) (*schema.Media, string) {
	base, _ := splitSiteCopySuffix(raw)
	u, err := url.Parse(base)
	if err == nil && u.IsAbs() {
		return nil, ""
	}
	for i := range targets {
		m := &targets[i]
		if m.Storage != schema.StorageRepo || m.Inferred {
			continue
		}
		output := strings.TrimSuffix(m.Output, "/")
		if output != "" && (base == output || strings.HasPrefix(base, output+"/")) {
			rest := strings.TrimPrefix(strings.TrimPrefix(base, output), "/")
			decoded, e := url.PathUnescape(rest)
			if e == nil && decoded != "" {
				return m, path.Join(m.Input, decoded)
			}
		}
	}
	return nil, ""
}

func entryPublicURL(base string, c schema.Collection, e Entry) string {
	if base == "" || e.Ref.Path == "" || c.URL == "" {
		return ""
	}
	date := fieldText(e.Fields, "date", "pubDate", "published", "publishDate")
	year, month, day := "", "", ""
	if len(date) >= 10 {
		year, month, day = date[:4], date[5:7], date[8:10]
	}
	page := schema.EntryURLPath(c.URL, e.Slug, year, month, day)
	if strings.Contains(page, "{") {
		return ""
	}
	return strings.TrimRight(base, "/") + "/" + strings.TrimLeft(page, "/")
}

func resolveSiteCopyReference(base, entryURL, ref string) string {
	if base == "" || entryURL == "" {
		return ""
	}
	u, err := url.Parse(ref)
	if err != nil || u.IsAbs() || strings.HasPrefix(ref, "//") {
		return ""
	}
	page, err := url.Parse(entryURL)
	if err != nil {
		return ""
	}
	return page.ResolveReference(u).String()
}

func fieldText(values map[string]any, keys ...string) string {
	for _, key := range keys {
		if v, ok := values[key].(string); ok && v != "" {
			return v
		}
	}
	return ""
}

func siteCopyReserved(schemas ...schema.Schema) [][]string {
	var out [][]string
	for _, sch := range schemas {
		for _, key := range sch.CrossKeys() {
			out = append(out, []string{key})
			out = append(out, []string{sch.CrossKeys()[key]})
		}
	}
	return out
}

func siteCopyFieldsWithoutReserved(fields []schema.Field, reserved [][]string) []schema.Field {
	out := make([]schema.Field, 0, len(fields))
	for _, field := range fields {
		if !siteCopyReservedPath([]string{field.Name}, reserved) {
			out = append(out, field)
		}
	}
	return out
}

func appendSiteCopySourceFields(
	out *[]SiteCopySourceField,
	fields []schema.Field,
	values map[string]any,
	prefix []string,
) {
	for _, field := range fields {
		fieldPath := append(append([]string(nil), prefix...), field.Name)
		if field.Type == schema.Object {
			nestedValues, ok := values[field.Name].(map[string]any)
			if ok {
				appendSiteCopySourceFields(out, field.Fields, nestedValues, fieldPath)
			}
			continue
		}
		value, _ := copyValueAt(values, fieldPath)
		*out = append(*out, SiteCopySourceField{Path: fieldPath, Field: field, Value: value})
	}
}

func siteCopyReservedPath(path []string, reserved [][]string) bool {
	for _, candidate := range reserved {
		if len(path) != len(candidate) {
			continue
		}
		match := true
		for i := range path {
			if path[i] != candidate[i] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

func digestJSON(v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func (s *Service) snapshotSiteCopySource(source SiteCopySource) (siteCopySnapshot, error) {
	out := siteCopySnapshot{}
	err := s.withSiteRepo(
		source.SiteID,
		"prepare site copy",
		func(repo *gitsync.Repo, rev string, site fs.FS) error {
			sch, err := schema.Load(site)
			if err != nil {
				return err
			}
			out.schema = sch
			out.rev = rev
			for _, c := range sch.Collections {
				if c.Name == source.Entry.Collection {
					out.collection = c
					break
				}
			}
			if out.collection.Name == "" {
				return fmt.Errorf("collection %q: %w", source.Entry.Collection, ErrNotFound)
			}
			p, err := checkEntryPath(out.collection, source.Entry.Path)
			if err != nil {
				return err
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			sourceFS, sourceName, base := site, "main", rev
			if d, ok := draftFor(drafts, p); ok {
				sourceFS, sourceName, base = d.fs, "draft", d.info.Rev
			}
			if source.Base == "" || source.Base != base {
				return siteCopyStaleConflict(p, "the source entry changed; prepare the copy again")
			}
			out.entry, err = readEntry(out.collection, p, sourceFS, sourceName, base)
			if err != nil {
				return err
			}
			out.data, err = fs.ReadFile(sourceFS, p)
			if err != nil {
				return err
			}
			out.fields = out.entry.Fields
			out.fsys = sourceFS
			out.rev = base
			if published, pe := readEntry(out.collection, p, site, "main", rev); pe == nil {
				out.published = published
				out.hasPublished = true
			}
			out.publicBase = s.liveBase(source.SiteID, feed.DetectMarker(site).SiteURL)
			if out.hasPublished && out.publicBase != "" && out.collection.URL != "" {
				out.canonicalURL = entryPublicURL(out.publicBase, out.collection, out.published)
			}
			return nil
		},
	)
	return out, err
}

func (s *Service) snapshotSiteCopyDestination(dst SiteCopyDestination) (siteCopySnapshot, error) {
	out := siteCopySnapshot{}
	err := s.withSiteRepo(
		dst.SiteID,
		"prepare site copy destination",
		func(_ *gitsync.Repo, rev string, site fs.FS) error {
			sch, e := schema.Load(site)
			if e != nil {
				return e
			}
			out.schema = sch
			out.rev = rev
			for _, c := range sch.Collections {
				if c.Name == dst.Collection {
					out.collection = c
					return nil
				}
			}
			return fmt.Errorf("collection %q: %w", dst.Collection, ErrNotFound)
		},
	)
	return out, err
}
