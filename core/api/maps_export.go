package api

import (
	"bytes"
	"context"
	"io/fs"
	"path"

	"github.com/webxsid/pressroom/core/maps"
)

// MapExport is the result of ExportMap: the two renders, where they are stored
// and whether this call changed them.
type MapExport struct {
	// Files are the Library paths holding the renders, SVG first. They are
	// listed whether or not this call had to write them.
	Files []string `json:"files"`
	// Svg and Mermaid are the contents of those files, so a caller can copy or
	// save them without another call.
	Svg     string `json:"svg"`
	Mermaid string `json:"mermaid"`
	// Changed is false when both files already held these bytes and nothing was committed.
	Changed  bool     `json:"changed"`
	Warnings []string `json:"warnings"`
	// SvgWarnings and MermaidWarnings are the warnings of each render alone, so saving one
	// format does not report the other's. Warnings is both, SVG first.
	SvgWarnings     []string `json:"svgWarnings"`
	MermaidWarnings []string `json:"mermaidWarnings"`
}

// renderMap renders map id from the Library tree site. Files is not set.
func renderMap(site fs.FS, id string) (MapExport, error) {
	dir, err := mapDir(id)
	if err != nil {
		return MapExport{}, err
	}
	mapYML, ok, err := readFSOptional(site, path.Join(dir, "map.yml"))
	if err != nil {
		return MapExport{}, err
	}
	if !ok {
		return MapExport{}, ErrMapNotFound
	}
	layoutYML, _, err := readFSOptional(site, path.Join(dir, "layout.yml"))
	if err != nil {
		return MapExport{}, err
	}
	discoveredYML, _, err := readFSOptional(site, path.Join(dir, "discovered.yml"))
	if err != nil {
		return MapExport{}, err
	}
	p, err := parseMapFiles(
		id,
		mapFiles{mapYML: mapYML, layoutYML: layoutYML, discoveredYML: discoveredYML},
	)
	if err != nil {
		return MapExport{}, err
	}
	titles, err := mapLiveTitles(site, p, nil)
	if err != nil {
		return MapExport{}, err
	}
	view := p.view(titles)
	svg, svgWarnings := maps.RenderSVG(view.Title, view.Graph)
	mmd, mmdWarnings := maps.RenderMermaid(view.Title, view.Graph)
	return MapExport{
		Files:    []string{},
		Svg:      string(svg),
		Mermaid:  string(mmd),
		Warnings: append(append([]string{}, svgWarnings...), mmdWarnings...),

		SvgWarnings:     append([]string{}, svgWarnings...),
		MermaidWarnings: append([]string{}, mmdWarnings...),
	}, nil
}

// RenderMap renders a map as SVG and Mermaid exactly as ExportMap would, and
// writes nothing: for saving a copy outside the Library. Files is empty and
// Changed false. A map this build cannot read is ErrMapReadOnly.
func (s *Service) RenderMap(id string) (MapExport, error) {
	var out MapExport
	err := s.withLibrary(func(lib *library) error {
		rev, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		site, err := lib.repo.FS(rev)
		if err != nil {
			return err
		}
		out, err = renderMap(site, id)
		return err
	})
	if err != nil {
		return MapExport{}, err
	}
	return out, nil
}

// ExportMap renders a map as an SVG and a Mermaid flowchart and stores them as
// maps/<id>/renders/map.svg and map.mmd in one local commit, "Export map". When
// both match what is stored, nothing is written. It never touches map.yml,
// layout.yml or discovered.yml, so the map's revision does not change, and the
// renders are never read back. Node positions come from layout.yml; nodes
// without one are placed in a grid (see maps.RenderSVG). A map this build
// cannot read is ErrMapReadOnly and is not written.
func (s *Service) ExportMap(id string) (MapExport, error) {
	dir, err := mapDir(id)
	if err != nil {
		return MapExport{}, err
	}
	svgPath := path.Join(dir, "renders", "map.svg")
	mmdPath := path.Join(dir, "renders", "map.mmd")
	out := MapExport{
		Files:           []string{svgPath, mmdPath},
		Warnings:        []string{},
		SvgWarnings:     []string{},
		MermaidWarnings: []string{},
	}
	err = s.libraryWrite(
		context.Background(),
		func(site fs.FS, _ func(string) string) (map[string][]byte, string, error) {
			rendered, err := renderMap(site, id)
			if err != nil {
				return nil, "", err
			}
			svg, mmd := []byte(rendered.Svg), []byte(rendered.Mermaid)
			out.Svg, out.Mermaid, out.Warnings = rendered.Svg, rendered.Mermaid, rendered.Warnings
			out.SvgWarnings, out.MermaidWarnings = rendered.SvgWarnings, rendered.MermaidWarnings

			files := map[string][]byte{}
			for target, content := range map[string][]byte{svgPath: svg, mmdPath: mmd} {
				stored, _, err := readFSOptional(site, target)
				if err != nil {
					return nil, "", err
				}
				if !bytes.Equal(stored, content) {
					files[target] = content
				}
			}
			if len(files) == 0 {
				return nil, "", nil
			}
			out.Changed = true
			return files, "Export map", nil
		},
	)
	if err != nil {
		return MapExport{}, err
	}
	return out, nil
}
