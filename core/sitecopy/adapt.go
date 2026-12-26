package sitecopy

import (
	"errors"
	"io/fs"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/links"
	"github.com/Omasiv/app/core/media"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

// copier makes one entry fit another site.
type copier struct {
	snap   content.Snapshot
	sch    schema.Schema
	src    schema.Collection
	dst    schema.Collection
	entry  content.Entry
	site   webSite
	copies *media.Copies

	field  schema.Field      // the destination's field being filled
	done   map[string]string // the address given to each file, by target and path
	linked []string          // the files that stay on the source site
	total  int

	fields map[string]any
	body   string
	plan   Plan
}

// block notes something that stops the copy, once for each thing.
func (c *copier) block(code, detail string) {
	n := Note{Field: c.field.Name, Label: label(c.field), Code: code, Detail: detail}
	if !slices.Contains(c.plan.Blockers, n) {
		c.plan.Blockers = append(c.plan.Blockers, n)
	}
}

// value is v as the destination's field f takes it.
func (c *copier) value(f schema.Field, v any) (any, error) {
	if items, ok := v.([]any); ok {
		out := make([]any, len(items))
		for i, item := range items {
			var err error
			if out[i], err = c.value(schema.Field{Type: f.Of}, item); err != nil {
				return nil, err
			}
		}
		return out, nil
	}
	s, ok := v.(string)
	if !ok {
		return v, nil
	}
	switch f.Type {
	case schema.Image:
		return c.target(s)
	case schema.Markdown:
		return c.text(s)
	case schema.Text:
		if strings.Contains(s, "](") {
			return c.text(s)
		}
	}
	// A plain text field may hold a picture's path. It is one when the site has that file.
	if media.Kind(cutQuery(s)) == media.KindImage && !isWeb(s) {
		if _, found := c.fileOf(s); found {
			return c.target(s)
		}
	}
	return s, nil
}

// text is Markdown with its pictures and links made to work on the destination.
func (c *copier) text(s string) (string, error) {
	if links.HasSiteMarkup(s) {
		c.plan.SiteMarkup = true
	}
	var failed error
	out := links.RewriteTargets(s, func(ref string) string {
		if failed != nil {
			return ref
		}
		to, err := c.target(ref)
		if err != nil {
			failed = err
			return ref
		}
		if to != ref {
			// A bracket in an address would end a Markdown link early.
			to = strings.NewReplacer("(", "%28", ")", "%29").Replace(to)
		}
		return to
	})
	return out, failed
}

// target is what a picture's or a link's address becomes. A whole web address, a place on the page itself and a
// template tag stay. A file goes along, and a link gets the source site's full address.
func (c *copier) target(ref string) (string, error) {
	trimmed := strings.TrimSpace(ref)
	if trimmed == "" || isWeb(trimmed) || strings.HasPrefix(trimmed, "#") || strings.Contains(trimmed, "{{") || strings.Contains(trimmed, "{%") {
		return ref, nil
	}
	p, found := c.fileOf(trimmed)
	switch {
	case isPage(p) || !found && isPage(cutQuery(trimmed)):
		return c.pageLink(trimmed, p), nil
	case found:
		return c.file(trimmed, p)
	case c.isMissing(trimmed):
		c.block(BlockedMissing, trimmed)
		return ref, nil
	}
	return c.link(trimmed), nil
}

// isMissing reports whether ref, which names no file of the source site, should have: a picture or a PDF beside the entry
// or in a media folder. Any other address may be a page.
func (c *copier) isMissing(ref string) bool {
	if media.Kind(cutQuery(ref)) == media.KindFile {
		return false
	}
	return !strings.HasPrefix(ref, "/") || len(media.RepoPaths(c.sch.Media, c.entry.Ref.Path, ref)) > 0
}

// link is a link to the source site, as a full web address.
func (c *copier) link(ref string) string {
	to, code := c.site.resolve(ref)
	if code != "" {
		c.block(code, ref)
		return ref
	}
	c.plan.Links++
	return to
}

// pageLink is a link written as another entry's file, as the full address of that entry's page. p is the file, "" when
// the source site has none.
func (c *copier) pageLink(ref, p string) string {
	if p == "" {
		c.block(BlockedMissing, ref)
		return ref
	}
	if !c.site.known() {
		c.block(BlockedAddress, ref)
		return ref
	}
	addr := ""
	if col, err := content.CollectionOf(c.sch.Collections, p); err == nil {
		if e, err := content.Open(c.snap, col, p); err == nil {
			addr = links.EntryAddress(col, p, e.Fields)
		}
	}
	if addr == "" {
		c.block(BlockedPage, ref)
		return ref
	}
	c.plan.Links++
	_, frag, _ := strings.Cut(ref, "#")
	return c.site.page(addr, frag)
}

// file takes the source's file p along, or points at it on the source site when the destination has no folder for it.
func (c *copier) file(ref, p string) (string, error) {
	data, published, err := c.read(p)
	if err != nil {
		return "", err
	}
	if len(data) > media.MaxInput {
		c.block(BlockedSize, path.Base(p))
		return ref, nil
	}
	m, ok := c.copies.Target(c.field.Media)
	if ok && !media.IsLFSPointer(data) {
		key := m.Name + "\x00" + p
		if to, had := c.done[key]; had {
			return to, nil
		}
		if c.total += len(data); c.total > maxTotal {
			c.block(BlockedSize, "")
			return ref, nil
		}
		to, err := c.copies.Add(m, path.Base(p), data)
		if err == nil {
			c.done[key] = to
			if media.Kind(p) == media.KindImage {
				c.plan.Pictures++
			} else {
				c.plan.Files++
			}
			return to, nil
		}
		if !errors.Is(err, media.ErrLFS) {
			return "", err
		}
	}
	if !published {
		c.block(BlockedDraft, path.Base(p))
		return ref, nil
	}
	to, code := c.fileAddress(ref, p)
	if code != "" {
		c.block(code, ref)
		return ref, nil
	}
	if !slices.Contains(c.linked, p) {
		c.linked = append(c.linked, p)
		c.plan.Linked++
	}
	return to, nil
}

// fileAddress is the full web address of the source's file p, which the entry calls ref.
func (c *copier) fileAddress(ref, p string) (string, string) {
	switch at := media.PageAddress(c.sch.Media, p); {
	case strings.HasPrefix(ref, "/"):
		return c.site.resolve(ref)
	case strings.HasPrefix(at, "/"):
		return c.site.resolve(at)
	case isWeb(at):
		return at, ""
	case isIndex(c.entry.Ref.Path) && strings.HasPrefix(p, path.Dir(c.entry.Ref.Path)+"/"):
		return c.site.resolve(ref) // beside a bundle's page, and served beside it
	}
	return "", BlockedPage
}

// fileOf is the source's file that ref names: in a media folder, beside the entry, or in the folder the site serves.
func (c *copier) fileOf(ref string) (string, bool) {
	name := cutQuery(ref)
	if u, err := url.PathUnescape(name); err == nil {
		name = u
	}
	tries := media.RepoPaths(c.sch.Media, c.entry.Ref.Path, ref)
	switch rooted := strings.TrimPrefix(path.Clean(name), "/"); {
	case strings.HasPrefix(name, "@/"): // Zola's path under content/
		tries = append(tries, "content/"+strings.TrimPrefix(name, "@/"))
	case !strings.HasPrefix(name, "/"):
		tries = append(tries, path.Join(path.Dir(c.entry.Ref.Path), name))
	case c.sch.Public != "":
		tries = append(tries, path.Join(c.sch.Public, rooted))
	}
	for _, p := range tries {
		if c.exists(p) {
			return p, true
		}
	}
	return "", false
}

// holder is the files that have p as the entry shows them: its own draft's, the published ones, or another draft's.
func (c *copier) holder(p string) (files fs.FS, published bool) {
	if !fs.ValidPath(p) || p == "." {
		return nil, false
	}
	has := func(f fs.FS) bool {
		st, err := fs.Stat(f, p)
		return err == nil && !st.IsDir()
	}
	onMain := has(c.snap.Main)
	for _, d := range c.snap.Drafts {
		if c.entry.Source == "draft" && d.Tip.String() == c.entry.Base && slices.Contains(d.Touched, p) {
			if has(d.FS) {
				return d.FS, false
			}
			return nil, false
		}
	}
	if onMain {
		return c.snap.Main, true
	}
	for _, d := range c.snap.Drafts {
		if slices.Contains(d.Touched, p) && has(d.FS) {
			return d.FS, false
		}
	}
	return nil, false
}

func (c *copier) exists(p string) bool {
	files, _ := c.holder(p)
	return files != nil
}

// read is the bytes of the source's file p, fetched first when this device does not have them.
func (c *copier) read(p string) (data []byte, published bool, err error) {
	files, published := c.holder(p)
	if files == nil {
		return nil, false, repo.ErrNotFound
	}
	if published {
		if err := c.snap.Ensure(p); err != nil {
			return nil, false, err
		}
	}
	data, err = fs.ReadFile(files, p)
	return data, published, err
}

func isIndex(p string) bool {
	base := path.Base(p)
	return base == "index.md" || base == "_index.md"
}

// isPage is a Markdown file: a link to one means the page made from it.
func isPage(p string) bool {
	switch strings.ToLower(path.Ext(p)) {
	case ".md", ".markdown", ".mdx":
		return true
	}
	return false
}

func cutQuery(ref string) string {
	if i := strings.IndexAny(ref, "?#"); i >= 0 {
		return ref[:i]
	}
	return ref
}

// isWeb is an address that works from any site: one with a scheme, or a host.
func isWeb(ref string) bool {
	if strings.HasPrefix(ref, "//") {
		return true
	}
	u, err := url.Parse(ref)
	return err == nil && u.Scheme != ""
}

// webSite turns addresses on the source site into full ones.
type webSite struct {
	base *url.URL // nil when the live address is not known
	at   string   // the entry's own page, "" when it cannot be worked out
}

func newWebSite(live, entry string) webSite {
	u, err := url.Parse(strings.TrimSpace(live))
	if err != nil || u.Host == "" || u.Scheme != "https" && u.Scheme != "http" {
		return webSite{}
	}
	u.RawQuery, u.Fragment = "", ""
	return webSite{base: u, at: entry}
}

func (w webSite) known() bool { return w.base != nil }

// page is the full address of a page the site calls addr. The site may itself be in a folder of its host.
func (w webSite) page(addr, frag string) string {
	u := *w.base
	u.Path, u.RawPath = strings.TrimSuffix(u.Path, "/")+"/"+strings.TrimPrefix(addr, "/"), ""
	u.Fragment = frag
	return u.String()
}

// resolve is ref as a browser on the entry's page reads it. code says why it cannot be.
func (w webSite) resolve(ref string) (to, code string) {
	if w.base == nil {
		return "", BlockedAddress
	}
	from := *w.base
	if !strings.HasPrefix(ref, "/") {
		if w.at == "" {
			return "", BlockedPage
		}
		from.Path, from.RawPath = strings.TrimSuffix(from.Path, "/")+"/"+strings.TrimPrefix(w.at, "/"), ""
	}
	u, err := url.Parse(ref)
	if err != nil {
		return "", BlockedPage
	}
	return from.ResolveReference(u).String(), ""
}
