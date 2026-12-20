package maps

import (
	"fmt"
	"reflect"
	"sort"
	"testing"
)

func testScope(sites ...string) Scope {
	s := Scope{Library: LibraryScope{Notes: true, Saved: true}}
	for _, id := range sites {
		s.Sites = append(s.Sites, SiteScope{SiteID: id})
	}
	return s
}

func nodeByKey(d Discovered, key string) (Node, bool) {
	for _, n := range d.Nodes {
		if n.Key == key {
			return n, true
		}
	}
	return Node{}, false
}

func edgeBetween(d Discovered, from, to string, kind EdgeKind) (Edge, bool) {
	for _, e := range d.Edges {
		if e.From == from && e.To == to && e.Kind == kind {
			return e, true
		}
	}
	return Edge{}, false
}

func nodeKeys(d Discovered) []string {
	out := make([]string, 0, len(d.Nodes))
	for _, n := range d.Nodes {
		out = append(out, n.Key)
	}
	sort.Strings(out)
	return out
}

func reversedStrings(ss []string) []string {
	out := make([]string, 0, len(ss))
	for i := len(ss) - 1; i >= 0; i-- {
		out = append(out, ss[i])
	}
	return out
}

// reverseInputs returns the same inputs in reverse order, with every list
// inside each item reversed too.
func reverseInputs(in Inputs) Inputs {
	var out Inputs
	for i := len(in.Entries) - 1; i >= 0; i-- {
		e := in.Entries[i]
		e.Tags = reversedStrings(e.Tags)
		e.Links = reversedStrings(e.Links)
		e.External = reversedStrings(e.External)
		e.Relations = reversedStrings(e.Relations)
		out.Entries = append(out.Entries, e)
	}
	for i := len(in.Notes) - 1; i >= 0; i-- {
		n := in.Notes[i]
		n.Tags = reversedStrings(n.Tags)
		n.Links = reversedStrings(n.Links)
		n.URLs = reversedStrings(n.URLs)
		out.Notes = append(out.Notes, n)
	}
	for i := len(in.Saved) - 1; i >= 0; i-- {
		s := in.Saved[i]
		s.Tags = reversedStrings(s.Tags)
		out.Saved = append(out.Saved, s)
	}
	return out
}

func TestDiscoverEntryLinkEdge(t *testing.T) {
	in := Inputs{Entries: []EntryInput{
		{
			SiteID:     "blog",
			Path:       "posts/a.md",
			Title:      "A",
			Collection: "posts",
			Links:      []string{"posts/b.md"},
		},
		{SiteID: "blog", Path: "posts/b.md", Title: "B", Collection: "posts"},
	}}
	d := Discover(testScope("blog"), in)
	if d.Version != SupportedVersion {
		t.Fatalf("Version = %d, want %d", d.Version, SupportedVersion)
	}
	e, ok := edgeBetween(
		d,
		EntryKey("blog", "posts/a.md"),
		EntryKey("blog", "posts/b.md"),
		KindLink,
	)
	if !ok {
		t.Fatalf("no link edge in %+v", d.Edges)
	}
	if e.Reason == "" {
		t.Fatal("link edge has an empty reason")
	}
}

func TestDiscoverCrossSiteLink(t *testing.T) {
	in := Inputs{Entries: []EntryInput{
		{
			SiteID:     "blog",
			Path:       "posts/a.md",
			Title:      "A",
			Collection: "posts",
			Links:      []string{"entry:docs:guides/g.md"},
		},
		{SiteID: "docs", Path: "guides/g.md", Title: "G", Collection: "guides"},
	}}
	from := EntryKey("blog", "posts/a.md")
	to := EntryKey("docs", "guides/g.md")
	cases := []struct {
		name     string
		scope    Scope
		wantEdge bool
		wantNode bool
	}{
		{"both sites in scope", testScope("blog", "docs"), true, true},
		{"only the citing site in scope", testScope("blog"), false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := Discover(c.scope, in)
			_, gotEdge := edgeBetween(d, from, to, KindLink)
			if gotEdge != c.wantEdge {
				t.Fatalf("link edge present = %v, want %v", gotEdge, c.wantEdge)
			}
			_, gotNode := nodeByKey(d, to)
			if gotNode != c.wantNode {
				t.Fatalf("target node present = %v, want %v", gotNode, c.wantNode)
			}
		})
	}
}

func TestDiscoverExternalURLOnlyWhenCited(t *testing.T) {
	const raw = "https://example.com/x/"
	const urlKey = "url:https://example.com/x"
	cases := []struct {
		name    string
		in      Inputs
		scope   Scope
		wantURL bool
	}{
		{
			name: "cited by an in-scope entry",
			in: Inputs{
				Entries: []EntryInput{{SiteID: "blog", Path: "a.md", External: []string{raw}}},
			},
			scope:   testScope("blog"),
			wantURL: true,
		},
		{
			name:    "not cited by anything",
			in:      Inputs{Entries: []EntryInput{{SiteID: "blog", Path: "a.md"}}},
			scope:   testScope("blog"),
			wantURL: false,
		},
		{
			name: "cited only by an out-of-scope entry",
			in: Inputs{
				Entries: []EntryInput{{SiteID: "docs", Path: "a.md", External: []string{raw}}},
			},
			scope:   testScope("blog"),
			wantURL: false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := Discover(c.scope, c.in)
			_, got := nodeByKey(d, urlKey)
			if got != c.wantURL {
				t.Fatalf("url node present = %v, want %v (nodes %v)", got, c.wantURL, nodeKeys(d))
			}
			if c.wantURL {
				e, ok := edgeBetween(d, EntryKey("blog", "a.md"), urlKey, KindLink)
				if !ok || e.Reason == "" {
					t.Fatalf("want link edge to url node with a reason, got %+v", d.Edges)
				}
			}
		})
	}
}

func TestDiscoverSavedMatchesURL(t *testing.T) {
	in := Inputs{
		Entries: []EntryInput{
			{SiteID: "blog", Path: "a.md", External: []string{"https://Example.com/post/"}},
		},
		Saved: []SavedInput{{ID: "s1", Title: "Post", URL: "https://example.com/post"}},
	}
	d := Discover(testScope("blog"), in)
	from := EntryKey("blog", "a.md")
	e, ok := edgeBetween(d, from, SavedKey("s1"), KindLink)
	if !ok {
		t.Fatalf("no link edge to saved item in %+v", d.Edges)
	}
	if e.Reason == "" {
		t.Fatal("saved match edge has an empty reason")
	}
	for _, n := range d.Nodes {
		if n.Type == URL {
			t.Fatalf("unexpected url node %q when a saved item matches", n.Key)
		}
	}
}

func TestDiscoverNoteLink(t *testing.T) {
	in := Inputs{Notes: []NoteInput{
		{ID: "n1", Title: "One", Links: []string{"n2"}},
		{ID: "n2", Title: "Two"},
	}}
	d := Discover(testScope(), in)
	e, ok := edgeBetween(d, NoteKey("n1"), NoteKey("n2"), KindNoteLink)
	if !ok {
		t.Fatalf("no note-link edge in %+v", d.Edges)
	}
	if e.Reason == "" {
		t.Fatal("note-link edge has an empty reason")
	}
}

func TestDiscoverRelation(t *testing.T) {
	in := Inputs{Entries: []EntryInput{
		{SiteID: "blog", Path: "a.md", Relations: []string{"b.md"}},
		{SiteID: "blog", Path: "b.md"},
	}}
	d := Discover(testScope("blog"), in)
	e, ok := edgeBetween(d, EntryKey("blog", "a.md"), EntryKey("blog", "b.md"), KindRelation)
	if !ok {
		t.Fatalf("no relation edge in %+v", d.Edges)
	}
	if e.Reason == "" {
		t.Fatal("relation edge has an empty reason")
	}
}

func TestDiscoverTagNodesNotPairwise(t *testing.T) {
	in := Inputs{Entries: []EntryInput{
		{SiteID: "blog", Path: "a.md", Tags: []string{"Go"}},
		{SiteID: "blog", Path: "b.md", Tags: []string{"go"}},
		{SiteID: "blog", Path: "c.md", Tags: []string{"GO"}},
	}}
	d := Discover(testScope("blog"), in)
	if got := nodeKeys(d); !reflect.DeepEqual(got, []string{
		EntryKey("blog", "a.md"), EntryKey("blog", "b.md"), EntryKey("blog", "c.md"), TagKey("go"),
	}) {
		t.Fatalf("node keys = %v", got)
	}
	tag, ok := nodeByKey(d, TagKey("go"))
	if !ok || tag.Type != Tag || tag.Title != "go" {
		t.Fatalf("tag node = %+v, want one tag:go node titled go", tag)
	}
	if len(d.Edges) != 3 {
		t.Fatalf("got %d edges, want 3 tag edges: %+v", len(d.Edges), d.Edges)
	}
	for _, e := range d.Edges {
		if e.Kind != KindTag || e.To != TagKey("go") || e.Reason == "" {
			t.Fatalf("edge %+v is not a tag edge to tag:go with a reason", e)
		}
	}
}

func TestDiscoverScopeFiltersSitesAndCollections(t *testing.T) {
	in := Inputs{
		Entries: []EntryInput{
			{SiteID: "blog", Path: "posts/a.md", Collection: "posts"},
			{SiteID: "blog", Path: "drafts/b.md", Collection: "drafts"},
			{SiteID: "docs", Path: "guides/c.md", Collection: "guides"},
		},
		Notes: []NoteInput{{ID: "n1", Title: "Note"}},
		Saved: []SavedInput{{ID: "s1", Title: "Saved"}},
	}
	a := EntryKey("blog", "posts/a.md")
	b := EntryKey("blog", "drafts/b.md")
	c := EntryKey("docs", "guides/c.md")
	cases := []struct {
		name  string
		scope Scope
		want  []string
	}{
		{
			name: "one collection of one site, library on",
			scope: Scope{
				Sites:   []SiteScope{{SiteID: "blog", Collections: []string{"posts"}}},
				Library: LibraryScope{Notes: true, Saved: true},
			},
			want: []string{a, NoteKey("n1"), SavedKey("s1")},
		},
		{
			name: "whole sites, library off",
			scope: Scope{
				Sites: []SiteScope{{SiteID: "blog"}, {SiteID: "docs"}},
			},
			want: []string{a, b, c},
		},
		{
			name:  "no sites and library on",
			scope: Scope{Library: LibraryScope{Notes: true, Saved: true}},
			want:  []string{NoteKey("n1"), SavedKey("s1")},
		},
		{
			name:  "nothing in scope",
			scope: Scope{},
			want:  []string{},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := Discover(c.scope, in)
			want := append([]string{}, c.want...)
			sort.Strings(want)
			if got := nodeKeys(d); !reflect.DeepEqual(got, want) {
				t.Fatalf("node keys = %v, want %v", got, want)
			}
		})
	}
}

func TestDiscoverTagFilter(t *testing.T) {
	in := Inputs{
		Entries: []EntryInput{
			{SiteID: "blog", Path: "a.md", Tags: []string{"Go"}, Links: []string{"b.md"}},
			{SiteID: "blog", Path: "b.md", Tags: []string{"rust"}},
		},
		Notes: []NoteInput{{ID: "n1", Tags: []string{"go"}}},
		Saved: []SavedInput{{ID: "s1", Tags: []string{"rust"}}},
	}
	cases := []struct {
		name string
		tags []string
		want []string
	}{
		{
			name: "filter on, case-insensitive",
			tags: []string{"GO"},
			want: []string{EntryKey("blog", "a.md"), NoteKey("n1"), TagKey("go")},
		},
		{
			name: "no tag filter",
			tags: nil,
			want: []string{
				EntryKey("blog", "a.md"), EntryKey("blog", "b.md"), NoteKey("n1"), SavedKey("s1"),
				TagKey("go"), TagKey("rust"),
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			scope := testScope("blog")
			scope.Tags = c.tags
			d := Discover(scope, in)
			want := append([]string(nil), c.want...)
			sort.Strings(want)
			if got := nodeKeys(d); !reflect.DeepEqual(got, want) {
				t.Fatalf("node keys = %v, want %v", got, want)
			}
		})
	}

	scope := testScope("blog")
	scope.Tags = []string{"go"}
	d := Discover(scope, in)
	if _, ok := edgeBetween(d, EntryKey("blog", "a.md"), EntryKey("blog", "b.md"), KindLink); ok {
		t.Fatal("link edge to an entry filtered out by tags must be dropped")
	}
}

func TestDiscoverSeeds(t *testing.T) {
	in := Inputs{Entries: []EntryInput{
		{SiteID: "blog", Path: "a.md", Tags: []string{"go"}, Links: []string{"b.md"}},
		{SiteID: "blog", Path: "b.md", Tags: []string{"rust"}},
	}}
	scope := testScope("blog")
	scope.Tags = []string{"go"}
	scope.Seeds = []string{EntryKey("blog", "b.md"), EntryKey("blog", "missing.md")}
	d := Discover(scope, in)
	if _, ok := nodeByKey(d, EntryKey("blog", "b.md")); !ok {
		t.Fatalf("seed excluded by the tag filter is missing: %v", nodeKeys(d))
	}
	if _, ok := edgeBetween(d, EntryKey("blog", "a.md"), EntryKey("blog", "b.md"), KindLink); !ok {
		t.Fatal("link from a tag-matching entry to a seed should be kept")
	}
	if _, ok := nodeByKey(d, EntryKey("blog", "missing.md")); ok {
		t.Fatal("a seed absent from the inputs must not create a node")
	}
}

func TestDiscoverCapsNodes(t *testing.T) {
	var in Inputs
	for i := 0; i < 600; i++ {
		in.Notes = append(in.Notes, NoteInput{ID: fmt.Sprintf("n%03d", i), Title: "Note"})
	}
	in.Notes[0].Links = []string{"n599", "n001"}
	scope := Scope{Library: LibraryScope{Notes: true}}

	first := Discover(scope, in)
	second := Discover(scope, in)
	if !reflect.DeepEqual(first, second) {
		t.Fatal("capped discovery differs between runs")
	}
	if len(first.Nodes) != MaxNodes {
		t.Fatalf("got %d nodes, want %d", len(first.Nodes), MaxNodes)
	}
	if !first.Truncated {
		t.Fatal("Truncated = false for 600 nodes")
	}
	if first.Nodes[0].Key != NoteKey("n000") || first.Nodes[MaxNodes-1].Key != NoteKey("n499") {
		t.Fatalf("kept nodes are not the first %d in key order: %s .. %s",
			MaxNodes, first.Nodes[0].Key, first.Nodes[MaxNodes-1].Key)
	}
	if len(first.Edges) != 1 {
		t.Fatalf("got edges %+v, want only the edge to n001", first.Edges)
	}
	if _, ok := edgeBetween(first, NoteKey("n000"), NoteKey("n001"), KindNoteLink); !ok {
		t.Fatalf("edge to a kept node was dropped: %+v", first.Edges)
	}

	exact := Discover(scope, Inputs{Notes: in.Notes[:MaxNodes]})
	if len(exact.Nodes) != MaxNodes || exact.Truncated {
		t.Fatalf(
			"exactly %d nodes: got %d nodes, Truncated=%v",
			MaxNodes,
			len(exact.Nodes),
			exact.Truncated,
		)
	}
}

func TestDiscoverOrderIndependent(t *testing.T) {
	scope := testScope("blog")
	scope.Tags = []string{"go"}
	in := Inputs{
		Entries: []EntryInput{
			{
				SiteID:   "blog",
				Path:     "a.md",
				Title:    "A",
				Tags:     []string{"Go", "rust"},
				Links:    []string{"b.md", "c.md"},
				External: []string{"https://example.com/x"},
			},
			{
				SiteID:    "blog",
				Path:      "b.md",
				Title:     "B",
				Tags:      []string{"go"},
				Relations: []string{"a.md"},
			},
			{SiteID: "blog", Path: "c.md", Title: "C", Tags: []string{"go"}},
		},
		Notes: []NoteInput{
			{ID: "n1", Title: "N", Tags: []string{"go"}, Links: []string{"n2"}},
			{ID: "n2", Title: "M", Tags: []string{"go"}},
		},
		Saved: []SavedInput{
			{ID: "s1", Title: "S", URL: "https://example.com/x", Tags: []string{"go"}},
		},
	}
	want := Discover(scope, in)
	got := Discover(scope, reverseInputs(in))
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("output depends on input order:\n%+v\n---\n%+v", want, got)
	}
	for _, e := range want.Edges {
		if e.Reason == "" {
			t.Fatalf("edge %+v has an empty reason", e)
		}
	}
}

func TestDiscoverDigestStable(t *testing.T) {
	in := Inputs{
		Entries: []EntryInput{
			{
				SiteID: "blog",
				Path:   "a.md",
				Tags:   []string{"go", "rust"},
				Links:  []string{"b.md", "c.md"},
			},
			{SiteID: "blog", Path: "b.md", Tags: []string{"go"}},
			{SiteID: "blog", Path: "c.md"},
		},
		Notes: []NoteInput{{ID: "n1", Tags: []string{"go"}}},
	}
	scope := testScope("blog")
	base := Discover(scope, in)
	if base.InputDigest == "" {
		t.Fatal("InputDigest is empty")
	}
	if got := Discover(scope, reverseInputs(in)).InputDigest; got != base.InputDigest {
		t.Fatalf("shuffled inputs digest %q, want %q", got, base.InputDigest)
	}

	changed := reverseInputs(in)
	changed.Entries[0].Tags = []string{"go", "zig"}
	if got := Discover(scope, changed).InputDigest; got == base.InputDigest {
		t.Fatal("changing one tag did not change InputDigest")
	}
}

func TestDiscoverDigestScope(t *testing.T) {
	scope := Scope{Sites: []SiteScope{{SiteID: "blog", Collections: []string{"posts"}}}}
	newBase := func() Inputs {
		return Inputs{
			Entries: []EntryInput{
				{SiteID: "blog", Path: "posts/a.md", Collection: "posts", Tags: []string{"go"}},
				{SiteID: "blog", Path: "drafts/b.md", Collection: "drafts", Tags: []string{"go"}},
				{SiteID: "docs", Path: "guides/c.md", Collection: "guides", Tags: []string{"go"}},
			},
			Notes: []NoteInput{{ID: "n1", Title: "N", Tags: []string{"go"}}},
		}
	}
	want := Discover(scope, newBase()).InputDigest
	cases := []struct {
		name   string
		mutate func(*Inputs)
		same   bool
	}{
		{
			"entry in an unscoped collection changed",
			func(in *Inputs) { in.Entries[1].Tags = []string{"rust"} },
			true,
		},
		{
			"entry in an unscoped site changed",
			func(in *Inputs) { in.Entries[2].Title = "Changed" },
			true,
		},
		{
			"note changed while Library notes are off",
			func(in *Inputs) { in.Notes[0].Tags = []string{"rust"} },
			true,
		},
		{
			"entry in scope changed",
			func(in *Inputs) { in.Entries[0].Tags = []string{"rust"} },
			false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := newBase()
			c.mutate(&in)
			got := Discover(scope, in).InputDigest
			if (got == want) != c.same {
				t.Fatalf("digest unchanged = %v, want %v", got == want, c.same)
			}
		})
	}
}

func TestDiscoverSeedSurvivesCap(t *testing.T) {
	var in Inputs
	for i := 0; i < 600; i++ {
		in.Notes = append(in.Notes, NoteInput{ID: fmt.Sprintf("n%03d", i), Title: "Note"})
	}
	scope := Scope{Library: LibraryScope{Notes: true}, Seeds: []string{NoteKey("n599")}}

	first := Discover(scope, in)
	if !reflect.DeepEqual(first, Discover(scope, reverseInputs(in))) {
		t.Fatal("capped seeded discovery depends on input order")
	}
	if !reflect.DeepEqual(first, Discover(scope, in)) {
		t.Fatal("capped seeded discovery differs between runs")
	}
	if len(first.Nodes) != MaxNodes || !first.Truncated {
		t.Fatalf(
			"got %d nodes, Truncated=%v; want %d and true",
			len(first.Nodes),
			first.Truncated,
			MaxNodes,
		)
	}
	if _, ok := nodeByKey(first, NoteKey("n599")); !ok {
		t.Fatal("seed whose key sorts last was dropped at the cap")
	}
	if _, ok := nodeByKey(first, NoteKey("n498")); !ok {
		t.Fatal("room left after the seed was not filled in key order")
	}
	if _, ok := nodeByKey(first, NoteKey("n499")); ok {
		t.Fatal("n499 kept although the seed took one of the 500 places")
	}
	for i := 1; i < len(first.Nodes); i++ {
		if first.Nodes[i-1].Key >= first.Nodes[i].Key {
			t.Fatalf("nodes not sorted at %d: %s, %s", i, first.Nodes[i-1].Key, first.Nodes[i].Key)
		}
	}
}

func TestDiscoverDuplicateTagOnItem(t *testing.T) {
	in := Inputs{Entries: []EntryInput{{SiteID: "blog", Path: "a.md", Tags: []string{"Go", "go"}}}}
	d := Discover(testScope("blog"), in)
	if got := nodeKeys(d); !reflect.DeepEqual(
		got,
		[]string{EntryKey("blog", "a.md"), TagKey("go")},
	) {
		t.Fatalf("node keys = %v", got)
	}
	if len(d.Edges) != 1 || d.Edges[0].Kind != KindTag || d.Edges[0].To != TagKey("go") {
		t.Fatalf("edges = %+v, want one tag edge to tag:go", d.Edges)
	}
}

func TestDiscoverEmptyInputs(t *testing.T) {
	d := Discover(Scope{}, Inputs{})
	if d.Version != SupportedVersion {
		t.Fatalf("Version = %d, want %d", d.Version, SupportedVersion)
	}
	if d.Nodes == nil || len(d.Nodes) != 0 {
		t.Fatalf("Nodes = %#v, want empty non-nil", d.Nodes)
	}
	if d.Edges == nil || len(d.Edges) != 0 {
		t.Fatalf("Edges = %#v, want empty non-nil", d.Edges)
	}
	if d.Truncated {
		t.Fatal("Truncated = true for empty inputs")
	}
	if _, err := EncodeDiscovered(d); err != nil {
		t.Fatalf("empty discovery does not encode: %v", err)
	}
}
