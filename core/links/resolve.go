package links

import (
	"io/fs"
	"path"
	"regexp"
	"strings"

	"github.com/Omasiv/app/core/schema"
)

// resolver judges one internal link: where it goes, and whether that is known to exist.
type resolver struct {
	site      fs.FS
	sch       schema.Schema
	byAddress map[string]*scanEntry
	byPath    map[string]*scanEntry
	sections  map[string]bool
	partial   map[string]bool // sections with an entry that has no address
}

// resolve judges one internal link of entry e: a status, a detail and, when the link reaches an entry, that entry.
// A link with a #fragment the entry has no heading for is "anchor".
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
	if rest, ok := strings.CutPrefix(p, "@/"); ok { // a path under content/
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

// fileExists reports the path of the file p names, as written in entry e: relative to the entry's folder, or under
// the root, static/ or public/.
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

// bundleFile reports whether the root-relative address p names a file kept in an entry's own folder (a page bundle):
// /posts/bundle/diagram.pdf.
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

// generatedAddress reports addresses the site build makes (feeds, sitemaps, robots.txt, pagination): they are not
// files in the repository, and calling them broken would be a false alarm.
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

// underSection reports whether addr is inside the page of a collection that has a rule.
func (r resolver) underSection(addr string) bool {
	for s := range r.sections {
		if strings.HasPrefix(addr, s) {
			return true
		}
	}
	return false
}

// rulelessMatch finds the collection without a page address rule that addr seems to point into: its name or its
// folder's name is the first segment.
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
