package maps

import (
	"bytes"
	"context"
	"path"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
	"github.com/go-git/go-git/v5/plumbing"
)

// Renders is a map drawn as an SVG and a Mermaid flowchart (ADR 0062), with the warnings of each render alone.
type Renders struct {
	SVG             []byte
	Mermaid         []byte
	SVGWarnings     []string
	MermaidWarnings []string
}

// Export is the result of Export: the two render files, where they are stored, their contents, and whether this call
// changed them.
type Export struct {
	Files           []string
	Svg             string
	Mermaid         string
	Changed         bool
	Warnings        []string
	SvgWarnings     []string
	MermaidWarnings []string
}

// RenderOf draws map id from the site as snap shows it. It writes nothing; it is for saving a copy outside the site.
func RenderOf(ctx context.Context, snap content.Snapshot, id string) (Renders, error) {
	f, err := readMapFiles(snap, id)
	if err != nil {
		return Renders{}, err
	}
	p, err := parseFiles(id, f)
	if err != nil {
		return Renders{}, err
	}
	titles, err := titlesOf(snap)
	if err != nil {
		return Renders{}, err
	}
	v := p.view(titles)
	svg, svgWarnings := RenderSVG(v.Title, v.Graph)
	mmd, mmdWarnings := RenderMermaid(v.Title, v.Graph)
	return Renders{
		SVG:             svg,
		Mermaid:         mmd,
		SVGWarnings:     append([]string{}, svgWarnings...),
		MermaidWarnings: append([]string{}, mmdWarnings...),
	}, nil
}

// ExportMap renders map id and stores the renders as renders/map.svg and renders/map.mmd, in one publish-branch commit,
// "Export map". When both match what is stored, nothing is written. The map's files are not touched, so its revision does
// not change. A map this build cannot read is ErrReadOnly and is not written.
func ExportMap(ctx context.Context, t Target, snap content.Snapshot, id string, author repo.Signature) (Export, error) {
	dir, err := mapDir(id)
	if err != nil {
		return Export{}, err
	}
	r, err := RenderOf(ctx, snap, id)
	if err != nil {
		return Export{}, err
	}
	svgPath := path.Join(dir, "renders", "map.svg")
	mmdPath := path.Join(dir, "renders", "map.mmd")
	out := Export{
		Files:           []string{svgPath, mmdPath},
		Svg:             string(r.SVG),
		Mermaid:         string(r.Mermaid),
		SvgWarnings:     r.SVGWarnings,
		MermaidWarnings: r.MermaidWarnings,
		Warnings:        append(append([]string{}, r.SVGWarnings...), r.MermaidWarnings...),
	}
	var changes []repo.Change
	for _, item := range []struct {
		p       string
		content []byte
	}{{svgPath, r.SVG}, {mmdPath, r.Mermaid}} {
		stored, err := readOptional(snap, item.p)
		if err != nil {
			return Export{}, err
		}
		if !bytes.Equal(stored, item.content) {
			changes = append(changes, repo.Change{Path: item.p, Content: item.content})
		}
	}
	if len(changes) == 0 {
		return out, nil
	}
	if _, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev), changes, "Export map", author); err != nil {
		return Export{}, err
	}
	out.Changed = true
	return out, nil
}
