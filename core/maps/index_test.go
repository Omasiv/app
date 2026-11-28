package maps

import (
	"strings"
	"testing"
)

func TestRenderIndexIsDeterministicAndLinksNotes(t *testing.T) {
	m := MapFile{
		Version: SupportedVersion,
		ID:      "0123456789abcdef0123456789abcdef",
		Title:   "Spring series",
		Purpose: "Plan the spring posts.",
		Scope: Scope{
			Sites: []SiteScope{
				{SiteID: "blog", Collections: []string{"posts", "notes"}},
				{SiteID: "docs"},
			},
			Library: LibraryScope{Notes: true, Saved: true},
			Tags:    []string{"go", "rust"},
		},
	}
	g := Graph{Nodes: []GraphNode{
		{Node: Node{Key: "note:bbbb", Type: Note, Title: "Second [draft]"}},
		{Node: Node{Key: "entry:blog:/a", Type: Entry, Title: "An entry"}},
		{Node: Node{Key: "note:aaaa", Type: Note, Title: "First"}},
	}}

	first := RenderIndex(m, g)
	second := RenderIndex(m, g)
	if string(first) != string(second) {
		t.Fatal("RenderIndex is not deterministic")
	}
	out := string(first)
	for _, want := range []string{
		"# Spring series\n",
		"Plan the spring posts.",
		"site blog (collections posts, notes); site docs (all collections); library notes and saved items; tags go, rust.",
		"library notes and saved items",
		"tags go, rust",
		"- [First](../../notes/aaaa.md)\n- [Second \\[draft\\]](../../notes/bbbb.md)\n",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("index missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "An entry") {
		t.Fatalf("index lists a non-note node:\n%s", out)
	}
}

func TestRenderIndexEmptyMap(t *testing.T) {
	out := string(RenderIndex(MapFile{ID: "0123456789abcdef0123456789abcdef"}, Graph{}))
	if !strings.HasPrefix(out, "# Untitled map\n") {
		t.Fatalf("empty title: %q", out)
	}
	if !strings.Contains(out, "draws from nothing") ||
		!strings.Contains(out, "No notes on this map yet.") {
		t.Fatalf("empty map: %q", out)
	}
}
