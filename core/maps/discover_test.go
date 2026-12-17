package maps

import (
	"fmt"
	"reflect"
	"sort"
	"testing"
)

// scopeOf is a scope over the given collections (none means every collection).
func scopeOf(collections ...string) Scope {
	return Scope{Collections: append([]string{}, collections...)}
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

// reverseInputs returns the same entries in reverse order, with every list inside each entry reversed too.
func reverseInputs(in Inputs) Inputs {
	var out Inputs
	for i := len(in.Entries) - 1; i >= 0; i-- {
		e := in.Entries[i]
		e.Tags = reverseStrings(e.Tags)
		e.Links = reverseStrings(e.Links)
		e.External = reverseStrings(e.External)
		e.Relations = reverseStrings(e.Relations)
		out.Entries = append(out.Entries, e)
	}
	return out
}

func reverseStrings(ss []string) []string {
	out := make([]string, 0, len(ss))
	for i := len(ss) - 1; i >= 0; i-- {
		out = append(out, ss[i])
	}
	return out
}

func TestDiscoverEntryLinkEdge(t *testing.T) {
	in := Inputs{Entries: []EntryInput{
		{Path: "posts/a.md", Title: "A", Collection: "posts", Links: []string{"posts/b.md"}},
		{Path: "posts/b.md", Title: "B", Collection: "posts"},
	}}
	d := Discover(scopeOf(), in)
	e, ok := edgeBetween(d, EntryKey("posts/a.md"), EntryKey("posts/b.md"), KindLink)
	if !ok || e.Reason != "links to this entry" {
		t.Fatalf("link edge = %+v, %v", e, ok)
	}
}

func TestDiscoverRelation(t *testing.T) {
	in := Inputs{Entries: []EntryInput{
		{Path: "posts/a.md", Title: "A", Collection: "posts", Relations: []string{"entry:authors/x.md"}},
		{Path: "authors/x.md", Title: "X", Collection: "authors"},
	}}
	d := Discover(scopeOf(), in)
	if _, ok := edgeBetween(d, EntryKey("posts/a.md"), EntryKey("authors/x.md"), KindRelation); !ok {
		t.Fatalf("no relation edge in %+v", d.Edges)
	}
}

func TestDiscoverExternalURLOnlyWhenCited(t *testing.T) {
	in := Inputs{Entries: []EntryInput{
		{Path: "posts/a.md", Title: "A", Collection: "posts", External: []string{"https://Example.com/x/"}},
	}}
	d := Discover(scopeOf(), in)
	key := URLKey("https://Example.com/x/")
	if n, ok := nodeByKey(d, key); !ok || n.Type != URL {
		t.Fatalf("url node = %+v, %v", n, ok)
	}
	if _, ok := edgeBetween(d, EntryKey("posts/a.md"), key, KindLink); !ok {
		t.Fatal("no edge to the cited URL")
	}
}

func TestDiscoverTagNodesNotPairwise(t *testing.T) {
	in := Inputs{Entries: []EntryInput{
		{Path: "a.md", Collection: "posts", Tags: []string{"Go"}},
		{Path: "b.md", Collection: "posts", Tags: []string{"go"}},
	}}
	d := Discover(scopeOf(), in)
	if n, ok := nodeByKey(d, TagKey("go")); !ok || n.Type != Tag {
		t.Fatalf("tag node = %+v, %v", n, ok)
	}
	for _, e := range d.Edges {
		if e.Kind == KindTag && (e.To != TagKey("go")) {
			t.Fatalf("tag edge does not go to the shared tag node: %+v", e)
		}
	}
	if len(d.Edges) != 2 {
		t.Fatalf("edges = %d, want 2 (one per entry to the shared tag)", len(d.Edges))
	}
}

func TestDiscoverScopeFiltersCollections(t *testing.T) {
	in := Inputs{Entries: []EntryInput{
		{Path: "posts/a.md", Collection: "posts"},
		{Path: "drafts/b.md", Collection: "drafts"},
	}}
	a, b := EntryKey("posts/a.md"), EntryKey("drafts/b.md")
	cases := []struct {
		name  string
		scope Scope
		want  []string
	}{
		{"one collection", scopeOf("posts"), []string{a}},
		{"every collection when none is named", scopeOf(), []string{a, b}},
		{"a collection with no entries", scopeOf("guides"), []string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			want := append([]string{}, c.want...)
			sort.Strings(want)
			if got := nodeKeys(Discover(c.scope, in)); !reflect.DeepEqual(got, want) {
				t.Fatalf("node keys = %v, want %v", got, want)
			}
		})
	}
}

func TestDiscoverTagFilter(t *testing.T) {
	in := Inputs{Entries: []EntryInput{
		{Path: "a.md", Collection: "posts", Tags: []string{"go"}},
		{Path: "b.md", Collection: "posts", Tags: []string{"rust"}},
	}}
	scope := Scope{Tags: []string{" GO "}}
	d := Discover(scope, in)
	if _, ok := nodeByKey(d, EntryKey("a.md")); !ok {
		t.Fatal("the tagged entry is missing")
	}
	if _, ok := nodeByKey(d, EntryKey("b.md")); ok {
		t.Fatal("an entry without the wanted tag was drawn")
	}
}

func TestDiscoverSeedsBypassTheTagFilter(t *testing.T) {
	in := Inputs{Entries: []EntryInput{
		{Path: "a.md", Collection: "posts", Tags: []string{"rust"}},
	}}
	scope := Scope{Tags: []string{"go"}, Seeds: []string{EntryKey("a.md")}}
	if _, ok := nodeByKey(Discover(scope, in), EntryKey("a.md")); !ok {
		t.Fatal("a seed was dropped by the tag filter")
	}
}

func TestDiscoverCapsNodesAndKeepsSeeds(t *testing.T) {
	var in Inputs
	for i := 0; i < MaxNodes+20; i++ {
		in.Entries = append(in.Entries, EntryInput{Path: fmt.Sprintf("p%03d.md", i), Collection: "posts"})
	}
	seed := EntryKey("p519.md")
	d := Discover(Scope{Seeds: []string{seed}}, in)
	if !d.Truncated || len(d.Nodes) != MaxNodes {
		t.Fatalf("truncated = %v, nodes = %d; want the cap of %d", d.Truncated, len(d.Nodes), MaxNodes)
	}
	if _, ok := nodeByKey(d, seed); !ok {
		t.Fatal("the seed did not survive the cap")
	}
}

func TestDiscoverOrderIndependent(t *testing.T) {
	in := Inputs{Entries: []EntryInput{
		{Path: "a.md", Collection: "posts", Tags: []string{"go", "rust"}, Links: []string{"b.md", "c.md"}},
		{Path: "b.md", Collection: "posts", Tags: []string{"go"}, External: []string{"https://x.example/"}},
		{Path: "c.md", Collection: "posts", Relations: []string{"a.md"}},
	}}
	scope := scopeOf()
	first, err := EncodeDiscovered(Discover(scope, in))
	if err != nil {
		t.Fatal(err)
	}
	second, err := EncodeDiscovered(Discover(scope, reverseInputs(in)))
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatalf("the output depends on the input order:\n%s\n---\n%s", first, second)
	}
}

func TestDiscoverDigestTracksTheScopedInputs(t *testing.T) {
	in := Inputs{Entries: []EntryInput{
		{Path: "posts/a.md", Title: "A", Collection: "posts"},
		{Path: "drafts/b.md", Title: "B", Collection: "drafts"},
	}}
	base := Discover(scopeOf("posts"), in).InputDigest
	if again := Discover(scopeOf("posts"), in).InputDigest; again != base {
		t.Fatal("the digest changed for the same inputs")
	}
	changed := in
	changed.Entries = append([]EntryInput{}, in.Entries...)
	changed.Entries[1].Title = "Renamed, out of scope"
	if Discover(scopeOf("posts"), changed).InputDigest != base {
		t.Fatal("a change outside the scope changed the digest")
	}
	changed.Entries[0].Title = "Renamed, in scope"
	if Discover(scopeOf("posts"), changed).InputDigest == base {
		t.Fatal("a change inside the scope did not change the digest")
	}
}

func TestDiscoverDuplicateTagOnAnItem(t *testing.T) {
	in := Inputs{Entries: []EntryInput{{Path: "a.md", Collection: "posts", Tags: []string{"go", "Go", " go "}}}}
	d := Discover(scopeOf(), in)
	if len(d.Edges) != 1 {
		t.Fatalf("edges = %d, want 1: duplicate tags name one node", len(d.Edges))
	}
}

func TestDiscoverEmptyInputs(t *testing.T) {
	d := Discover(scopeOf(), Inputs{})
	if len(d.Nodes) != 0 || len(d.Edges) != 0 || d.Truncated {
		t.Fatalf("discovery of nothing = %+v", d)
	}
}
