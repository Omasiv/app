package api

import (
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/schema"
)

// Link is one link in an entry's body and what is known about it.
type Link struct {
	Ref      EntryRef `json:"ref"`
	Title    string   `json:"title"`
	Line     int      `json:"line"`     // 1-based file line
	BodyLine int      `json:"bodyLine"` // 1-based line in the body
	Col      int      `json:"col"`      // byte offset of the URL in that line
	Text     string   `json:"text"`
	URL      string   `json:"url"`
	Kind     string   `json:"kind"`   // "internal" | "external"
	Status   string   `json:"status"` // ok | broken | anchor | moved | unreachable | unknown
	Detail   string   `json:"detail"`
	To       string   `json:"to,omitempty"`
	Ignored  bool     `json:"ignored,omitempty"`
	Stale    bool     `json:"stale,omitempty"`
}

// LinkReport is what CheckLinks returns.
type LinkReport struct {
	Links             []Link     `json:"links"` // never null
	Total             int        `json:"total"`
	Unchecked         []string   `json:"unchecked"` // collections with no URL rule, by name; never null
	UncheckedExternal int        `json:"uncheckedExternal"`
	CheckedAt         time.Time  `json:"checkedAt"`
	ExternalAt        *time.Time `json:"externalAt,omitempty"`
	Rev               string     `json:"rev"`
}

// linkScan is the result of the offline pass.
type linkScan struct {
	Internal  []Link   // only links whose status is not "ok"
	External  []Link   // every external link, Status "" (the cache fills it in)
	Unchecked []string // collections with no page address rule; never nil
	Total     int      // links indexed, mailto: and the like excluded
}

type scanEntry struct {
	ref       EntryRef
	title     string
	col       schema.Collection
	file      []byte
	body      string
	startLine int
	addresses []string
}

// scanLinks indexes every link in the entries of lists (one list per
// collection of sch, in order) and resolves internal ones against the entries'
// addresses and the files of site. It never touches the network.
func scanLinks(site fs.FS, sch schema.Schema, lists []EntryList) linkScan {
	out := linkScan{Internal: []Link{}, External: []Link{}, Unchecked: []string{}}
	var entries []*scanEntry
	byAddress := map[string]*scanEntry{}
	byPath := map[string]*scanEntry{}
	sections := map[string]bool{}
	for i, c := range sch.Collections {
		if sa := sectionAddress(c); sa != "" {
			sections[sa] = true
		}
		if c.PageURL() == "" {
			out.Unchecked = append(out.Unchecked, c.Name)
		}
		if i >= len(lists) {
			continue
		}
		for _, sum := range lists[i].Entries {
			data, err := fs.ReadFile(site, sum.Ref.Path)
			if err != nil {
				continue
			}
			doc, err := frontmatter.Parse(data)
			if err != nil {
				continue
			}
			body := doc.Body()
			e := &scanEntry{
				ref: EntryRef{Collection: c.Name, Path: sum.Ref.Path}, title: sum.Title, col: c,
				file: data, body: string(body), startLine: bodyStartLine(data, body),
				addresses: entryAddresses(c, sum.Ref.Path, doc.Fields()),
			}
			entries = append(entries, e)
			byPath[e.ref.Path] = e
			for _, a := range e.addresses {
				if _, dup := byAddress[a]; !dup {
					byAddress[a] = e
				}
			}
		}
	}

	r := resolver{site: site, sch: sch, byAddress: byAddress, byPath: byPath, sections: sections}
	for _, e := range entries {
		for _, rl := range extractLinks(e.body) {
			if skipScheme(rl.URL) || strings.Contains(rl.URL, "{{") || strings.Contains(rl.URL, "{%") {
				continue
			}
			out.Total++
			l := Link{
				Ref: e.ref, Title: e.title, Line: e.startLine + rl.Line - 1, BodyLine: rl.Line, Col: rl.Col,
				Text: rl.Text, URL: rl.URL,
			}
			if isExternal(rl.URL) {
				l.Kind = "external"
				out.External = append(out.External, l)
				continue
			}
			l.Kind = "internal"
			l.Status, l.Detail = r.resolve(e, rl.URL)
			if l.Status != "ok" {
				out.Internal = append(out.Internal, l)
			}
		}
	}
	sort.SliceStable(out.Internal, func(i, j int) bool { return linkLess(out.Internal[i], out.Internal[j]) })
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

type resolver struct {
	site      fs.FS
	sch       schema.Schema
	byAddress map[string]*scanEntry
	byPath    map[string]*scanEntry
	sections  map[string]bool
}

// resolve judges one internal link of entry e: a status and a detail.
func (r resolver) resolve(e *scanEntry, u string) (status, detail string) {
	p := u
	if i := strings.IndexAny(p, "#?"); i >= 0 {
		p = p[:i]
	}
	if p == "" { // "#fragment" or "?query": the entry itself
		return "ok", ""
	}
	addr, _ := normalizeAddress(p)
	if addr == "/" {
		return "ok", ""
	}
	if r.fileExists(e, p) {
		return "ok", ""
	}
	if hit := r.byAddress[addr]; hit != nil || r.sections[addr] {
		return "ok", ""
	}
	if !strings.HasPrefix(p, "/") { // relative to the page's own address
		for _, ea := range e.addresses {
			if a, _ := normalizeAddress(path.Join(ea, p)); r.byAddress[a] != nil || r.sections[a] {
				return "ok", ""
			}
		}
	}
	ext := strings.ToLower(path.Ext(strings.TrimSuffix(p, "/")))
	hasExt := ext != "" && ext != ".html" && ext != ".htm"
	switch {
	case hasExt:
		return "broken", "File not found"
	case r.underSection(addr):
		return "broken", "Entry not found"
	}
	if c, ok := r.rulelessMatch(addr); ok {
		return "unknown", "Can't check links to " + collectionLabel(c) + " yet"
	}
	return "unknown", "Can't tell"
}

// fileExists reports whether p, as written in entry e, names a file of the
// site: relative to the entry's folder, or under the root, static/ or public/.
func (r resolver) fileExists(e *scanEntry, p string) bool {
	if strings.HasSuffix(p, "/") {
		return false
	}
	var cands []string
	if strings.HasPrefix(p, "/") {
		rel := strings.TrimPrefix(path.Clean(p), "/")
		cands = []string{rel, "static/" + rel, "public/" + rel}
	} else {
		cands = []string{path.Join(path.Dir(e.ref.Path), p)}
	}
	for _, c := range cands {
		if !fs.ValidPath(c) {
			continue
		}
		if st, err := fs.Stat(r.site, c); err == nil && !st.IsDir() {
			return true
		}
	}
	return false
}

// underSection reports whether addr is inside the page of a collection that has a rule.
func (r resolver) underSection(addr string) bool {
	for s := range r.sections {
		if strings.HasPrefix(addr, s) {
			return true
		}
	}
	return false
}

// rulelessMatch finds the collection without a page address rule that addr
// seems to point into: its name or its folder's name is the first segment.
func (r resolver) rulelessMatch(addr string) (schema.Collection, bool) {
	first := strings.ToLower(strings.SplitN(strings.TrimPrefix(addr, "/"), "/", 2)[0])
	for _, c := range r.sch.Collections {
		if c.PageURL() != "" {
			continue
		}
		if first == strings.ToLower(c.Name) || first == strings.ToLower(path.Base(c.Path)) {
			return c, true
		}
	}
	return schema.Collection{}, false
}

func collectionLabel(c schema.Collection) string {
	if c.Label != "" {
		return c.Label
	}
	if c.Name == "" {
		return ""
	}
	return strings.ToUpper(c.Name[:1]) + c.Name[1:]
}
