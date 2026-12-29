package bridge

import (
	"errors"
	"path/filepath"
	"slices"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/links"
	"github.com/Omasiv/app/core/preview"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
	"github.com/Omasiv/app/core/wire"
)

// PreviewPrepare makes folder hold the published site with the open post's draft over it, and says how to serve it (ADR
// 0267). The shell calls it to start a preview, and again after each save or when another post is opened: only what changed
// is written. collection and path are the open post, "" for none; a single file has no collection. folder is an absolute path of the preview's own. Nothing
// is written for a site whose generator has no preview. Value is a wire.PreviewPlan.
func PreviewPrepare(dir, branch, prefix, username, token, folder, collection, path string) *Reply {
	if !filepath.IsAbs(folder) {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errors.New("the preview's folder must be an absolute path")})
	}
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	out := wire.PreviewPlan{Argv: []string{}, Needs: []wire.PreviewNeed{}, Limits: []wire.PreviewLimit{}}
	gen := schema.DetectGenerator(st.snap.Main)
	if gen != schema.Generic().Name() {
		out.Generator = gen
	}
	if !preview.Supports(gen) {
		return &Reply{Value: encode(out)}
	}
	out.Supported = true

	var draft *site.View
	if collection != "" && path != "" {
		c, err := content.CollectionNamed(st.sch.Collections, collection)
		if err != nil {
			return failureReply(err)
		}
		// With no known address the shell shows the front page.
		out.Page, err = links.PostAddress(st.snap, c, path)
		if err != nil && !errors.Is(err, repo.ErrInvalid) {
			return failureReply(err)
		}
	}
	if path != "" {
		if i := slices.IndexFunc(st.snap.Drafts, func(d site.View) bool { return slices.Contains(d.Touched, path) }); i >= 0 {
			draft = &st.snap.Drafts[i]
		}
	}
	lacks, err := preview.Sync(folder, st.snap.Main, draft)
	if err != nil {
		return failureReply(err)
	}
	cmd, err := preview.CommandFor(gen, st.snap.Main, folder)
	if err != nil {
		return failureReply(err)
	}
	out.Argv = append(out.Argv, cmd.Argv...)
	for _, n := range cmd.Needs {
		out.Needs = append(out.Needs, wire.PreviewNeed{Name: n.Name, Program: n.Program, Command: n.Command, URL: n.URL})
	}
	if len(lacks.Submodules) > 0 {
		out.Limits = append(out.Limits, wire.PreviewLimit{Kind: "submodule", Paths: lacks.Submodules})
	}
	if len(lacks.Links) > 0 {
		out.Limits = append(out.Limits, wire.PreviewLimit{Kind: "link", Paths: lacks.Links})
	}
	if cmd.Exposed {
		out.Limits = append(out.Limits, wire.PreviewLimit{Kind: "network", Paths: []string{}})
	}
	return &Reply{Value: encode(out)}
}
