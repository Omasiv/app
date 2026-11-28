package maps

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// EntryInput is one site entry as discovery sees it. Links and Relations hold
// entry paths within SiteID, or full entry keys ("entry:<siteId>:<path>") to
// reach another site. External holds raw URLs cited by the entry.
type EntryInput struct {
	SiteID     string
	Path       string
	Title      string
	Collection string
	Tags       []string
	Links      []string
	External   []string
	Relations  []string
}

// NoteInput is one Library note. Links holds note ids; URLs holds raw URLs.
type NoteInput struct {
	ID    string
	Title string
	Tags  []string
	Links []string
	URLs  []string
}

// SavedInput is one saved Library item.
type SavedInput struct {
	ID    string
	Title string
	URL   string
	Tags  []string
}

// Inputs is everything discovery may read. core/api fills it from sites and
// the Library.
type Inputs struct {
	Entries []EntryInput
	Notes   []NoteInput
	Saved   []SavedInput
}

// Discover builds the discovered layer of a map from scope and inputs. Output
// does not depend on the order of the inputs. It is a pure function: no I/O.
func Discover(scope Scope, in Inputs) Discovered {
	entries := normalizeEntries(in.Entries)
	notes := normalizeNotes(in.Notes)
	saved := normalizeSaved(in.Saved)

	// Scope first: the digest covers exactly what scope lets discovery read.
	var scoped Inputs
	for _, e := range entries {
		if inSites(scope.Sites, e.SiteID, e.Collection) {
			scoped.Entries = append(scoped.Entries, e)
		}
	}
	if scope.Library.Notes {
		scoped.Notes = notes
	}
	if scope.Library.Saved {
		scoped.Saved = saved
	}
	digest := digestInputs(scoped)

	// Tag filter and seeds decide what is drawn. Seeds bypass the tag filter.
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

	var incEntries []EntryInput
	entryKeys := map[string]bool{}
	for _, e := range scoped.Entries {
		key := EntryKey(e.SiteID, e.Path)
		if !pass(key, e.Tags) {
			continue
		}
		incEntries = append(incEntries, e)
		entryKeys[key] = true
		nodes[key] = Node{Key: key, Type: Entry, Title: e.Title}
	}
	var incNotes []NoteInput
	for _, n := range scoped.Notes {
		key := NoteKey(n.ID)
		if !pass(key, n.Tags) {
			continue
		}
		incNotes = append(incNotes, n)
		nodes[key] = Node{Key: key, Type: Note, Title: n.Title}
	}
	var incSaved []SavedInput
	savedByURL := map[string]string{}
	for _, s := range scoped.Saved {
		key := SavedKey(s.ID)
		if !pass(key, s.Tags) {
			continue
		}
		incSaved = append(incSaved, s)
		nodes[key] = Node{Key: key, Type: Saved, Title: s.Title, URL: s.URL}
		if s.URL != "" {
			if _, dup := savedByURL[URLKey(s.URL)]; !dup {
				savedByURL[URLKey(s.URL)] = key
			}
		}
	}

	// citeURL links the citing node to the saved item with the same URL, or
	// to a url node created for the cited URL.
	citeURL := func(from, raw string) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return
		}
		urlKey := URLKey(raw)
		if saved, ok := savedByURL[urlKey]; ok {
			addEdge(Edge{From: from, To: saved, Kind: KindLink, Reason: "cites this saved URL"})
			return
		}
		if _, ok := nodes[urlKey]; !ok {
			nodes[urlKey] = Node{Key: urlKey, Type: URL, Title: raw, URL: raw}
		}
		addEdge(Edge{From: from, To: urlKey, Kind: KindLink, Reason: "cites this URL"})
	}

	// entryRef resolves a link or relation value to an entry key.
	entryRef := func(siteID, ref string) string {
		if strings.HasPrefix(ref, "entry:") {
			return ref
		}
		return EntryKey(siteID, ref)
	}

	for _, e := range incEntries {
		from := EntryKey(e.SiteID, e.Path)
		for _, l := range e.Links {
			addEdge(
				Edge{
					From:   from,
					To:     entryRef(e.SiteID, l),
					Kind:   KindLink,
					Reason: "links to this entry",
				},
			)
		}
		for _, r := range e.Relations {
			addEdge(
				Edge{
					From:   from,
					To:     entryRef(e.SiteID, r),
					Kind:   KindRelation,
					Reason: "relation field points here",
				},
			)
		}
		for _, u := range e.External {
			citeURL(from, u)
		}
		addTagEdges(from, e.Tags, addEdge, nodes)
	}
	for _, n := range incNotes {
		from := NoteKey(n.ID)
		for _, l := range n.Links {
			addEdge(
				Edge{
					From:   from,
					To:     NoteKey(l),
					Kind:   KindNoteLink,
					Reason: "note links to this note",
				},
			)
		}
		for _, u := range n.URLs {
			citeURL(from, u)
		}
		addTagEdges(from, n.Tags, addEdge, nodes)
	}
	for _, s := range incSaved {
		addTagEdges(SavedKey(s.ID), s.Tags, addEdge, nodes)
	}

	// Edges may point at nodes that were never drawn (out-of-scope or
	// filtered-out entries, missing notes). Those are dropped here, along with
	// any edge touching a node the cap removes.
	keys := make([]string, 0, len(nodes))
	for k := range nodes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	truncated := len(keys) > MaxNodes
	if truncated {
		// Seeds are always kept (first in key order if there are too many),
		// then the rest of the room goes to the other keys in key order.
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

// addTagEdges draws one tag edge per tag from an item to its tag node, and
// creates the tag node. Tags are shared nodes, so no item-to-item edges.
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

// inSites reports whether an entry in collection of siteID is in scope.
func inSites(sites []SiteScope, siteID, collection string) bool {
	for _, s := range sites {
		if s.SiteID != siteID {
			continue
		}
		if len(s.Collections) == 0 {
			return true
		}
		for _, c := range s.Collections {
			if c == collection {
				return true
			}
		}
	}
	return false
}

// normalizeEntries returns entries with sorted, de-duplicated lists, in a
// canonical order that does not depend on the input order.
func normalizeEntries(in []EntryInput) []EntryInput {
	out := make([]EntryInput, 0, len(in))
	for _, e := range in {
		e.Tags = uniqueSorted(e.Tags)
		e.Links = uniqueSorted(e.Links)
		e.External = uniqueSorted(e.External)
		e.Relations = uniqueSorted(e.Relations)
		out = append(out, e)
	}
	return canonicalItems(out, func(e EntryInput) string { return EntryKey(e.SiteID, e.Path) })
}

func normalizeNotes(in []NoteInput) []NoteInput {
	out := make([]NoteInput, 0, len(in))
	for _, n := range in {
		n.Tags = uniqueSorted(n.Tags)
		n.Links = uniqueSorted(n.Links)
		n.URLs = uniqueSorted(n.URLs)
		out = append(out, n)
	}
	return canonicalItems(out, func(n NoteInput) string { return NoteKey(n.ID) })
}

func normalizeSaved(in []SavedInput) []SavedInput {
	out := make([]SavedInput, 0, len(in))
	for _, s := range in {
		s.Tags = uniqueSorted(s.Tags)
		out = append(out, s)
	}
	return canonicalItems(out, func(s SavedInput) string { return SavedKey(s.ID) })
}

// canonicalItems orders items by key, then by their JSON form, and keeps the
// first of each key. Duplicate keys therefore resolve the same way for any
// input order.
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

// digestInputs returns the hex sha256 of the canonical JSON of inputs, which
// must already be normalized.
func digestInputs(in Inputs) string {
	// Plain data with string fields: Marshal cannot fail.
	buf, _ := json.Marshal(in)
	sum := sha256.Sum256(buf)
	return hex.EncodeToString(sum[:])
}
