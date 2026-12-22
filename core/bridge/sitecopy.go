package bridge

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/sitecopy"
	"github.com/Omasiv/app/core/wire"
)

// copyPlanWire is the review as the shell sees it.
func copyPlanWire(p sitecopy.Plan, srcCollection string) wire.SiteCopyPlan {
	out := wire.SiteCopyPlan{
		SourceCollection: srcCollection, SourcePath: p.Path,
		SourceRev: p.Revs.Source, SourceBase: p.Revs.Base,
		DestinationCollection: p.Destination, DestinationRev: p.Revs.Destination,
		Slug: p.Slug, SourceFields: []wire.SiteCopySourceField{}, DestinationFields: []wire.SiteCopyField{},
		SuggestedMappings: []wire.SiteCopyMapping{}, Diagnostics: []wire.SiteCopyDiagnostic{},
		Blocked: p.Blocked(),
	}
	for _, sf := range p.Source {
		out.SourceFields = append(out.SourceFields, wire.SiteCopySourceField{
			Field: fieldWire(sf.Field), HasValue: !isEmptyValue(sf.Value), ValueJSON: encode(sf.Value),
		})
	}
	for _, f := range p.Target {
		out.DestinationFields = append(out.DestinationFields, fieldWire(f))
	}
	for _, m := range p.Suggested {
		out.SuggestedMappings = append(out.SuggestedMappings, wire.SiteCopyMapping{Source: m.Source, Destination: m.Destination})
	}
	out.InitialJSON = encode(p.Initial)
	for _, d := range p.Diagnostics {
		out.Diagnostics = append(out.Diagnostics, wire.SiteCopyDiagnostic{
			Severity: d.Severity, Code: d.Code, Message: d.Message, Field: d.Field,
		})
	}
	return out
}

func fieldWire(f schema.Field) wire.SiteCopyField {
	return wire.SiteCopyField{Name: f.Name, Type: string(f.Type), Required: f.Required, Of: string(f.Of)}
}

func isEmptyValue(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return x == ""
	case []any:
		return len(x) == 0
	}
	return false
}

// SiteCopyPrepare reviews copying entry entryPath of srcCollection, in the source site, into dstCollection of the
// destination site. It writes nothing. The two sites must be different folders.
func SiteCopyPrepare(
	srcDir, srcBranch, srcPrefix, srcUser, srcToken string,
	dstDir, dstBranch, dstPrefix, dstUser, dstToken string,
	srcCollection, entryPath, dstCollection string,
) *Reply {
	if srcDir == dstDir {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: fmt.Errorf("a copy needs two different sites")})
	}
	src, err := loadState(srcDir, srcBranch, srcPrefix, srcUser, srcToken)
	if err != nil {
		return failureReply(err)
	}
	dst, err := loadState(dstDir, dstBranch, dstPrefix, dstUser, dstToken)
	if err != nil {
		return failureReply(err)
	}
	sc, err := content.FindCollection(src.snap.Main, srcCollection)
	if err != nil {
		return failureReply(err)
	}
	dc, err := content.FindCollection(dst.snap.Main, dstCollection)
	if err != nil {
		return failureReply(err)
	}
	p, err := sitecopy.Prepare(context.Background(), src.snap, sc, entryPath, dst.snap, dc)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(copyPlanWire(p, srcCollection))}
}

// SiteCopyCreate records the copy as a draft in the destination site. planJSON is the review, as SiteCopyPrepare returned
// it. mappingsJSON is a JSON array of {source, destination}; fieldsJSON is a JSON object of destination values, which
// win over the mapped values. slug "" keeps the source slug. Both sites are checked against the review first.
func SiteCopyCreate(
	srcDir, srcBranch, srcPrefix, srcUser, srcToken string,
	dstDir, dstBranch, dstPrefix, dstUser, dstToken string,
	planJSON, slug, mappingsJSON, fieldsJSON, name, email string,
) *Reply {
	if srcDir == dstDir {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: fmt.Errorf("a copy needs two different sites")})
	}
	var plan wire.SiteCopyPlan
	if err := json.Unmarshal([]byte(planJSON), &plan); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	var ws []wire.SiteCopyMapping
	if err := json.Unmarshal([]byte(mappingsJSON), &ws); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	var fields map[string]any
	if fieldsJSON != "" {
		if err := json.Unmarshal([]byte(fieldsJSON), &fields); err != nil {
			return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
		}
	}
	mappings := make([]sitecopy.Mapping, 0, len(ws))
	for _, m := range ws {
		mappings = append(mappings, sitecopy.Mapping{Source: m.Source, Destination: m.Destination})
	}
	src, err := loadState(srcDir, srcBranch, srcPrefix, srcUser, srcToken)
	if err != nil {
		return failureReply(err)
	}
	dst, err := loadState(dstDir, dstBranch, dstPrefix, dstUser, dstToken)
	if err != nil {
		return failureReply(err)
	}
	sc, err := content.FindCollection(src.snap.Main, plan.SourceCollection)
	if err != nil {
		return failureReply(err)
	}
	dc, err := content.FindCollection(dst.snap.Main, plan.DestinationCollection)
	if err != nil {
		return failureReply(err)
	}
	revs := sitecopy.Revs{Source: plan.SourceRev, Destination: plan.DestinationRev, Base: plan.SourceBase}
	saved, err := sitecopy.Create(
		dst.s, src.snap, sc, plan.SourcePath, dst.snap, dc, revs, slug, mappings, fields,
		signature(name, email), time.Now(),
	)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.Saved{Draft: saved.Draft, Rev: saved.Rev, Changed: saved.Changed, Path: saved.Path})}
}
