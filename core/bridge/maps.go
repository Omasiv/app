package bridge

import (
	"context"
	"encoding/json"
	"sort"
	"time"

	"github.com/Omasiv/app/core/maps"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// Maps (ADRs 0059 and 0060). A map is listed, opened, created, deleted, drawn, refreshed, re-scoped and laid out here. The
// editing operations come in a later slice. A new map, a scope, and a layout are passed as JSON.

// mapScopeFromWire is the core's scope for a wire scope.
func mapScopeFromWire(w wire.MapScope) maps.Scope {
	return maps.Scope{Collections: w.Collections, Tags: w.Tags, Seeds: w.Seeds}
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
		Scope:       wire.MapScope{Collections: v.Scope.Collections, Tags: v.Scope.Tags, Seeds: v.Scope.Seeds},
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
	for _, n := range v.Graph.Nodes {
		row := wire.MapGraphNode{
			Key: n.Key, Type: string(n.Type), Title: n.Title, Note: n.Note, Color: n.Color, URL: n.URL,
			Missing: n.Missing, Manual: n.Manual, HasPosition: n.X != nil,
		}
		if n.X != nil {
			row.X = *n.X
		}
		if n.Y != nil {
			row.Y = *n.Y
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

// MapsList lists the maps of the site, with a diagnostic for each folder that could not be read.
func MapsList(dir, branch, prefix, username, token string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	l, err := maps.List(context.Background(), st.snap)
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
func MapGet(dir, branch, prefix, username, token, id string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	v, err := maps.Get(context.Background(), st.snap, id)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(mapViewWire(v))}
}

// MapCreate creates a map from newJSON (a wire.MapNew) and returns it as drawn.
func MapCreate(dir, branch, prefix, username, token, newJSON, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	var w wire.MapNew
	if err := json.Unmarshal([]byte(newJSON), &w); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	in := maps.NewMap{Title: w.Title, Purpose: w.Purpose, Scope: mapScopeFromWire(w.Scope)}
	v, err := maps.Create(context.Background(), maps.Target{Site: st.s}, st.snap, in, signature(name, email), time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(mapViewWire(v))}
}

// MapDelete removes a map. revision is the Revision the caller read; a map that changed since is refused as stale.
func MapDelete(dir, branch, prefix, username, token, id, revision, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	if err := maps.Delete(context.Background(), maps.Target{Site: st.s}, st.snap, id, revision, signature(name, email)); err != nil {
		return failureReply(err)
	}
	return &Reply{}
}

// MapSaveLayout saves the canvas of a map. layoutJSON is a wire.MapLayout; revision is the Revision the caller read.
func MapSaveLayout(dir, branch, prefix, username, token, id, revision, layoutJSON, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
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
	v, err := maps.SaveLayout(context.Background(), maps.Target{Site: st.s}, st.snap, id, revision, l, signature(name, email))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(mapViewWire(v))}
}

// MapRefresh rebuilds a map's discovery from the site as it is now, and returns the map as drawn.
func MapRefresh(dir, branch, prefix, username, token, id, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	v, err := maps.Refresh(context.Background(), maps.Target{Site: st.s}, st.snap, id, signature(name, email))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(mapViewWire(v))}
}

// MapUpdateScope replaces a map's scope, rebuilds its discovery, and returns the map as drawn. scopeJSON is a
// wire.MapScope; revision is the Revision the caller read.
func MapUpdateScope(dir, branch, prefix, username, token, id, revision, scopeJSON, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	var w wire.MapScope
	if err := json.Unmarshal([]byte(scopeJSON), &w); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	v, err := maps.UpdateScope(context.Background(), maps.Target{Site: st.s}, st.snap, id, revision, mapScopeFromWire(w), signature(name, email), time.Now())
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
		out = append(out, op)
	}
	return out
}

// MapEdit applies ops (a JSON array of wire.MapOp) to a map in order, in one commit. revision is the Revision the caller
// read. An invalid op refuses the whole edit as "invalid", and writes nothing.
func MapEdit(dir, branch, prefix, username, token, id, revision, opsJSON, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	var ws []wire.MapOp
	if err := json.Unmarshal([]byte(opsJSON), &ws); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	v, err := maps.Edit(context.Background(), maps.Target{Site: st.s}, st.snap, id, revision, mapOpsFromWire(ws), signature(name, email), time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(mapViewWire(v))}
}

// MapRender draws map id as SVG and Mermaid without writing anything, for saving a copy outside the site.
func MapRender(dir, branch, prefix, username, token, id string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	r, err := maps.RenderOf(context.Background(), st.snap, id)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.MapRenders{
		Svg: string(r.SVG), Mermaid: string(r.Mermaid),
		SvgWarnings: r.SVGWarnings, MermaidWarnings: r.MermaidWarnings,
	})}
}

// MapExport stores map id's renders in the site as renders/map.svg and renders/map.mmd, in one commit, when they changed.
func MapExport(dir, branch, prefix, username, token, id, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	e, err := maps.ExportMap(context.Background(), maps.Target{Site: st.s}, st.snap, id, signature(name, email))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.MapExportResult{
		Files: e.Files, Svg: e.Svg, Mermaid: e.Mermaid, Changed: e.Changed,
		Warnings: e.Warnings, SvgWarnings: e.SvgWarnings, MermaidWarnings: e.MermaidWarnings,
	})}
}
