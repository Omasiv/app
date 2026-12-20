package bridge

import (
	"context"
	"encoding/json"
	"slices"
	"sort"
	"time"

	"github.com/Omasiv/app/core/library"
	"github.com/Omasiv/app/core/maps"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// Maps of the Library (ADR 0141). A new map, a scope, a layout and the edits are passed as JSON.

// mapScopeFromWire is the core's scope for a wire scope.
func mapScopeFromWire(w wire.MapScope) maps.Scope {
	s := maps.Scope{Library: maps.LibraryScope{Notes: w.Notes, Saved: w.Saved}, Tags: w.Tags, Seeds: w.Seeds}
	for _, site := range w.Sites {
		s.Sites = append(s.Sites, maps.SiteScope{SiteID: site.Site, Collections: append([]string{}, site.Collections...)})
	}
	return s
}

func mapScopeWire(s maps.Scope) wire.MapScope {
	w := wire.MapScope{
		Notes: s.Library.Notes, Saved: s.Library.Saved, Sites: []wire.MapSiteScope{}, Tags: s.Tags, Seeds: s.Seeds,
	}
	for _, site := range s.Sites {
		w.Sites = append(w.Sites, wire.MapSiteScope{Site: site.SiteID, Collections: append([]string{}, site.Collections...)})
	}
	return w
}

// mapSites reads the clones of the sites in sitesJSON (a JSON array of wire.MapSite) for a map.
func mapSites(sitesJSON string) (library.SiteReader, error) {
	var known []wire.MapSite
	if err := json.Unmarshal([]byte(sitesJSON), &known); err != nil {
		return nil, &repo.Error{Code: repo.CodeInvalid, Err: err}
	}
	return func(_ context.Context, ids []string) maps.SiteEntries {
		out := maps.SiteEntries{Entries: map[string][]maps.EntryInput{}, Skipped: map[string]string{}}
		for _, id := range ids {
			i := slices.IndexFunc(known, func(s wire.MapSite) bool { return s.ID == id })
			if i < 0 {
				out.Skipped[id] = "One of its sites is not in the app"
				continue
			}
			s := known[i]
			st, err := loadState(s.Dir, s.Branch, s.Prefix, s.Username, s.Token)
			if err == nil {
				out.Entries[id], err = maps.ReadSite(st.snap, id)
			}
			if err != nil {
				delete(out.Entries, id)
				out.Skipped[id] = "“" + s.Name + "” can't be read now"
			}
		}
		return out
	}, nil
}

func mapEdgeWire(e maps.Edge) wire.MapEdge {
	return wire.MapEdge{From: e.From, To: e.To, Kind: string(e.Kind), Reason: e.Reason, Label: e.Label}
}

// mapViewWire is a map as the shell reads it. Annotations are sorted by edge so the list is stable.
func mapViewWire(v maps.View) wire.MapView {
	out := wire.MapView{
		ID:          v.ID,
		Title:       v.Title,
		Purpose:     v.Purpose,
		Revision:    v.Revision,
		Created:     v.Created.UTC().Format(time.RFC3339),
		Updated:     v.Updated.UTC().Format(time.RFC3339),
		Scope:       mapScopeWire(v.Scope),
		Exclusions:  v.Exclusions,
		Dismissed:   v.Dismissed,
		Diagnostics: append([]string{}, v.Diagnostics...),
	}
	g := wire.MapGraph{
		Nodes:     []wire.MapGraphNode{},
		Edges:     []wire.MapGraphEdge{},
		Excluded:  []wire.MapEdge{},
		View:      wire.MapCanvas{X: v.Graph.View.X, Y: v.Graph.View.Y, Zoom: v.Graph.View.Zoom},
		Truncated: v.Graph.Truncated,
		Warnings:  append([]string{}, v.Graph.Warnings...),
	}
	places := maps.Arrange(v.Graph)
	for _, n := range v.Graph.Nodes {
		row := wire.MapGraphNode{
			Key: n.Key, Type: string(n.Type), Title: n.Title, Note: n.Note, Color: n.Color, URL: n.URL,
			Missing: n.Missing, Manual: n.Manual, HasPosition: n.X != nil,
			X: places[n.Key].X, Y: places[n.Key].Y,
		}
		g.Nodes = append(g.Nodes, row)
	}
	for _, e := range v.Graph.Edges {
		g.Edges = append(g.Edges, wire.MapGraphEdge{
			From: e.From, To: e.To, Kind: string(e.Kind), Reason: e.Reason, Label: e.Label,
			Manual: e.Manual, Annotated: e.Annotated, Vanished: e.Vanished,
		})
	}
	for _, e := range v.Graph.Excluded {
		g.Excluded = append(g.Excluded, mapEdgeWire(e))
	}
	out.Graph = g
	out.Annotations = []wire.MapAnnotation{}
	for k, text := range v.Annotations {
		out.Annotations = append(out.Annotations, wire.MapAnnotation{Edge: k, Text: text})
	}
	sort.Slice(out.Annotations, func(i, j int) bool { return out.Annotations[i].Edge < out.Annotations[j].Edge })
	return out
}

// MapsList lists the maps of the Library, with a diagnostic for each folder that could not be read.
func MapsList(dataDir string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	l, err := library.ListMaps(context.Background(), r)
	if err != nil {
		return failureReply(err)
	}
	out := wire.MapList{Maps: []wire.MapSummary{}, Diagnostics: []wire.MapDiagnostic{}}
	for _, m := range l.Maps {
		out.Maps = append(out.Maps, wire.MapSummary{ID: m.ID, Title: m.Title, Nodes: m.Nodes, Updated: m.Updated.UTC().Format(time.RFC3339)})
	}
	for _, d := range l.Diagnostics {
		out.Diagnostics = append(out.Diagnostics, wire.MapDiagnostic{Path: d.Path, Message: d.Message})
	}
	return &Reply{Value: encode(out)}
}

// MapGet returns one map as drawn.
func MapGet(dataDir, id string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	v, err := library.GetMap(context.Background(), r, id)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(mapViewWire(v))}
}

// MapCreate creates a map from newJSON (a wire.MapNew) and returns it as drawn. sitesJSON (a JSON array of wire.MapSite) has
// the sites of its scope.
func MapCreate(dataDir, newJSON, sitesJSON string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	var w wire.MapNew
	if err := json.Unmarshal([]byte(newJSON), &w); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	read, err := mapSites(sitesJSON)
	if err != nil {
		return failureReply(err)
	}
	in := maps.NewMap{Title: w.Title, Purpose: w.Purpose, Scope: mapScopeFromWire(w.Scope)}
	v, err := library.CreateMap(context.Background(), r, in, read, time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(mapViewWire(v))}
}

// MapDelete removes a map. revision is the Revision the caller read; a map that changed since is refused as stale.
func MapDelete(dataDir, id, revision string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	if err := library.DeleteMap(context.Background(), r, id, revision, time.Now()); err != nil {
		return failureReply(err)
	}
	return &Reply{}
}

// MapSaveLayout saves the canvas of a map. layoutJSON is a wire.MapLayout; revision is the Revision the caller read.
func MapSaveLayout(dataDir, id, revision, layoutJSON string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	var w wire.MapLayout
	if err := json.Unmarshal([]byte(layoutJSON), &w); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	l := maps.CanvasLayout{
		Positions: map[string]maps.Position{},
		View:      maps.CanvasView{X: w.View.X, Y: w.View.Y, Zoom: w.View.Zoom},
	}
	for _, p := range w.Positions {
		l.Positions[p.Key] = maps.Position{X: p.X, Y: p.Y}
	}
	v, err := library.SaveMapLayout(context.Background(), r, id, revision, l, time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(mapViewWire(v))}
}

// MapRefresh rebuilds a map's discovery from the Library and its sites as they are now, and returns the map as drawn.
// sitesJSON is as for MapCreate. A site that is not in it, or cannot be read, leaves the map as it is, with a diagnostic.
func MapRefresh(dataDir, id, sitesJSON string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	read, err := mapSites(sitesJSON)
	if err != nil {
		return failureReply(err)
	}
	v, err := library.RefreshMap(context.Background(), r, id, read, time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(mapViewWire(v))}
}

// MapUpdateScope replaces a map's scope, rebuilds its discovery, and returns the map as drawn. scopeJSON is a
// wire.MapScope; revision is the Revision the caller read.
// sitesJSON is as for MapCreate.
func MapUpdateScope(dataDir, id, revision, scopeJSON, sitesJSON string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	var w wire.MapScope
	if err := json.Unmarshal([]byte(scopeJSON), &w); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	read, err := mapSites(sitesJSON)
	if err != nil {
		return failureReply(err)
	}
	v, err := library.UpdateMapScope(context.Background(), r, id, revision, mapScopeFromWire(w), read, time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(mapViewWire(v))}
}

// mapOpsFromWire is the core's ops for a list of wire ops.
func mapOpsFromWire(ws []wire.MapOp) []maps.Op {
	out := make([]maps.Op, 0, len(ws))
	for _, w := range ws {
		op := maps.Op{Name: w.Name, Key: w.Key, NewKey: w.NewKey, Text: w.Text}
		if w.HasNode {
			op.Node = &maps.Node{
				Key: w.Node.Key, Type: maps.NodeType(w.Node.Type), Title: w.Node.Title,
				Note: w.Node.Note, Color: w.Node.Color, URL: w.Node.URL,
			}
		}
		if w.HasEdge {
			op.Edge = &maps.Edge{
				From: w.Edge.From, To: w.Edge.To, Kind: maps.EdgeKind(w.Edge.Kind),
				Reason: w.Edge.Reason, Label: w.Edge.Label,
			}
		}
		if w.HasPlace {
			op.Place = &maps.Position{X: w.X, Y: w.Y}
		}
		out = append(out, op)
	}
	return out
}

// MapEdit applies ops (a JSON array of wire.MapOp) to a map in order, in one commit. revision is the Revision the caller
// read. An invalid op refuses the whole edit as "invalid", and writes nothing.
func MapEdit(dataDir, id, revision, opsJSON string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	var ws []wire.MapOp
	if err := json.Unmarshal([]byte(opsJSON), &ws); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	v, err := library.EditMap(context.Background(), r, id, revision, mapOpsFromWire(ws), time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(mapViewWire(v))}
}

// MapRender draws map id as SVG and Mermaid without writing anything, for saving a copy outside the Library.
func MapRender(dataDir, id string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	d, err := library.RenderMap(context.Background(), r, id)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.MapRenders{
		Svg: string(d.SVG), Mermaid: string(d.Mermaid),
		SvgWarnings: d.SVGWarnings, MermaidWarnings: d.MermaidWarnings,
	})}
}

// MapExport stores map id's renders in the Library as renders/map.svg and renders/map.mmd, in one commit, when they changed.
func MapExport(dataDir, id string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	e, err := library.ExportMap(context.Background(), r, id, time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.MapExportResult{
		Files: e.Files, Svg: e.Svg, Mermaid: e.Mermaid, Changed: e.Changed,
		Warnings: e.Warnings, SvgWarnings: e.SvgWarnings, MermaidWarnings: e.MermaidWarnings,
	})}
}
