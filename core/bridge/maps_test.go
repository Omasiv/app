package bridge

import (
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
	if created.Title != "Ideas" || created.Scope.Tags[0] != "go" || len(created.Nodes) != 0 {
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
