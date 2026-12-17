package bridge

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

const bridgeMapID = "0123456789abcdef0123456789abcdef"

// mapSite is a site with one map on the publish branch.
func mapSite(t *testing.T) string {
	t.Helper()
	mapYML := "version: 1\nid: " + bridgeMapID + "\ntitle: Spring\ncreated: 2026-11-27T10:30:00Z\nupdated: 2026-11-27T10:30:00Z\n" +
		"scope:\n  collections: [posts]\n  tags: []\n  seeds: []\nnodes:\n  - key: entry:posts/a.md\n    type: entry\n    title: A\n" +
		"edges: []\nexclusions: []\ndismissed: []\nannotations:\n  \"entry:posts/a.md|tag:go|manual\": \"a note\"\n"
	files := fstest.MapFS{
		"omasiv.yml":                       {Data: []byte(mediaConfig)},
		"maps/" + bridgeMapID + "/map.yml": {Data: []byte(mapYML)},
	}
	return cloneFor(t, readSite(t, testgit.New(t), files))
}

func TestMapsListGetAndCreate(t *testing.T) {
	dir := mapSite(t)
	var list wire.MapList
	mustValue(t, MapsList(dir, "main", "omasiv", "", ""), &list)
	if len(list.Maps) != 1 || list.Maps[0].ID != bridgeMapID || list.Maps[0].Nodes != 1 {
		t.Fatalf("list = %+v", list)
	}
	var view wire.MapView
	mustValue(t, MapGet(dir, "main", "omasiv", "", "", bridgeMapID), &view)
	if view.Title != "Spring" || len(view.Annotations) != 1 || view.Annotations[0].Text != "a note" || view.Revision == "" {
		t.Fatalf("view = %+v", view)
	}
	var created wire.MapView
	mustValue(t, MapCreate(dir, "main", "omasiv", "", "", `{"title":"Ideas","purpose":"Loose","scope":{"collections":[],"tags":["go"],"seeds":[]}}`, writeName, writeEmail), &created)
	if created.Title != "Ideas" || created.Scope.Tags[0] != "go" || len(created.Graph.Nodes) != 0 {
		t.Fatalf("created = %+v", created)
	}
	var after wire.MapList
	mustValue(t, MapsList(dir, "main", "omasiv", "", ""), &after)
	if len(after.Maps) != 2 {
		t.Fatalf("after create, list has %d maps", len(after.Maps))
	}
}

func TestMapDeleteStaleAndCurrent(t *testing.T) {
	dir := mapSite(t)
	var view wire.MapView
	mustValue(t, MapGet(dir, "main", "omasiv", "", "", bridgeMapID), &view)
	if r := MapDelete(dir, "main", "omasiv", "", "", bridgeMapID, "old-revision", writeName, writeEmail); r.Code != "stale" {
		t.Fatalf("stale delete: code = %q (%s), want stale", r.Code, r.Message)
	}
	if r := MapDelete(dir, "main", "omasiv", "", "", bridgeMapID, view.Revision, writeName, writeEmail); r.Code != "" {
		t.Fatalf("delete: %s %s", r.Code, r.Message)
	}
	var list wire.MapList
	mustValue(t, MapsList(dir, "main", "omasiv", "", ""), &list)
	if len(list.Maps) != 0 {
		t.Fatal("the deleted map is still listed")
	}
}

func TestMapErrorsHaveCodes(t *testing.T) {
	dir := mapSite(t)
	if r := MapGet(dir, "main", "omasiv", "", "", "ffffffffffffffffffffffffffffffff"); r.Code != "notFound" {
		t.Fatalf("missing map: code = %q, want notFound", r.Code)
	}
	if r := MapCreate(dir, "main", "omasiv", "", "", `{"title":`, writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("bad JSON: code = %q, want invalid", r.Code)
	}
}

func TestMapSaveLayoutAndStaleRefusal(t *testing.T) {
	dir := mapSite(t)
	var view wire.MapView
	mustValue(t, MapGet(dir, "main", "omasiv", "", "", bridgeMapID), &view)
	var saved wire.MapView
	mustValue(t, MapSaveLayout(dir, "main", "omasiv", "", "", bridgeMapID, view.Revision,
		`{"positions":[{"key":"entry:posts/a.md","x":4,"y":5}],"view":{"x":1,"y":2,"zoom":1.5}}`, writeName, writeEmail), &saved)
	if saved.Graph.View.Zoom != 1.5 || saved.Revision == view.Revision {
		t.Fatalf("saved layout: zoom %v, revision unchanged = %v", saved.Graph.View.Zoom, saved.Revision == view.Revision)
	}
	if r := MapSaveLayout(dir, "main", "omasiv", "", "", bridgeMapID, view.Revision, `{"positions":[],"view":{}}`, writeName, writeEmail); r.Code != "stale" {
		t.Fatalf("stale layout: code = %q, want stale", r.Code)
	}
}

func TestMapRefreshAndUpdateScope(t *testing.T) {
	dir := mapSite(t)
	var view wire.MapView
	mustValue(t, MapRefresh(dir, "main", "omasiv", "", "", bridgeMapID, writeName, writeEmail), &view)
	if view.Title != "Spring" {
		t.Fatalf("refreshed view = %+v", view)
	}
	if r := MapUpdateScope(dir, "main", "omasiv", "", "", bridgeMapID, "old-revision", `{"collections":[],"tags":[],"seeds":[]}`, writeName, writeEmail); r.Code != "stale" {
		t.Fatalf("stale scope update: code = %q, want stale", r.Code)
	}
	var updated wire.MapView
	mustValue(t, MapUpdateScope(dir, "main", "omasiv", "", "", bridgeMapID, view.Revision, `{"collections":["guides"],"tags":[],"seeds":[]}`, writeName, writeEmail), &updated)
	if len(updated.Scope.Collections) != 1 || updated.Scope.Collections[0] != "guides" {
		t.Fatalf("scope = %+v", updated.Scope)
	}
}

func TestMapEditOverTheBridge(t *testing.T) {
	dir := mapSite(t)
	var view wire.MapView
	mustValue(t, MapGet(dir, "main", "omasiv", "", "", bridgeMapID), &view)
	var edited wire.MapView
	mustValue(t, MapEdit(dir, "main", "omasiv", "", "", bridgeMapID, view.Revision,
		`[{"name":"addNode","hasNode":true,"node":{"key":"","type":"plan","title":"Idea"}}]`, writeName, writeEmail), &edited)
	if edited.Revision == view.Revision || len(edited.Graph.Nodes) < 2 {
		t.Fatalf("edited = %+v", edited.Graph.Nodes)
	}
	if r := MapEdit(dir, "main", "omasiv", "", "", bridgeMapID, view.Revision,
		`[{"name":"addNode","hasNode":true,"node":{"key":"","type":"plan","title":"Late"}}]`, writeName, writeEmail); r.Code != "stale" {
		t.Fatalf("stale edit: code = %q, want stale", r.Code)
	}
	if r := MapEdit(dir, "main", "omasiv", "", "", bridgeMapID, edited.Revision,
		`[{"name":"removeEdge","hasEdge":true,"edge":{"from":"plan:a","to":"plan:b","kind":"link"}}]`, writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("invalid edit: code = %q (%s), want invalid", r.Code, r.Message)
	}
}

func TestMapRenderAndExport(t *testing.T) {
	dir := mapSite(t)
	var r wire.MapRenders
	mustValue(t, MapRender(dir, "main", "omasiv", "", "", bridgeMapID), &r)
	if !strings.Contains(r.Svg, "<svg") || !strings.Contains(r.Mermaid, "flowchart") {
		t.Fatalf("renders: svg=%.40q mermaid=%.40q", r.Svg, r.Mermaid)
	}
	var first wire.MapExportResult
	mustValue(t, MapExport(dir, "main", "omasiv", "", "", bridgeMapID, writeName, writeEmail), &first)
	if !first.Changed || len(first.Files) != 2 {
		t.Fatalf("first export = %+v", first)
	}
	var second wire.MapExportResult
	mustValue(t, MapExport(dir, "main", "omasiv", "", "", bridgeMapID, writeName, writeEmail), &second)
	if second.Changed {
		t.Fatal("an export with nothing changed committed again")
	}
}
