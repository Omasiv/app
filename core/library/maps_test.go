package library

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/Omasiv/app/core/maps"
)

// edgesOf is the reason of each line, by its id.
func edgesOf(v maps.View) map[string]string {
	out := map[string]string{}
	for _, e := range v.Graph.Edges {
		out[e.ID()] = e.Reason
	}
	return out
}

func TestAMapIsDrawnFromNotesAndSavedLinks(t *testing.T) {
	_, r := newLibrary(t)
	ctx := context.Background()
	up := true
	srv := articleServer(t, &up)
	saved, err := SaveItem(ctx, http.DefaultClient, r, SaveInput{URL: srv.URL + "/article"}, t0)
	if err != nil {
		t.Fatal(err)
	}
	b, err := CreateNote(r, NoteCreate{Title: "B", Body: "Alone.\n"}, t0)
	if err != nil {
		t.Fatal(err)
	}
	a, err := CreateNote(r, NoteCreate{
		Title: "A", Tags: []string{"go"},
		Body: "[b](" + b.ID + ".md#top), " + srv.URL + "/article and <https://example.com/x>. `[code](" + b.ID + ".md)`\n",
	}, t0)
	if err != nil {
		t.Fatal(err)
	}
	v, err := CreateMap(ctx, r, maps.NewMap{Title: "All", Scope: maps.Scope{Library: maps.LibraryScope{Notes: true, Saved: true}}}, nil, t0)
	if err != nil {
		t.Fatal(err)
	}
	from := maps.NoteKey(a.ID)
	got := edgesOf(v)
	for _, id := range []string{
		from + "|" + maps.NoteKey(b.ID) + "|note-link",
		from + "|" + maps.SavedKey(saved.ID) + "|link",
		from + "|" + maps.URLKey("https://example.com/x") + "|link",
		from + "|" + maps.TagKey("go") + "|tag",
	} {
		if got[id] == "" {
			t.Errorf("no line %s with a reason in %v", id, got)
		}
	}
	if len(got) != 4 || len(v.Graph.Nodes) != 5 {
		t.Fatalf("%d lines and %d nodes, want 4 and 5", len(got), len(v.Graph.Nodes))
	}

	// A deleted note is missing until the map is refreshed, and the other notes stay.
	if err := DeleteNote(ctx, r, b.ID, b.Revision, t0); err != nil {
		t.Fatal(err)
	}
	if v, err = GetMap(ctx, r, v.ID); err != nil {
		t.Fatal(err)
	}
	for _, n := range v.Graph.Nodes {
		if want := n.Key == maps.NoteKey(b.ID); n.Missing != want {
			t.Errorf("%s missing = %v, want %v", n.Key, n.Missing, want)
		}
	}
	if v, err = RefreshMap(ctx, r, v.ID, nil, t0); err != nil || len(v.Graph.Nodes) != 4 {
		t.Fatalf("after a refresh: %d nodes, %v", len(v.Graph.Nodes), err)
	}
	before, err := Status(r)
	if err != nil {
		t.Fatal(err)
	}
	if err := DeleteMap(ctx, r, v.ID, v.Revision, t0); err != nil {
		t.Fatal(err)
	}
	if after, err := Status(r); err != nil || after >= before {
		t.Fatalf("changed files: %d, then %d after the map was deleted, %v", before, after, err)
	}
	if list, err := ListNotes(ctx, r); err != nil || len(list.Notes) != 1 {
		t.Fatalf("deleting a map changed the notes: %+v, %v", list, err)
	}
}

func TestTheSameMapEditedTwiceIsStale(t *testing.T) {
	_, r := newLibrary(t)
	ctx := context.Background()
	v, err := CreateMap(ctx, r, maps.NewMap{Title: "Ideas"}, nil, t0)
	if err != nil {
		t.Fatal(err)
	}
	add := []maps.Op{{Name: "addNode", Node: &maps.Node{Type: maps.Plan, Title: "Idea"}}}
	if _, err := EditMap(ctx, r, v.ID, v.Revision, add, t0); err != nil {
		t.Fatal(err)
	}
	if _, err := EditMap(ctx, r, v.ID, v.Revision, add, t0); !errors.Is(err, maps.ErrStale) {
		t.Fatalf("err = %v, want ErrStale", err)
	}
	if l, err := ListMaps(ctx, r); err != nil || len(l.Maps) != 1 || l.Maps[0].Nodes != 1 {
		t.Fatalf("list = %+v, %v", l, err)
	}
}
