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

// Maps (ADR 0059). A map is listed, opened, created and deleted here; drawing it, editing it and refreshing it come in
// later slices. A new map is passed as JSON (a wire.MapNew).

// mapScopeFromWire is the core's scope for a wire scope.
func mapScopeFromWire(w wire.MapScope) maps.Scope {
	return maps.Scope{Collections: w.Collections, Tags: w.Tags, Seeds: w.Seeds}
}

// mapViewWire is a map as the shell reads it. Annotations are sorted by edge so the list is stable.
func mapViewWire(v maps.View) wire.MapView {
	out := wire.MapView{
		ID:         v.ID,
		Title:      v.Title,
		Purpose:    v.Purpose,
		Revision:   v.Revision,
		Created:    v.Created.UTC().Format(time.RFC3339),
		Updated:    v.Updated.UTC().Format(time.RFC3339),
		Scope:      wire.MapScope{Collections: v.Scope.Collections, Tags: v.Scope.Tags, Seeds: v.Scope.Seeds},
		Nodes:      []wire.MapNode{},
		Edges:      []wire.MapEdge{},
		Exclusions: v.Exclusions,
		Dismissed:  v.Dismissed,
	}
	for _, n := range v.Nodes {
		out.Nodes = append(out.Nodes, wire.MapNode{Key: n.Key, Type: string(n.Type), Title: n.Title, Note: n.Note, Color: n.Color, URL: n.URL})
	}
	for _, e := range v.Edges {
		out.Edges = append(out.Edges, wire.MapEdge{From: e.From, To: e.To, Kind: string(e.Kind), Reason: e.Reason, Label: e.Label})
	}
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

// MapGet returns one map as its file holds it.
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

// MapCreate creates a map from newJSON (a wire.MapNew) and returns it.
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
