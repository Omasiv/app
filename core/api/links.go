package api

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/gitsync"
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
	// Target is the entry an "anchor" link points into, whose headings lack the fragment.
	Target  *EntryRef `json:"target,omitempty"`
	Ignored bool      `json:"ignored,omitempty"`
	Stale   bool      `json:"stale,omitempty"`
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
	Truncated         bool       `json:"truncated"` // a status hit maxLinksPerStatus; the rest are counted in Total only
}

const maxLinksPerStatus = 500

// linkScan is the result of the offline pass.
type linkScan struct {
	Internal  []Link   // only links whose status is not "ok"
	External  []Link   // every external link, Status "" (the cache fills it in)
	Unchecked []string // collections with no page address rule; never nil
	Total     int      // links indexed, mailto: and the like excluded
	// Edges are the internal links that reach an entry (of any status, "anchor" included), in scan order.
	Edges []Link
	Paths map[string]bool // every entry scanned, by path
}

type scanEntry struct {
	ref       EntryRef
	title     string
	col       schema.Collection
	file      []byte
	body      string
	startLine int
	addresses []string
	anchors   map[string]bool // headingAnchors(body), filled on first use
	zola      bool            // anchor slugs follow Zola
}

func (e *scanEntry) hasAnchor(frag string) bool {
	if e.anchors == nil {
		e.anchors = headingAnchorsFor(e.body, e.zola)
	}
	return e.anchors[frag]
}

// scanLinks indexes every link in the entries of lists (one list per
// collection of sch, in order) and resolves internal ones against the entries'
// addresses and the files of site. It never touches the network.
func scanLinks(site fs.FS, sch schema.Schema, lists []EntryList) linkScan {
	out := linkScan{
		Internal:  []Link{},
		External:  []Link{},
		Unchecked: []string{},
		Edges:     []Link{},
		Paths:     map[string]bool{},
	}
	zola := isZola(site)
	partial := map[string]bool{} // sections with an entry the rule gives no address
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
				addresses: entryAddresses(c, sum.Ref.Path, doc.Fields()), zola: zola,
			}
			if sa := sectionAddress(c); sa != "" && len(e.addresses) == 0 {
				partial[sa] = true
			}
			entries = append(entries, e)
			out.Paths[e.ref.Path] = true
			byPath[e.ref.Path] = e
			for _, a := range e.addresses {
				if _, dup := byAddress[a]; !dup {
					byAddress[a] = e
				}
			}
		}
	}

	r := resolver{
		site:      site,
		sch:       sch,
		byAddress: byAddress,
		byPath:    byPath,
		sections:  sections,
		partial:   partial,
	}
	for _, e := range entries {
		for _, rl := range extractLinks(e.body) {
			if skipScheme(rl.URL) || strings.Contains(rl.URL, "{{") ||
				strings.Contains(rl.URL, "{%") {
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
			var target *scanEntry
			l.Status, l.Detail, target = r.resolve(e, rl.URL)
			if target != nil {
				ref := target.ref
				l.Target = &ref
				out.Edges = append(out.Edges, l)
			}
			if l.Status != "ok" {
				out.Internal = append(out.Internal, l)
			}
		}
	}
	sort.SliceStable(
		out.Internal,
		func(i, j int) bool { return linkLess(out.Internal[i], out.Internal[j]) },
	)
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
	partial   map[string]bool // sections with entries that have no address
}

// resolve judges one internal link of entry e: a status and a detail. A link
// that reaches an entry with a #fragment the entry has no heading for is "anchor".
func (r resolver) resolve(e *scanEntry, u string) (status, detail string, target *scanEntry) {
	p := u
	if i := strings.IndexAny(p, "#?"); i >= 0 {
		p = p[:i]
	}
	_, frag := normalizeAddress(u)
	anchored := func(t *scanEntry) (string, string, *scanEntry) {
		if t != nil && frag != "" && !t.hasAnchor(frag) {
			return "anchor", "Heading #" + frag + " not found", t
		}
		return "ok", "", t
	}
	if p == "" { // "#fragment" or "?query": the entry itself
		return anchored(e)
	}
	addr, _ := normalizeAddress(p)
	if addr == "/" {
		return "ok", "", nil
	}
	if rest, ok := strings.CutPrefix(p, "@/"); ok { // Zola: a path under content/
		rel := path.Clean("content/" + rest)
		if hit := r.byPath[rel]; hit != nil {
			return anchored(hit)
		}
		if st, err := fs.Stat(r.site, rel); err == nil && !st.IsDir() && fs.ValidPath(rel) {
			return "ok", "", nil
		}
		return "broken", "File not found", nil
	}
	if file, ok := r.fileExists(e, p); ok {
		return anchored(r.byPath[file]) // nil for files that are not entries
	}
	if hit := r.byAddress[addr]; hit != nil {
		return anchored(hit)
	}
	if r.sections[addr] {
		return "ok", "", nil
	}
	if !strings.HasPrefix(p, "/") { // relative to the page's own address
		for _, ea := range e.addresses {
			a, _ := normalizeAddress(path.Join(ea, p))
			if hit := r.byAddress[a]; hit != nil {
				return anchored(hit)
			}
			if r.sections[a] {
				return "ok", "", nil
			}
		}
	}
	if r.bundleFile(p) || generatedAddress(addr) {
		return "ok", "", nil
	}
	ext := strings.ToLower(path.Ext(strings.TrimSuffix(p, "/")))
	hasExt := ext != "" && ext != ".html" && ext != ".htm"
	switch {
	case hasExt:
		return "broken", "File not found", nil
	case r.underSection(addr):
		if r.underPartial(addr) {
			return "unknown", "Can't tell", nil // some entries there have no address, so this one may be among them
		}
		return "broken", "Entry not found", nil
	}
	if c, ok := r.rulelessMatch(addr); ok {
		return "unknown", "Can't check links to " + collectionLabel(c) + " yet", nil
	}
	return "unknown", "Can't tell", nil
}

// fileExists reports the path of the file p, as written in entry e, names: relative to the entry's folder, or under the root, static/ or public/.
func (r resolver) fileExists(e *scanEntry, p string) (string, bool) {
	if strings.HasSuffix(p, "/") {
		return "", false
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
			return c, true
		}
	}
	return "", false
}

// bundleFile reports whether the root-relative address p names a file kept in
// an entry's own folder (a page bundle): /posts/bundle/diagram.pdf.
func (r resolver) bundleFile(p string) bool {
	if !strings.HasPrefix(p, "/") || strings.HasSuffix(p, "/") {
		return false
	}
	dir, _ := normalizeAddress(path.Dir(p))
	hit := r.byAddress[dir]
	if hit == nil {
		return false
	}
	f := path.Join(path.Dir(hit.ref.Path), path.Base(p))
	st, err := fs.Stat(r.site, f)
	return err == nil && !st.IsDir()
}

var paginationAddr = regexp.MustCompile(`/page/\d+/$`)

// generatedAddress reports addresses the site build makes (feeds, sitemaps,
// robots.txt, pagination): they are not files in the repository, and
// calling them broken would be a false alarm.
func generatedAddress(addr string) bool {
	if paginationAddr.MatchString(addr) {
		return true
	}
	a := strings.TrimSuffix(addr, "/")
	for _, ext := range []string{".xml", ".rss", ".atom"} {
		if strings.HasSuffix(a, ext) {
			return true
		}
	}
	base := path.Base(a)
	return base == "robots.txt" || base == "feed" || base == "feed.json"
}

// underPartial reports whether addr is inside a section that has an entry no address could be worked out for.
func (r resolver) underPartial(addr string) bool {
	for s := range r.partial {
		if strings.HasPrefix(addr, s) {
			return true
		}
	}
	return false
}

// isZola reports whether the site is built by Zola, whose heading slugs differ.
func isZola(site fs.FS) bool {
	for _, a := range schema.Adapters() {
		if a.Name() == "zola" {
			return a.Detect(site)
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

// EntryHeadings lists the fragments (heading anchors) the published version of
// an entry answers to, in order of appearance.
func (s *Service) EntryHeadings(siteID string, ref EntryRef) ([]string, error) {
	out := []string{}
	err := s.withSiteFS(siteID, "list headings", func(site fs.FS) error {
		c, err := findCollection(site, ref.Collection)
		if err != nil {
			return err
		}
		p, err := checkEntryPath(c, ref.Path)
		if err != nil {
			return err
		}
		data, err := fs.ReadFile(site, p)
		if errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("entry %s: %w", p, ErrNotFound)
		}
		if err != nil {
			return err
		}
		doc, err := frontmatter.Parse(data)
		if err != nil {
			return fmt.Errorf("entry %s: %w", p, err)
		}
		out = append(out, headingList(string(doc.Body()), isZola(site))...)
		return nil
	})
	return out, err
}

// linkInputs scans the site's last synced revision for links (offline).
func (s *Service) linkInputs(siteID string) (linkScan, schema.Schema, string, error) {
	var (
		scan linkScan
		sch  schema.Schema
		rev  string
	)
	err := s.withSiteRepo(siteID, "check links", func(_ *gitsync.Repo, r string, site fs.FS) error {
		var err error
		if sch, err = schema.Load(site); err != nil {
			return err
		}
		lists := make([]EntryList, len(sch.Collections))
		for i, c := range sch.Collections {
			if lists[i], err = listEntries(site, c, nil, maxEntries); err != nil {
				return err
			}
		}
		scan, rev = scanLinks(site, sch, lists), r
		return nil
	})
	return scan, sch, rev, err
}

// CheckLinks indexes the links of the last synced revision: internal ones are
// judged now (offline), external ones from the device's cached results. It
// never touches the network.
func (s *Service) CheckLinks(siteID string) (LinkReport, error) {
	scan, _, rev, err := s.linkInputs(siteID)
	if err != nil {
		return LinkReport{}, err
	}
	results, ignored, err := s.linkStoreFor(siteID).Results()
	if err != nil {
		return LinkReport{}, err
	}
	now := s.now()
	ext, unchecked := applyCache(scan.External, results, ignored, now)
	rep := LinkReport{
		Links:             []Link{},
		Total:             scan.Total,
		Unchecked:         scan.Unchecked,
		UncheckedExternal: unchecked,
		CheckedAt:         now,
		Rev:               rev,
	}
	all := append(append([]Link{}, scan.Internal...), ext...)
	for i := range all {
		if ignored[all[i].URL] {
			all[i].Ignored = true
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return linkLess(all[i], all[j]) })
	perStatus := map[string]int{}
	for _, l := range all {
		if perStatus[l.Status]++; perStatus[l.Status] > maxLinksPerStatus {
			rep.Truncated = true
			continue
		}
		rep.Links = append(rep.Links, l)
	}
	for _, r := range results {
		if rep.ExternalAt == nil || r.Checked.After(*rep.ExternalAt) {
			at := r.Checked
			rep.ExternalAt = &at
		}
	}
	return rep, nil
}

// IgnoreLink hides (or shows again) a URL on every entry it appears in. The
// choice is kept on this device only.
func (s *Service) IgnoreLink(siteID, url string, ignore bool) error {
	s.mu.Lock()
	_, ok := s.sites[siteID]
	s.mu.Unlock()
	if !ok {
		return ErrNotFound
	}
	return s.linkStoreFor(siteID).SetIgnored(url, ignore)
}
