package links

import (
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/frontmatter"
	"github.com/Omasiv/app/core/schema"
)

// Link is one link in an entry's body and what is known about it.
type Link struct {
	Ref      content.Ref  `json:"ref"`
	Title    string       `json:"title"`
	Line     int          `json:"line"`     // 1-based file line
	BodyLine int          `json:"bodyLine"` // 1-based line in the body
	Col      int          `json:"col"`      // byte offset of the URL in that line
	Text     string       `json:"text"`
	URL      string       `json:"url"`
	Kind     string       `json:"kind"`   // "internal" or "external"
	Status   string       `json:"status"` // ok, broken, anchor, unknown; "" for external links, which a check fills in
	Detail   string       `json:"detail"`
	To       string       `json:"to,omitempty"`     // an external link that moved: its new address
	Target   *content.Ref `json:"target,omitempty"` // the entry an internal link reaches
	Ignored  bool         `json:"ignored,omitempty"`
	Stale    bool         `json:"stale,omitempty"` // an external result older than StaleAfter
}

// Index is what the publish branch's links are: for each entry, the links in it and the links to it.
type Index struct {
	entries  map[string]content.Ref
	outgoing map[string][]Link
	incoming map[string][]Link
	scanned  map[string]*scanEntry
}

// Scan reads every entry of every collection on the publish branch and indexes its links. Drafts are not scanned: a
// link is judged on what is published.
func Scan(snap content.Snapshot) (*Index, error) {
	sch, err := schema.Load(snap.Main)
	if err != nil {
		return nil, err
	}
	type listed struct {
		c   schema.Collection
		sum content.Summary
	}
	var todo []listed
	var paths []string
	for _, c := range sch.Collections {
		list, err := content.Entries(snap, c, 0)
		if err != nil {
			return nil, err
		}
		if list.Truncated {
			return nil, fmt.Errorf("links: collection %q has more entries than a scan reads", c.Name)
		}
		for _, sum := range list.Entries {
			if sum.DraftOnly {
				continue // not published, so not a target and not a source
			}
			todo = append(todo, listed{c, sum})
			paths = append(paths, sum.Ref.Path)
		}
	}
	if err := snap.Ensure(paths...); err != nil {
		return nil, err
	}

	site := snap.Main
	partial := map[string]bool{}
	sections := map[string]bool{}
	for _, c := range sch.Collections {
		if sa := sectionAddress(c); sa != "" {
			sections[sa] = true
		}
	}
	var entries []*scanEntry
	byAddress := map[string]*scanEntry{}
	byPath := map[string]*scanEntry{}
	for _, t := range todo {
		data, err := fs.ReadFile(site, t.sum.Ref.Path)
		if err != nil {
			continue
		}
		doc, err := frontmatter.Parse(data)
		if err != nil {
			continue
		}
		fields := doc.Fields()
		e := &scanEntry{
			ref:       content.Ref{Collection: t.c.Name, Path: t.sum.Ref.Path},
			title:     t.sum.Title,
			file:      data,
			body:      string(doc.Body()),
			startLine: bodyStartLine(data, doc.Body()),
			addresses: entryAddresses(t.c, t.sum.Ref.Path, fields),
		}
		if sa := sectionAddress(t.c); sa != "" && len(e.addresses) == 0 {
			partial[sa] = true
		}
		entries = append(entries, e)
		byPath[e.ref.Path] = e
		for _, a := range e.addresses {
			if _, dup := byAddress[a]; !dup {
				byAddress[a] = e
			}
		}
	}

	r := resolver{site: site, sch: sch, byAddress: byAddress, byPath: byPath, sections: sections, partial: partial}
	idx := &Index{
		entries:  map[string]content.Ref{},
		outgoing: map[string][]Link{},
		incoming: map[string][]Link{},
		scanned:  byPath,
	}
	for _, e := range entries {
		idx.entries[e.ref.Path] = e.ref
	}
	for _, e := range entries {
		for _, rl := range extractLinks(e.body) {
			if skipScheme(rl.URL) || strings.Contains(rl.URL, "{{") || strings.Contains(rl.URL, "{%") {
				continue
			}
			l := Link{
				Ref: e.ref, Title: e.title, Line: e.startLine + rl.Line - 1, BodyLine: rl.Line, Col: rl.Col,
				Text: rl.Text, URL: rl.URL,
			}
			if isExternal(rl.URL) {
				l.Kind = "external"
				idx.outgoing[e.ref.Path] = append(idx.outgoing[e.ref.Path], l)
				continue
			}
			l.Kind = "internal"
			var target *scanEntry
			l.Status, l.Detail, target = r.resolve(e, rl.URL)
			if target != nil {
				ref := target.ref
				l.Target = &ref
				if target != e {
					idx.incoming[target.ref.Path] = append(idx.incoming[target.ref.Path], l)
				}
			}
			idx.outgoing[e.ref.Path] = append(idx.outgoing[e.ref.Path], l)
		}
	}
	for _, m := range []map[string][]Link{idx.outgoing, idx.incoming} {
		for _, ls := range m {
			sort.SliceStable(ls, func(i, j int) bool { return linkLess(ls[i], ls[j]) })
		}
	}
	return idx, nil
}

// Known reports whether entry p was in the scan.
func (x *Index) Known(p string) bool {
	_, ok := x.entries[p]
	return ok
}

// Outgoing lists the links in entry p, in file order: internal ones with their status, and external ones for a check.
func (x *Index) Outgoing(p string) []Link { return copyLinks(x.outgoing[p]) }

// Incoming lists the links in other entries that reach entry p, by entry path then line. A link with a #fragment
// counts.
func (x *Index) Incoming(p string) []Link { return copyLinks(x.incoming[p]) }

// Broken lists the internal links that do not resolve (status broken or anchor), in entry order.
func (x *Index) Broken() []Link {
	var out []Link
	var paths []string
	for p := range x.outgoing {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		for _, l := range x.outgoing[p] {
			if l.Kind == "internal" && (l.Status == "broken" || l.Status == "anchor") {
				out = append(out, l)
			}
		}
	}
	return out
}

func copyLinks(ls []Link) []Link {
	out := make([]Link, len(ls))
	copy(out, ls)
	return out
}

// linkLess orders links by entry path, then line, then column.
func linkLess(a, b Link) bool {
	if a.Ref.Path != b.Ref.Path {
		return a.Ref.Path < b.Ref.Path
	}
	if a.Line != b.Line {
		return a.Line < b.Line
	}
	return a.Col < b.Col
}

// scanEntry is an entry as the scan reads it.
type scanEntry struct {
	ref       content.Ref
	title     string
	file      []byte
	body      string
	startLine int
	addresses []string
	anchors   map[string]bool
}

func (e *scanEntry) hasAnchor(frag string) bool {
	if e.anchors == nil {
		e.anchors = headingAnchors(e.body)
	}
	return e.anchors[frag]
}
