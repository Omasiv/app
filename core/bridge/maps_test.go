package bridge

import (
	"github.com/Omasiv/app/core/internal/testgit"
	"slices"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/wire"
)

// mapLibrary is a Library with one note and a map of it.
func mapLibrary(t *testing.T) (dir, id string) {
	t.Helper()
	dir = t.TempDir()
	mustValue(t, LibraryCreate(dir), &wire.LibraryStatus{})
	mustValue(t, NoteCreate(dir, "A", "Text.", `["go"]`), &wire.Note{})
	var v wire.MapView
	mustValue(t, MapCreate(dir, `{"title":"Spring","purpose":"","scope":{"notes":true,"saved":false,"tags":[],"seeds":[]}}`, "[]"), &v)
	if len(v.Graph.Nodes) != 2 || len(v.Graph.Edges) != 1 {
		t.Fatalf("a map of one note with a tag = %+v", v.Graph)
	}
	return dir, v.ID
}

func TestMapsListGetAndCreate(t *testing.T) {
	dir, bridgeMapID := mapLibrary(t)
	var list wire.MapList
	mustValue(t, MapsList(dir), &list)
	if len(list.Maps) != 1 || list.Maps[0].ID != bridgeMapID || list.Maps[0].Nodes != 2 {
		t.Fatalf("list = %+v", list)
	}
	var view wire.MapView
	mustValue(t, MapGet(dir, bridgeMapID), &view)
	if view.Title != "Spring" || view.Revision == "" {
		t.Fatalf("view = %+v", view)
	}
	var created wire.MapView
	mustValue(t, MapCreate(dir, `{"title":"Ideas","purpose":"Loose","scope":{"notes":false,"saved":true,"tags":["go"],"seeds":[]}}`, "[]"), &created)
	if created.Title != "Ideas" || created.Scope.Tags[0] != "go" || len(created.Graph.Nodes) != 0 {
		t.Fatalf("created = %+v", created)
	}
	var after wire.MapList
	mustValue(t, MapsList(dir), &after)
	if len(after.Maps) != 2 {
		t.Fatalf("after create, list has %d maps", len(after.Maps))
	}
}

func TestMapDeleteStaleAndCurrent(t *testing.T) {
	dir, bridgeMapID := mapLibrary(t)
	var view wire.MapView
	mustValue(t, MapGet(dir, bridgeMapID), &view)
	if r := MapDelete(dir, bridgeMapID, "old-revision"); r.Code != "stale" {
		t.Fatalf("stale delete: code = %q (%s), want stale", r.Code, r.Message)
	}
	if r := MapDelete(dir, bridgeMapID, view.Revision); r.Code != "" {
		t.Fatalf("delete: %s %s", r.Code, r.Message)
	}
	var list wire.MapList
	mustValue(t, MapsList(dir), &list)
	if len(list.Maps) != 0 {
		t.Fatal("the deleted map is still listed")
	}
}

func TestMapErrorsHaveCodes(t *testing.T) {
	dir, _ := mapLibrary(t)
	if r := MapGet(dir, "ffffffffffffffffffffffffffffffff"); r.Code != "notFound" {
		t.Fatalf("missing map: code = %q, want notFound", r.Code)
	}
	if r := MapCreate(dir, `{"title":`, "[]"); r.Code != "invalid" {
		t.Fatalf("bad JSON: code = %q, want invalid", r.Code)
	}
}

func TestMapSaveLayoutAndStaleRefusal(t *testing.T) {
	dir, bridgeMapID := mapLibrary(t)
	var view wire.MapView
	mustValue(t, MapGet(dir, bridgeMapID), &view)
	var saved wire.MapView
	mustValue(t, MapSaveLayout(dir, bridgeMapID, view.Revision,
		`{"positions":[{"key":"tag:go","x":4,"y":5}],"view":{"x":1,"y":2,"zoom":1.5}}`), &saved)
	if saved.Graph.View.Zoom != 1.5 || saved.Revision == view.Revision {
		t.Fatalf("saved layout: zoom %v, revision unchanged = %v", saved.Graph.View.Zoom, saved.Revision == view.Revision)
	}
	if r := MapSaveLayout(dir, bridgeMapID, view.Revision, `{"positions":[],"view":{}}`); r.Code != "stale" {
		t.Fatalf("stale layout: code = %q, want stale", r.Code)
	}
}

func TestMapRefreshAndUpdateScope(t *testing.T) {
	dir, bridgeMapID := mapLibrary(t)
	var view wire.MapView
	mustValue(t, MapRefresh(dir, bridgeMapID, "[]"), &view)
	if view.Title != "Spring" {
		t.Fatalf("refreshed view = %+v", view)
	}
	if r := MapUpdateScope(dir, bridgeMapID, "old-revision", `{"notes":true,"saved":false,"tags":[],"seeds":[]}`, "[]"); r.Code != "stale" {
		t.Fatalf("stale scope update: code = %q, want stale", r.Code)
	}
	var updated wire.MapView
	mustValue(t, MapUpdateScope(dir, bridgeMapID, view.Revision, `{"notes":false,"saved":true,"tags":[],"seeds":[]}`, "[]"), &updated)
	if !updated.Scope.Saved || updated.Scope.Notes || len(updated.Graph.Nodes) != 0 {
		t.Fatalf("scope = %+v", updated.Scope)
	}
}

func TestMapEditOverTheBridge(t *testing.T) {
	dir, bridgeMapID := mapLibrary(t)
	var view wire.MapView
	mustValue(t, MapGet(dir, bridgeMapID), &view)
	var edited wire.MapView
	mustValue(t, MapEdit(dir, bridgeMapID, view.Revision,
		`[{"name":"addNode","hasNode":true,"node":{"key":"plan:idea","type":"plan","title":"Idea"},"hasPlace":true,"x":3,"y":4}]`), &edited)
	placed := false
	for _, n := range edited.Graph.Nodes {
		placed = placed || n.Key == "plan:idea" && n.HasPosition && n.X == 3 && n.Y == 4
	}
	if !placed {
		t.Fatalf("the idea is not where it was put: %+v", edited.Graph.Nodes)
	}
	if edited.Revision == view.Revision || len(edited.Graph.Nodes) < 2 {
		t.Fatalf("edited = %+v", edited.Graph.Nodes)
	}
	if r := MapEdit(dir, bridgeMapID, view.Revision,
		`[{"name":"addNode","hasNode":true,"node":{"key":"","type":"plan","title":"Late"}}]`); r.Code != "stale" {
		t.Fatalf("stale edit: code = %q, want stale", r.Code)
	}
	if r := MapEdit(dir, bridgeMapID, edited.Revision,
		`[{"name":"removeEdge","hasEdge":true,"edge":{"from":"plan:a","to":"plan:b","kind":"link"}}]`); r.Code != "invalid" {
		t.Fatalf("invalid edit: code = %q (%s), want invalid", r.Code, r.Message)
	}
}

func TestMapRenderAndExport(t *testing.T) {
	dir, bridgeMapID := mapLibrary(t)
	var r wire.MapRenders
	mustValue(t, MapRender(dir, bridgeMapID), &r)
	if !strings.Contains(r.Svg, "<svg") || !strings.Contains(r.Mermaid, "flowchart") {
		t.Fatalf("renders: svg=%.40q mermaid=%.40q", r.Svg, r.Mermaid)
	}
	var first wire.MapExportResult
	mustValue(t, MapExport(dir, bridgeMapID), &first)
	if !first.Changed || len(first.Files) != 2 {
		t.Fatalf("first export = %+v", first)
	}
	var second wire.MapExportResult
	mustValue(t, MapExport(dir, bridgeMapID), &second)
	if second.Changed {
		t.Fatal("an export with nothing changed committed again")
	}
}

func TestAMapShowsTheEntriesOfASite(t *testing.T) {
	url := readSite(t, testgit.New(t), readFiles())
	clone := cloneFor(t, url)
	dir := t.TempDir()
	mustValue(t, LibraryCreate(dir), &wire.LibraryStatus{})
	site := func(dir string) string {
		return encode([]wire.MapSite{{ID: "S1", Name: "Blog", Dir: dir, Branch: "main", Prefix: "omasiv"}})
	}
	scope := `{"notes":false,"saved":false,"sites":[{"site":"S1","collections":["posts"]}],"tags":[],"seeds":[]}`
	var v wire.MapView
	mustValue(t, MapCreate(dir, `{"title":"Blog","purpose":"","scope":`+scope+`}`, site(clone)), &v)
	if len(v.Scope.Sites) != 1 || v.Scope.Sites[0].Site != "S1" || len(v.Scope.Sites[0].Collections) != 1 {
		t.Fatalf("scope = %+v", v.Scope)
	}
	hello := "entry:S1:" + helloPath
	has := func(v wire.MapView) bool {
		return slices.ContainsFunc(v.Graph.Nodes, func(n wire.MapGraphNode) bool {
			return n.Key == hello && n.Type == "entry" && n.Title != "" && !n.Missing
		})
	}
	if !has(v) {
		t.Fatalf("no entry %s in %+v", hello, v.Graph.Nodes)
	}
	// A device without the clone, and an app without the site, keep what was found.
	for _, sites := range []string{site(t.TempDir()), "[]"} {
		var kept wire.MapView
		mustValue(t, MapRefresh(dir, v.ID, sites), &kept)
		if !has(kept) || len(kept.Graph.Nodes) != len(v.Graph.Nodes) || len(kept.Diagnostics) != 1 {
			t.Fatalf("with %s: %d nodes, diagnostics %v", sites, len(kept.Graph.Nodes), kept.Diagnostics)
		}
		if r := MapUpdateScope(dir, v.ID, kept.Revision, scope, sites); r.Code != "invalid" {
			t.Fatalf("a scope with a site that cannot be read: code = %q", r.Code)
		}
	}
	mustValue(t, MapRefresh(dir, v.ID, site(clone)), &v)
	if len(v.Diagnostics) != 0 {
		t.Fatalf("diagnostics = %v", v.Diagnostics)
	}
	mustValue(t, MapUpdateScope(dir, v.ID, v.Revision, `{"notes":true,"saved":false,"sites":[],"tags":[],"seeds":[]}`, "[]"), &v)
	if len(v.Graph.Nodes) != 0 {
		t.Fatalf("after the site was taken off: %+v", v.Graph.Nodes)
	}
}
