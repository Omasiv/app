package api

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/omasiv/app/core/frontmatter"
	"github.com/omasiv/app/core/gitsync"
	"github.com/omasiv/app/core/schema"
)

var (
	// ErrReadOnly: the entry can be read but not edited here (JSON frontmatter, MDX).
	ErrReadOnly = errors.New("this entry can be read but not edited here")
	// ErrConflict: the entry or draft changed elsewhere since it was opened; reload it.
	ErrConflict = errors.New("changed elsewhere since it was opened; reload it")
	// ErrExists: a new entry's file already exists.
	ErrExists = errors.New("an entry with this name already exists")
)

// maxEntries bounds how many entries a listing returns.
const maxEntries = 5000

// EntrySummary is one row of a collection's entry list.
type EntrySummary struct {
	Ref       EntryRef `json:"ref"`
	Slug      string   `json:"slug"`
	Title     string   `json:"title"`
	Date      string   `json:"date"`              // as written in the file; "" if none
	HasDraft  bool     `json:"hasDraft"`          // a draft changes this entry
	DraftOnly bool     `json:"draftOnly"`         // a new entry, only in a draft so far
	Pending   string   `json:"pending,omitempty"` // "delete" or "move": a draft deletes or moves the entry
	// Fields holds the entry's scalar and list values the collection's schema
	// declares (not markdown, object or raw fields), strings cut at 200
	// characters and lists at 20 items, for filtering the list.
	Fields   map[string]any `json:"fields"`
	Words    int            `json:"words"`    // words in the body
	EditedAt string         `json:"editedAt"` // RFC 3339 time of the draft's last save; "" for an entry with no draft
}

// EntryList is what ListEntries returns.
type EntryList struct {
	Entries   []EntrySummary `json:"entries"` // newest first; never null
	Truncated bool           `json:"truncated"`
	Rev       string         `json:"rev"` // the publish-branch revision listed
}

// Entry is one entry, opened for editing.
type Entry struct {
	Ref      EntryRef       `json:"ref"`
	Slug     string         `json:"slug"`
	Fields   map[string]any `json:"fields"`
	Keys     []string       `json:"keys"` // field names in file order
	Body     string         `json:"body"`
	Format   Format         `json:"format"`
	Source   string         `json:"source"` // "main" or "draft"
	Base     string         `json:"base"`   // the revision read; pass it back to SaveDraft
	ReadOnly bool           `json:"readOnly"`
	// ReadOnlyReason says why when ReadOnly: "JSON front matter" or "MDX file".
	ReadOnlyReason string `json:"readOnlyReason,omitempty"`
	// Pending is "delete" or "move" when the entry's draft deletes or moves
	// it; the entry is shown as on the publish branch, read-only.
	Pending  string    `json:"pending,omitempty"`
	MovedTo  *EntryRef `json:"movedTo,omitempty"` // where a move takes it
	Warnings []string  `json:"warnings,omitempty"`
}

// draftView is a draft and its files.
type draftView struct {
	info gitsync.DraftInfo
	fs   fs.FS
}

// ListEntries lists a collection's entries at the last synced revision,
// including new entries that exist only in drafts. No network.
func (s *Service) ListEntries(siteID, collection string) (EntryList, error) {
	// A sync or push holds the site's lock over the network; what this device already has
	// should show at once. The last list read is answered while the lock is busy, and the
	// screen reads again when the sync is done.
	if sr, err := s.openRepo(siteID); err == nil && !sr.mu.TryLock() {
		sr.listsMu.Lock()
		last, ok := sr.lists[collection]
		sr.listsMu.Unlock()
		if ok {
			return last, nil
		}
	} else if err == nil {
		sr.mu.Unlock()
	}
	var out EntryList
	err := s.withSiteRepo(
		siteID,
		"list entries",
		func(repo *gitsync.Repo, rev string, site fs.FS) error {
			c, err := findCollection(site, collection)
			if err != nil {
				return err
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			out, err = listEntries(site, c, drafts, maxEntries)
			out.Rev = rev
			if err == nil {
				s.rememberList(siteID, collection, out)
			}
			return err
		},
	)
	return out, err
}

// rememberList keeps the list for ListEntries to answer with while the site's lock is busy.
func (s *Service) rememberList(siteID, collection string, l EntryList) {
	sr, err := s.openRepo(siteID)
	if err != nil {
		return
	}
	sr.listsMu.Lock()
	defer sr.listsMu.Unlock()
	if sr.lists == nil {
		sr.lists = map[string]EntryList{}
	}
	sr.lists[collection] = l
}

// GetEntry opens an entry: from its draft if it has one, else from the
// publish branch, at the last synced revisions. No network.
func (s *Service) GetEntry(siteID string, ref EntryRef) (Entry, error) {
	var out Entry
	err := s.withSiteRepo(
		siteID,
		"get entry",
		func(repo *gitsync.Repo, rev string, site fs.FS) error {
			c, err := findCollection(site, ref.Collection)
			if err != nil {
				return err
			}
			p, err := checkEntryPath(c, ref.Path)
			if err != nil {
				return err
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			src, source, base := site, "main", rev
			var pending, movedTo string
			if d, ok := draftFor(drafts, p); ok {
				src, source, base = d.fs, "draft", d.info.Rev
				if pending, movedTo = pendingIn(d, site, p); pending != "" {
					src = site // show what is being deleted or moved
				}
			}
			out, err = readEntry(c, p, src, source, base)
			if err == nil && pending != "" {
				out.Pending, out.ReadOnly = pending, true
				if movedTo != "" {
					if sc, err := schema.Load(site); err == nil {
						for _, c2 := range sc.Collections {
							if _, err := checkEntryPath(c2, movedTo); err == nil {
								out.MovedTo = &EntryRef{Collection: c2.Name, Path: movedTo}
								break
							}
						}
					}
				}
			}
			return err
		},
	)
	return out, err
}

// findCollection loads the schema and returns the named collection.
func findCollection(site fs.FS, name string) (schema.Collection, error) {
	sch, err := schema.Load(site)
	if err != nil {
		return schema.Collection{}, err
	}
	for _, c := range sch.Collections {
		if c.Name == name {
			return c, nil
		}
	}
	return schema.Collection{}, fmt.Errorf("collection %q: %w", name, ErrNotFound)
}

// draftViews opens every fetched draft's files.
func draftViews(repo *gitsync.Repo) ([]draftView, error) {
	infos, err := repo.ListDrafts()
	if err != nil {
		return nil, err
	}
	return draftViewsOf(repo, infos)
}

// draftViewsOf opens the files of drafts that are already listed.
func draftViewsOf(repo *gitsync.Repo, infos []gitsync.DraftInfo) ([]draftView, error) {
	out := make([]draftView, 0, len(infos))
	for _, d := range infos {
		f, err := repo.FS(d.Rev)
		if err != nil {
			return nil, err
		}
		out = append(out, draftView{info: d, fs: f})
	}
	return out, nil
}

// pendingIn says whether draft d deletes the entry at p ("delete") or moves
// it ("move", to the entry file it adds).
func pendingIn(d draftView, site fs.FS, p string) (pending, movedTo string) {
	if _, err := fs.Stat(d.fs, p); err == nil {
		return "", ""
	}
	for _, t := range d.info.Touched {
		if t == p || !isEntryName(path.Base(t)) {
			continue
		}
		if _, err := fs.Stat(site, t); err == nil {
			continue // changes an existing file
		}
		if _, err := fs.Stat(d.fs, t); err == nil {
			return "move", t
		}
	}
	return "delete", ""
}

// draftFor is the newest draft that changes path p.
func draftFor(drafts []draftView, p string) (draftView, bool) {
	var best draftView
	found := false
	for _, d := range drafts {
		for _, t := range d.info.Touched {
			if t == p && (!found || d.info.When.After(best.info.When)) {
				best, found = d, true
			}
		}
	}
	return best, found
}

// entryFormat maps a file's frontmatter syntax to a schema format; a file
// with no frontmatter takes the collection's.
func entryFormat(f frontmatter.Format, fallback schema.Format) schema.Format {
	switch f {
	case frontmatter.YAML:
		return schema.YAMLFrontmatter
	case frontmatter.TOML:
		return schema.TOMLFrontmatter
	case frontmatter.JSON:
		return schema.JSONFrontmatter
	}
	if fallback == "" {
		return schema.YAMLFrontmatter
	}
	return fallback
}

// listEntries lists collection c of site plus draft-only entries, reading at
// most limit entry files from site.
func listEntries(
	site fs.FS,
	c schema.Collection,
	drafts []draftView,
	limit int,
) (EntryList, error) {
	dir := strings.TrimSuffix(collectionDir(c), "/")
	if dir == "" {
		dir = "."
	}
	var paths []string
	truncated := false
	des, err := fs.ReadDir(site, dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return EntryList{}, err
	}
	// Names only first (one tree read); then the last limit of them, which
	// for dated file names are the newest.
	var cands []fs.DirEntry
	for _, de := range des {
		if (!de.IsDir() && isEntryName(de.Name())) || (de.IsDir() && isFolderName(de.Name())) {
			cands = append(cands, de)
		}
	}
	if len(cands) > limit {
		cands, truncated = cands[len(cands)-limit:], true
	}
	for _, de := range cands {
		name := de.Name()
		if !de.IsDir() {
			paths = append(paths, collectionDir(c)+name)
			continue
		}
		for _, idx := range []string{"index.md", "_index.md"} {
			p := collectionDir(c) + name + "/" + idx
			if _, err := fs.Stat(site, p); err == nil {
				paths = append(paths, p)
				break
			}
		}
	}
	onMain := func(p string) bool { _, err := fs.Stat(site, p); return err == nil }
	entries := []EntrySummary{}
	for _, p := range paths {
		d, hasDraft := draftFor(drafts, p)
		pending := ""
		if hasDraft {
			pending, _ = pendingIn(d, site, p)
		}
		// A row shows what the editor opens: the draft's version, unless the draft deletes or moves the entry.
		src := site
		if hasDraft && pending == "" {
			src = d.fs
		}
		e := summariseIn(src, p, c.Fields)
		e.HasDraft, e.Pending = hasDraft, pending
		if hasDraft {
			e.EditedAt = d.info.When.Format(time.RFC3339)
		}
		entries = append(entries, e)
	}
	// New entries that exist only in a draft.
	seen := map[string]bool{}
	for _, d := range drafts {
		for _, p := range d.info.Touched {
			if seen[p] || onMain(p) {
				continue
			}
			if _, err := checkEntryPath(c, p); err != nil {
				continue
			}
			nd, _ := draftFor(drafts, p)
			if _, err := fs.Stat(nd.fs, p); err != nil {
				continue // the draft deletes it
			}
			seen[p] = true
			e := summariseIn(nd.fs, p, c.Fields)
			e.HasDraft, e.DraftOnly = true, true
			e.EditedAt = nd.info.When.Format(time.RFC3339)
			entries = append(entries, e)
		}
	}
	for i := range entries {
		entries[i].Ref.Collection = c.Name
	}
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].Date != entries[j].Date {
			return entries[i].Date > entries[j].Date
		}
		return strings.ToLower(entries[i].Title) < strings.ToLower(entries[j].Title)
	})
	return EntryList{Entries: entries, Truncated: truncated}, nil
}

// summarise reads an entry file's title and date. A file that cannot be read
// or parsed is still listed, titled by its slug.
func summarise(site fs.FS, p string) EntrySummary { return summariseIn(site, p, nil) }

// summariseIn is summarise that also fills Fields (for the schema fields given) and Words.
func summariseIn(site fs.FS, p string, schemaFields []schema.Field) EntrySummary {
	e := EntrySummary{Ref: EntryRef{Path: p}, Slug: entrySlug(p), Fields: map[string]any{}}
	e.Title = e.Slug
	data, err := fs.ReadFile(site, p)
	if err != nil {
		return e
	}
	doc, err := frontmatter.Parse(data)
	if err != nil {
		return e
	}
	f := doc.Fields()
	if t := firstText(f, "title", "name", "heading"); t != "" {
		e.Title = t
	}
	e.Date = firstText(f, "date", "pubDate", "published", "publishDate")
	e.Words = len(strings.Fields(string(doc.Body())))
	for _, sf := range schemaFields {
		if v, ok := f[sf.Name]; ok && listable(sf) {
			if cut, ok := cutValue(v); ok {
				e.Fields[sf.Name] = cut
			}
		}
	}
	return e
}

// listable says whether a field's value is shown in list rows: scalars and lists of scalars.
func listable(f schema.Field) bool {
	switch f.Type {
	case schema.String,
		schema.Text,
		schema.Number,
		schema.Boolean,
		schema.Date,
		schema.DateTime,
		schema.Select,
		schema.Image,
		schema.Relation,
		schema.Ref:
		return true
	case schema.List:
		return f.Of != schema.Object && f.Of != schema.Markdown && f.Of != schema.Raw &&
			f.Of != schema.List
	}
	return false
}

const (
	maxFieldText  = 200
	maxFieldItems = 20
)

// cutValue shortens strings and lists for a list row; values that are not
// scalars or lists of scalars are left out.
func cutValue(v any) (any, bool) {
	switch x := v.(type) {
	case nil:
		return nil, false // an empty YAML value
	case string:
		if r := []rune(x); len(r) > maxFieldText {
			return string(r[:maxFieldText]), true
		}
		return x, true
	case bool, int, int64, float64, uint64:
		return x, true
	case []any:
		out := make([]any, 0, len(x))
		for _, it := range x {
			if len(out) == maxFieldItems {
				break
			}
			c, ok := cutValue(it)
			if _, nested := it.([]any); !ok || nested || it == nil {
				continue
			}
			out = append(out, c)
		}
		return out, true
	}
	return fmt.Sprint(v), true
}

// firstText is the first of keys present with a scalar value, as text.
func firstText(f map[string]any, keys ...string) string {
	for _, k := range keys {
		switch v := f[k].(type) {
		case string:
			if v != "" {
				return v
			}
		case nil, map[string]any, []any:
		default:
			return fmt.Sprint(v)
		}
	}
	return ""
}
