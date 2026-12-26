package bridge

import (
	"fmt"
	"time"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/sitecopy"
	"github.com/Omasiv/app/core/wire"
)

// copyPlanWire is the review as the shell sees it.
func copyPlanWire(p sitecopy.Plan) wire.SiteCopyPlan {
	notes := func(in []sitecopy.Note) []wire.SiteCopyNote {
		out := []wire.SiteCopyNote{}
		for _, n := range in {
			out = append(out, wire.SiteCopyNote{Field: n.Field, Label: n.Label, Code: n.Code, Detail: n.Detail})
		}
		return out
	}
	return wire.SiteCopyPlan{
		SourceRev: p.Revs.Source, SourceBase: p.Revs.Base, DestinationRev: p.Revs.Destination, Slug: p.Slug,
		Fields: append([]string{}, p.Fields...), HasText: p.HasText, Pictures: p.Pictures, Files: p.Files,
		Folder: p.Folder, Linked: p.Linked, Links: p.Links, SiteMarkup: p.SiteMarkup,
		LeftOut: notes(p.LeftOut), Blockers: notes(p.Blockers),
	}
}

// copyRequest opens both sites. They must be different folders.
func copyRequest(
	srcDir, srcBranch, srcPrefix, srcUser, srcToken, srcURL string,
	dstDir, dstBranch, dstPrefix, dstUser, dstToken string,
	srcCollection, entryPath, dstCollection string,
) (sitecopy.Request, readState, error) {
	if srcDir == dstDir {
		return sitecopy.Request{}, readState{}, &repo.Error{Code: repo.CodeInvalid, Err: fmt.Errorf("a copy needs two different sites")}
	}
	src, err := loadState(srcDir, srcBranch, srcPrefix, srcUser, srcToken)
	if err != nil {
		return sitecopy.Request{}, readState{}, err
	}
	dst, err := loadState(dstDir, dstBranch, dstPrefix, dstUser, dstToken)
	if err != nil {
		return sitecopy.Request{}, readState{}, err
	}
	return sitecopy.Request{
		Source: src.snap, SourceCollection: srcCollection, SourcePath: entryPath, SourceURL: srcURL,
		Destination: dst.snap, DestinationCollection: dstCollection,
	}, dst, nil
}

// SiteCopyPrepare reviews copying entry entryPath of srcCollection, in the source site, into dstCollection of the
// destination site (ADR 0230). It writes nothing. srcURL is the source site's live address, "" when it is not known.
// Value is a wire.SiteCopyPlan.
func SiteCopyPrepare(
	srcDir, srcBranch, srcPrefix, srcUser, srcToken, srcURL string,
	dstDir, dstBranch, dstPrefix, dstUser, dstToken string,
	srcCollection, entryPath, dstCollection string,
) *Reply {
	req, _, err := copyRequest(srcDir, srcBranch, srcPrefix, srcUser, srcToken, srcURL,
		dstDir, dstBranch, dstPrefix, dstUser, dstToken, srcCollection, entryPath, dstCollection)
	if err != nil {
		return failureReply(err)
	}
	p, err := sitecopy.Prepare(req)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(copyPlanWire(p))}
}

// SiteCopyCreate records the copy as a draft in the destination site, with its pictures. srcRev, srcBase and dstRev are
// the review's: a site or an entry that changed since is stale. slug "" keeps the source's. Value is a wire.Saved.
func SiteCopyCreate(
	srcDir, srcBranch, srcPrefix, srcUser, srcToken, srcURL string,
	dstDir, dstBranch, dstPrefix, dstUser, dstToken string,
	srcCollection, entryPath, dstCollection, srcRev, srcBase, dstRev, slug, name, email string,
) *Reply {
	req, dst, err := copyRequest(srcDir, srcBranch, srcPrefix, srcUser, srcToken, srcURL,
		dstDir, dstBranch, dstPrefix, dstUser, dstToken, srcCollection, entryPath, dstCollection)
	if err != nil {
		return failureReply(err)
	}
	saved, err := sitecopy.Create(dst.s, req, sitecopy.Revs{Source: srcRev, Destination: dstRev, Base: srcBase}, slug,
		signature(name, email), time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.Saved{Draft: saved.Draft, Rev: saved.Rev, Changed: saved.Changed, Path: saved.Path})}
}
