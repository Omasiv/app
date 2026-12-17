package maps

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// EntryInput is one entry of the site as discovery sees it. Links and Relations hold entry paths, or full entry keys
// ("entry:<path>"). External holds raw URLs the entry cites.
type EntryInput struct {
	Path       string
	Title      string
	Collection string
	Tags       []string
	Links      []string
	External   []string
	Relations  []string
}

// Inputs is everything discovery may read: the entries of the site.
type Inputs struct {
	Entries []EntryInput
}

// Discover builds the discovered layer of a map from its scope and the site's entries. Output does not depend on the
// order of the inputs. It is a pure function: no I/O.
func Discover(scope Scope, in Inputs) Discovered {
	entries := normalizeEntries(in.Entries)

	// Scope first: the digest covers exactly the entries scope lets discovery read.
	var scoped []EntryInput
	for _, e := range entries {
		if inCollections(scope.Collections, e.Collection) {
			scoped = append(scoped, e)
		}
	}
	digest := digestInputs(Inputs{Entries: scoped})

	// Tags and seeds decide what is drawn. Seeds bypass the tag filter.
	wantTags := make(map[string]bool, len(scope.Tags))
	for _, t := range scope.Tags {
		if name := tagName(t); name != "" {
			wantTags[name] = true
		}
	}
	seeded := make(map[string]bool, len(scope.Seeds))
	for _, s := range scope.Seeds {
		seeded[s] = true
	}
	pass := func(key string, tags []string) bool {
		if seeded[key] || len(wantTags) == 0 {
			return true
		}
		for _, t := range tags {
			if wantTags[tagName(t)] {
				return true
			}
		}
		return false
	}

	nodes := map[string]Node{}
	edges := map[string]Edge{}
	addEdge := func(e Edge) {
		if e.From == e.To {
			return
		}
		edges[e.ID()] = e
	}

	var included []EntryInput
	for _, e := range scoped {
		key := EntryKey(e.Path)
		if !pass(key, e.Tags) {
			continue
		}
		included = append(included, e)
		nodes[key] = Node{Key: key, Type: Entry, Title: e.Title}
	}

	// citeURL links the citing node to the url node of the cited address.
	citeURL := func(from, raw string) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return
		}
		urlKey := URLKey(raw)
		if _, ok := nodes[urlKey]; !ok {
			nodes[urlKey] = Node{Key: urlKey, Type: URL, Title: raw, URL: raw}
		}
		addEdge(Edge{From: from, To: urlKey, Kind: KindLink, Reason: "cites this URL"})
	}

	// entryRef resolves a link or relation value to an entry key.
	entryRef := func(ref string) string {
		if strings.HasPrefix(ref, "entry:") {
			return ref
		}
		return EntryKey(ref)
	}

	for _, e := range included {
		from := EntryKey(e.Path)
		for _, l := range e.Links {
			addEdge(Edge{From: from, To: entryRef(l), Kind: KindLink, Reason: "links to this entry"})
		}
		for _, r := range e.Relations {
			addEdge(Edge{From: from, To: entryRef(r), Kind: KindRelation, Reason: "relation field points here"})
		}
		for _, u := range e.External {
			citeURL(from, u)
		}
		addTagEdges(from, e.Tags, addEdge, nodes)
	}

	// Edges may point at nodes that were never drawn (out of scope, filtered out, deleted). Those are dropped here, along
	// with any edge touching a node the cap removes.
	keys := make([]string, 0, len(nodes))
	for k := range nodes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	truncated := len(keys) > MaxNodes
	if truncated {
		// Seeds are always kept (first in key order if there are too many), then the rest of the room goes to the other
		// keys in key order.
		picked := make([]string, 0, MaxNodes)
		chosen := make(map[string]bool, MaxNodes)
		for _, k := range keys {
			if seeded[k] && len(picked) < MaxNodes {
				picked = append(picked, k)
				chosen[k] = true
			}
		}
		for _, k := range keys {
			if !chosen[k] && len(picked) < MaxNodes {
				picked = append(picked, k)
				chosen[k] = true
			}
		}
		sort.Strings(picked)
		keys = picked
	}
	kept := make(map[string]bool, len(keys))
	outNodes := make([]Node, 0, len(keys))
	for _, k := range keys {
		kept[k] = true
		outNodes = append(outNodes, nodes[k])
	}
	outEdges := make([]Edge, 0, len(edges))
	for _, e := range edges {
		if kept[e.From] && kept[e.To] {
			outEdges = append(outEdges, e)
		}
	}

	return Discovered{
		Version:     SupportedVersion,
		InputDigest: digest,
		Nodes:       outNodes,
		Edges:       sortedEdges(outEdges),
		Truncated:   truncated,
	}
}

// addTagEdges draws one tag edge per tag from an item to its tag node, and creates the tag node. Tags are shared nodes,
// so there are no item-to-item edges.
func addTagEdges(from string, tags []string, addEdge func(Edge), nodes map[string]Node) {
	for _, t := range tags {
		name := tagName(t)
		if name == "" {
			continue
		}
		key := TagKey(name)
		if _, ok := nodes[key]; !ok {
			nodes[key] = Node{Key: key, Type: Tag, Title: name}
		}
		addEdge(Edge{From: from, To: key, Kind: KindTag, Reason: fmt.Sprintf("tagged %q", name)})
	}
}

// tagName is the lowercase form a tag is identified by.
func tagName(tag string) string {
	return strings.ToLower(strings.TrimSpace(tag))
}

// inCollections reports whether an entry of collection is in scope. An empty list means every collection.
func inCollections(collections []string, collection string) bool {
	if len(collections) == 0 {
		return true
	}
	for _, c := range collections {
		if c == collection {
			return true
		}
	}
	return false
}

// normalizeEntries returns entries with sorted, de-duplicated lists, in a canonical order that does not depend on the
// input order.
func normalizeEntries(in []EntryInput) []EntryInput {
	out := make([]EntryInput, 0, len(in))
	for _, e := range in {
		e.Tags = uniqueSorted(e.Tags)
		e.Links = uniqueSorted(e.Links)
		e.External = uniqueSorted(e.External)
		e.Relations = uniqueSorted(e.Relations)
		out = append(out, e)
	}
	return canonicalItems(out, func(e EntryInput) string { return EntryKey(e.Path) })
}

// canonicalItems orders items by key, then by their JSON form, and keeps the first of each key. Duplicate keys therefore
// resolve the same way for any input order.
func canonicalItems[T any](items []T, key func(T) string) []T {
	type keyed struct {
		key, full string
		item      T
	}
	ks := make([]keyed, 0, len(items))
	for _, it := range items {
		// Plain data with string fields: Marshal cannot fail.
		full, _ := json.Marshal(it)
		ks = append(ks, keyed{key: key(it), full: string(full), item: it})
	}
	sort.SliceStable(ks, func(i, j int) bool {
		if ks[i].key != ks[j].key {
			return ks[i].key < ks[j].key
		}
		return ks[i].full < ks[j].full
	})
	out := make([]T, 0, len(ks))
	for i, k := range ks {
		if i > 0 && ks[i-1].key == k.key {
			continue
		}
		out = append(out, k.item)
	}
	return out
}

// uniqueSorted returns the distinct non-empty strings in ss, sorted.
func uniqueSorted(ss []string) []string {
	seen := make(map[string]bool, len(ss))
	out := make([]string, 0, len(ss))
	for _, s := range ss {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// digestInputs returns the hex SHA-256 of the canonical JSON of inputs, which must already be normalized.
func digestInputs(in Inputs) string {
	// Plain data with string fields: Marshal cannot fail.
	buf, _ := json.Marshal(in)
	sum := sha256.Sum256(buf)
	return hex.EncodeToString(sum[:])
}
