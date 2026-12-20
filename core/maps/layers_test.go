package maps

import (
	"context"
	"errors"
	"math"
	"testing"
)

// noteNodeOf is the drawn node of the first note of the view, by its key.
func noteNodeOf(t *testing.T, v View) GraphNode {
	t.Helper()
	for _, n := range v.Graph.Nodes {
		if n.Type == Note {
			return n
		}
	}
	t.Fatalf("no note node in %+v", v.Graph.Nodes)
	return GraphNode{}
}

func TestCreateDiscoversTheLibrary(t *testing.T) {
	ctx := context.Background()
	s := newStore(nil)
	view, err := Create(ctx, s, NewMap{Title: "Posts", Scope: postScope}, storeAt)
	if err != nil {
		t.Fatal(err)
	}
	e := noteNodeOf(t, view)
	if e.Title != "Hello" || e.Missing || e.Manual {
		t.Fatalf("note node = %+v, want the live title, not missing, not the author's", e)
	}
	foundTag := false
	for _, n := range view.Graph.Nodes {
		if n.Key == TagKey("go") && n.Type == Tag {
			foundTag = true
		}
	}
	if !foundTag {
		t.Fatalf("the tag of the entry is not drawn: %+v", view.Graph.Nodes)
	}
	again, err := Get(ctx, s, view.ID)
	if err != nil || len(again.Graph.Nodes) != len(view.Graph.Nodes) {
		t.Fatalf("get after create = %d nodes, %v", len(again.Graph.Nodes), err)
	}
}

func TestRefreshWithNothingNewMakesNoCommit(t *testing.T) {
	ctx := context.Background()
	s := newStore(nil)
	view, err := Create(ctx, s, NewMap{Title: "Posts", Scope: postScope}, storeAt)
	if err != nil {
		t.Fatal(err)
	}
	before := s.commits
	if _, err := Refresh(ctx, s, view.ID); err != nil {
		t.Fatal(err)
	}
	if after := s.commits; after != before {
		t.Fatalf("a refresh with nothing new moved the branch: %d -> %d", before, after)
	}
}

func TestSaveLayoutMergesPositionsAndKeepsOthers(t *testing.T) {
	ctx := context.Background()
	s := newStore(nil)
	view, err := Create(ctx, s, NewMap{Title: "Posts", Scope: postScope}, storeAt)
	if err != nil {
		t.Fatal(err)
	}
	entry := noteNodeOf(t, view)
	first, err := SaveLayout(ctx, s, view.ID, view.Revision,
		CanvasLayout{Positions: map[string]Position{entry.Key: {X: 10, Y: 20}}, View: CanvasView{Zoom: 1.5}})
	if err != nil {
		t.Fatal(err)
	}
	if n := noteNodeOf(t, first); n.X == nil || *n.X != 10 || *n.Y != 20 {
		t.Fatalf("saved position = %+v", n)
	}
	// A second save that names only a tag keeps the entry's position.
	second, err := SaveLayout(ctx, s, view.ID, first.Revision,
		CanvasLayout{Positions: map[string]Position{TagKey("go"): {X: 1, Y: 2}}, View: CanvasView{Zoom: 1.5}})
	if err != nil {
		t.Fatal(err)
	}
	if n := noteNodeOf(t, second); n.X == nil || *n.X != 10 {
		t.Fatalf("the entry's position was lost by a save that did not name it: %+v", n)
	}
}

func TestSaveLayoutRefusesStaleAndNonFiniteValues(t *testing.T) {
	ctx := context.Background()
	s := newStore(nil)
	view, err := Create(ctx, s, NewMap{Title: "Posts", Scope: postScope}, storeAt)
	if err != nil {
		t.Fatal(err)
	}
	_, err = SaveLayout(ctx, s, view.ID, "old-revision", CanvasLayout{})
	if !errors.Is(err, ErrStale) {
		t.Fatalf("stale save: err = %v, want ErrStale", err)
	}
	_, err = SaveLayout(ctx, s, view.ID, view.Revision,
		CanvasLayout{View: CanvasView{Zoom: math.NaN()}})
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("non-finite save: err = %v, want ErrInvalid", err)
	}
}

func TestUpdateScopeRediscoversAndRefusesStale(t *testing.T) {
	ctx := context.Background()
	s := newStore(nil)
	view, err := Create(ctx, s, NewMap{Title: "Posts", Scope: postScope}, storeAt)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := UpdateScope(ctx, s, view.ID, "old-revision", Scope{}, storeAt); !errors.Is(err, ErrStale) {
		t.Fatalf("stale scope update: err = %v, want ErrStale", err)
	}
	updated, err := UpdateScope(ctx, s, view.ID, view.Revision, Scope{Library: LibraryScope{Saved: true}}, storeAt)
	if err != nil {
		t.Fatal(err)
	}
	if !updated.Scope.Library.Saved || updated.Scope.Library.Notes {
		t.Fatalf("scope = %+v", updated.Scope)
	}
	for _, n := range updated.Graph.Nodes {
		if n.Type == Note && !n.Missing {
			t.Fatalf("an entry outside the new scope is still drawn: %+v", n)
		}
	}
}

func TestRefreshCommitsWhenDiscoveryChanged(t *testing.T) {
	ctx := context.Background()
	const id = "11111111111111111111111111111111"
	mapYML := "version: 1\nid: " + id + "\ntitle: Seeded\ncreated: 2026-11-27T10:30:00Z\nupdated: 2026-11-27T10:30:00Z\n" +
		"scope:\n  library: {notes: true, saved: false}\n  tags: []\n  seeds: []\nnodes: []\nedges: []\nexclusions: []\ndismissed: []\nannotations: {}\n"
	s := newStore(map[string][]byte{"maps/" + id + "/map.yml": []byte(mapYML)})
	before := s.commits
	view, err := Refresh(ctx, s, id)
	if err != nil {
		t.Fatal(err)
	}
	if after := s.commits; after == before {
		t.Fatal("a refresh that found new discovery made no commit")
	}
	noteNodeOf(t, view)
}
