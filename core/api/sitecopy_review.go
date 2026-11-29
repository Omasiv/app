package api

import (
	"context"
	"fmt"
	"io/fs"
	"strings"

	"github.com/webxsid/pressroom/core/datafile"
	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
	"github.com/webxsid/pressroom/core/sitecopy"
)

func (s *Service) ReviewSiteCopy(
	ctx context.Context,
	req SiteCopyReviewRequest,
) (SiteCopyReview, error) {
	plan, err := s.PrepareSiteCopy(
		ctx,
		SiteCopyPrepareRequest{Source: req.Plan.Source, Destination: req.Plan.Destination},
	)
	if err != nil {
		return SiteCopyReview{}, err
	}
	if req.Plan.Token == "" || req.Plan.Token != plan.Token {
		return SiteCopyReview{}, siteCopyStaleConflict(
			plan.Source.Entry.Path,
			"the copy plan changed; review it again",
		)
	}
	sourceSnapshot, err := s.snapshotSiteCopySource(plan.Source)
	if err != nil {
		return SiteCopyReview{}, err
	}
	destinationSnapshot, err := s.snapshotSiteCopyDestination(plan.Destination)
	if err != nil {
		return SiteCopyReview{}, err
	}
	src, err := s.GetEntry(plan.Source.SiteID, plan.Source.Entry)
	if err != nil {
		return SiteCopyReview{}, err
	}
	if src.Base != plan.SourceRev && src.Base != plan.Source.Base {
		return SiteCopyReview{}, siteCopyStaleConflict(
			plan.Source.Entry.Path,
			"the source entry changed; review it again",
		)
	}
	choices := req.Choices
	if choices.Fields == nil {
		choices.Fields = map[string]any{}
	}
	fields, diags := sitecopy.MapFieldsWithReserved(
		src.Fields,
		plan.DestinationFields,
		choices.Mappings,
		choices.Fields,
		choices.Omitted,
		siteCopyReserved(sourceSnapshot.schema, destinationSnapshot.schema),
	)
	// Relations and data references are never copied by type alone. Explicitly
	// reviewed relation values are accepted only when they resolve in destination.
	// Raw references remain blockers because their target format is not normalized.
	for _, m := range choices.Mappings {
		if _, overridden := choices.Fields[strings.Join(m.DestinationPath, ".")]; overridden {
			continue
		}
		f, ok := copyFieldAt(plan.DestinationFields, m.DestinationPath)
		if !ok ||
			(f.Type != schema.Relation && f.Type != schema.Ref && !(f.Type == schema.List && (f.Of == schema.Relation || f.Of == schema.Ref))) {
			continue
		}
		value, ok := copyValueAt(src.Fields, m.SourcePath)
		if !ok {
			continue
		}
		if referenceValuesResolve(s, plan.Destination.SiteID, f, value) {
			setCopyValue(fields, m.DestinationPath, value)
			diags = removeCopyDiagnostic(diags, "unresolved-"+strings.Join(m.DestinationPath, "."))
		}
	}
	for key, value := range choices.Fields {
		p := strings.Split(key, ".")
		f, ok := copyFieldAt(plan.DestinationFields, p)
		if ok &&
			(f.Type == schema.Relation || f.Type == schema.Ref || (f.Type == schema.List && (f.Of == schema.Relation || f.Of == schema.Ref))) &&
			referenceValuesResolve(s, plan.Destination.SiteID, f, value) {
			setCopyValue(fields, p, value)
			diags = removeCopyDiagnostic(diags, "override-reference-"+key)
			diags = removeCopyDiagnostic(diags, "unresolved-"+strings.Join(p, "."))
		}
	}
	for _, asset := range plan.Assets {
		if asset.Kind == "external" || asset.Kind == "contentLink" {
			continue
		}
		relevant := false
		var requiredTarget string
		for _, occ := range asset.Occurrences {
			if len(occ.FieldPath) == 0 {
				relevant = true
				continue
			}
			if destinationPath, ok := mappedFieldPathForChoices(occ.FieldPath, choices); ok {
				relevant = true
				if f, exists := copyFieldAt(plan.DestinationFields, destinationPath); exists &&
					f.Media != "" {
					if requiredTarget != "" && requiredTarget != f.Media {
						diags = append(
							diags,
							SiteCopyDiagnostic{
								ID:       "media-target-conflict-" + asset.ID,
								Severity: "blocker",
								Code:     "mediaTargetConflict",
								Message:  "mapped image fields require different media targets",
								AssetID:  asset.ID,
							},
						)
					}
					requiredTarget = f.Media
				}
			}
		}
		if !relevant {
			continue
		}
		choice, ok := copyMediaChoice(choices.Media, asset.ID)
		if !ok {
			diags = append(
				diags,
				SiteCopyDiagnostic{
					ID:       "media-choice-" + asset.ID,
					Severity: "blocker",
					Code:     "mediaChoiceRequired",
					Message:  "choose whether to keep this source link or copy the asset",
					AssetID:  asset.ID,
				},
			)
			continue
		}
		if choice.Action == "keep" {
			if asset.PublicURL == "" && !strings.HasPrefix(asset.Reference, "http://") &&
				!strings.HasPrefix(asset.Reference, "https://") {
				diags = append(
					diags,
					SiteCopyDiagnostic{
						ID:       "media-unresolved-" + asset.ID,
						Severity: "blocker",
						Code:     "unresolvedMedia",
						Message:  "this relative source asset has no known public URL; copy it to a configured destination",
						AssetID:  asset.ID,
					},
				)
			}
			continue
		}
		if choice.Action != "copy" {
			diags = append(
				diags,
				SiteCopyDiagnostic{
					ID:       "media-action-" + asset.ID,
					Severity: "blocker",
					Code:     "invalidMediaAction",
					Message:  "choose keep or copy",
					AssetID:  asset.ID,
				},
			)
			continue
		}
		if copyTarget(plan.MediaGroups, asset.ID, choice.Target) == nil {
			diags = append(
				diags,
				SiteCopyDiagnostic{
					ID:       "media-target-" + asset.ID,
					Severity: "blocker",
					Code:     "mediaTargetRequired",
					Message:  "choose an explicitly configured destination media target",
					AssetID:  asset.ID,
				},
			)
		} else if requiredTarget != "" && requiredTarget != choice.Target {
			diags = append(diags, SiteCopyDiagnostic{ID: "media-target-restriction-" + asset.ID, Severity: "blocker", Code: "mediaTargetRestriction", Message: "the mapped destination image field requires a different media target", AssetID: asset.ID})
		}
	}
	body := src.Body
	if len(choices.CanonicalField) > 0 {
		if plan.CanonicalURL == "" {
			diags = append(
				diags,
				SiteCopyDiagnostic{
					ID:       "canonical-unavailable",
					Severity: "blocker",
					Code:     "canonicalUnavailable",
					Message:  "source has no reliable published URL",
				},
			)
		} else if f, ok := copyFieldAt(plan.DestinationFields, choices.CanonicalField); !ok || (f.Type != schema.String && f.Type != schema.Text) {
			diags = append(diags, SiteCopyDiagnostic{ID: "canonical-field", Severity: "blocker", Code: "invalidCanonicalField", Message: "canonical attribution requires a destination text field", FieldPath: choices.CanonicalField})
		} else {
			setCopyValue(fields, choices.CanonicalField, plan.CanonicalURL)
		}
	}
	ack := map[string]bool{}
	for _, id := range choices.Acknowledge {
		ack[id] = true
	}
	for _, d := range plan.Diagnostics {
		if d.Severity == "warning" && !ack[d.ID] {
			diags = append(
				diags,
				SiteCopyDiagnostic{
					ID:       "ack-" + d.ID,
					Severity: "blocker",
					Code:     "warningAcknowledgementRequired",
					Message:  "acknowledge the portability warning before creating a draft",
					AssetID:  d.AssetID,
				},
			)
		}
	}
	edit := EntryEdit{
		Ref:    EntryRef{Collection: plan.Destination.Collection},
		New:    true,
		Slug:   choices.Slug,
		Fields: fields,
		Body:   &body,
	}
	issues, validationErr := s.ValidateEntry(plan.Destination.SiteID, edit)
	if validationErr != nil {
		diags = append(
			diags,
			SiteCopyDiagnostic{
				ID:       "destination-validation",
				Severity: "blocker",
				Code:     "validationFailed",
				Message:  validationErr.Error(),
			},
		)
	} else {
		for i, issue := range issues {
			diags = append(diags, SiteCopyDiagnostic{ID: fmt.Sprintf("rule-%d-%s", i, issue.Field), Severity: "blocker", Code: "fieldRule", Message: issue.Message, FieldPath: strings.Split(issue.Field, ".")})
		}
	}
	var filePath string
	if choices.Slug != "" {
		err = s.withSiteRepo(
			plan.Destination.SiteID,
			"review site copy path",
			func(repo *gitsync.Repo, _ string, site fs.FS) error {
				c, e := findCollection(site, plan.Destination.Collection)
				if e != nil {
					return e
				}
				drafts, e := draftViews(repo)
				if e != nil {
					return e
				}
				filePath, _, e = s.newEntryPath(c, choices.Slug, fields, site, drafts)
				return e
			},
		)
		if err != nil {
			diags = append(
				diags,
				SiteCopyDiagnostic{
					ID:       "destination-path",
					Severity: "blocker",
					Code:     "pathConflict",
					Message:  err.Error(),
				},
			)
		}
	}
	// Filename validation is repeated at create under the destination lock.
	can := true
	for _, d := range append(append([]SiteCopyDiagnostic{}, plan.Diagnostics...), diags...) {
		if d.Severity == "blocker" {
			can = false
		}
	}
	r := SiteCopyReview{
		Fields:       fields,
		Body:         body,
		Path:         filePath,
		MediaChoices: choices.Media,
		Diagnostics:  diags,
		CanCreate:    can,
	}
	r.Token = digestJSON(struct {
		Plan    string
		Choices SiteCopyChoices
		Fields  map[string]any
		Body    string
	}{plan.Token, choices, fields, body})
	return r, nil
}

func referenceValuesResolve(s *Service, siteID string, f schema.Field, value any) bool {
	vals := []string{}
	switch v := value.(type) {
	case string:
		vals = append(vals, v)
	case []any:
		for _, x := range v {
			if t, ok := x.(string); ok {
				vals = append(vals, t)
			} else {
				return false
			}
		}
	default:
		return false
	}
	if f.Type == schema.Relation || f.Of == schema.Relation {
		list, err := s.ListEntries(siteID, f.To)
		if err != nil {
			return false
		}
		present := map[string]bool{}
		for _, e := range list.Entries {
			present[e.Ref.Path] = true
		}
		for _, v := range vals {
			if !present[v] {
				return false
			}
		}
		return true
	}
	if f.File == "" {
		return false
	}
	valid := false
	err := s.withSiteFS(siteID, "resolve site copy data reference", func(site fs.FS) error {
		if !fs.ValidPath(f.File) || strings.Contains(f.File, "..") {
			return nil
		}
		data, err := fs.ReadFile(site, f.File)
		if err != nil {
			return err
		}
		file, err := datafile.Open(f.File, data, "")
		if err != nil {
			return err
		}
		records := any(file.Fields())
		if f.Key != "" {
			records = file.Fields()[f.Key]
		}
		for _, ref := range vals {
			if !dataReferenceContains(records, ref) {
				return nil
			}
		}
		valid = true
		return nil
	})
	return err == nil && valid
}

func dataReferenceContains(records any, ref string) bool {
	switch x := records.(type) {
	case map[string]any:
		_, ok := x[ref]
		return ok
	case []any:
		for _, v := range x {
			if v == ref {
				return true
			}
			if m, ok := v.(map[string]any); ok {
				for _, key := range []string{"key", "id", "slug", "name"} {
					if m[key] == ref {
						return true
					}
				}
			}
		}
	}
	return false
}

func copyFieldAt(fields []schema.Field, p []string) (schema.Field, bool) {
	for i, name := range p {
		var found *schema.Field
		for j := range fields {
			if fields[j].Name == name {
				found = &fields[j]
				break
			}
		}
		if found == nil {
			return schema.Field{}, false
		}
		if i == len(p)-1 {
			return *found, true
		}
		fields = found.Fields
	}
	return schema.Field{}, false
}

func copyValueAt(values map[string]any, p []string) (any, bool) {
	var v any = values
	for _, name := range p {
		m, ok := v.(map[string]any)
		if !ok {
			return nil, false
		}
		v, ok = m[name]
		if !ok {
			return nil, false
		}
	}
	return v, true
}

func setCopyValue(values map[string]any, p []string, v any) {
	if len(p) == 0 {
		return
	}
	m := values
	for _, k := range p[:len(p)-1] {
		child, ok := m[k].(map[string]any)
		if !ok {
			child = map[string]any{}
			m[k] = child
		}
		m = child
	}
	m[p[len(p)-1]] = v
}

func removeCopyDiagnostic(ds []SiteCopyDiagnostic, id string) []SiteCopyDiagnostic {
	out := ds[:0]
	for _, d := range ds {
		if d.ID != id {
			out = append(out, d)
		}
	}
	return out
}

func mappedFieldPath(
	source []string,
	mappings []SiteCopyMapping,
	omitted [][]string,
) ([]string, bool) {
	for _, mapping := range mappings {
		if len(source) < len(mapping.SourcePath) {
			continue
		}
		match := true
		for i := range mapping.SourcePath {
			if source[i] != mapping.SourcePath[i] {
				match = false
				break
			}
		}
		if !match {
			continue
		}
		dest := append([]string(nil), mapping.DestinationPath...)
		dest = append(dest, source[len(mapping.SourcePath):]...)
		for _, p := range omitted {
			if strings.Join(p, ".") == strings.Join(dest, ".") {
				return nil, false
			}
		}
		return dest, true
	}
	return nil, false
}

func mappedFieldPathForChoices(source []string, choices SiteCopyChoices) ([]string, bool) {
	destination, ok := mappedFieldPath(source, choices.Mappings, choices.Omitted)
	if !ok {
		return nil, false
	}
	if _, overridden := choices.Fields[strings.Join(destination, ".")]; overridden {
		return nil, false
	}
	return destination, true
}
