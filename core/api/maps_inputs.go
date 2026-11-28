package api

import (
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/maps"
	"github.com/webxsid/pressroom/core/notes"
	"github.com/webxsid/pressroom/core/schema"
)

// noteLinkRef matches a relative link whose target ends in a note's file name.
var noteLinkRef = regexp.MustCompile(`(?:^|/)([0-9a-f]{32})\.md$`)

// mapSiteScan is linkInputs that also keeps the entry listings, which map
// discovery needs for titles, tags and relations. Offline: last synced revision.
func (s *Service) mapSiteScan(siteID string) (linkScan, schema.Schema, []EntryList, error) {
	var (
		scan  linkScan
		sch   schema.Schema
		lists []EntryList
	)
	err := s.withSiteRepo(siteID, "map inputs", func(_ *gitsync.Repo, _ string, site fs.FS) error {
		var err error
		if sch, err = schema.Load(site); err != nil {
			return err
		}
		lists = make([]EntryList, len(sch.Collections))
		for i, c := range sch.Collections {
			if lists[i], err = listEntries(site, c, nil, maxEntries); err != nil {
				return err
			}
		}
		scan = scanLinks(site, sch, lists)
		return nil
	})
	return scan, sch, lists, err
}

// mapInputs gathers what map discovery reads for scope, from last synced
// revisions and the local Library only; it makes no network calls. Entries
// come from the scoped collections of each scoped site. Notes and saved items
// are read only when scope asks for them, and then a missing Library is
// returned as ErrNoLibrary. A site that is gone or cannot be read is a warning
// naming it, and is skipped. Titles holds the live title of every gathered
// entry, note and saved item.
func (s *Service) mapInputs(scope maps.Scope) (maps.Inputs, maps.Titles, []string, error) {
	in, titles, _, warnings, err := s.mapGather(scope)
	return in, titles, warnings, err
}

// mapGather is mapInputs that also reports which sites were scanned and the
// title of every entry in them, whatever collection it is in, so a node of an
// out-of-scope collection is not mistaken for a deleted one.
func (s *Service) mapGather(
	scope maps.Scope,
) (maps.Inputs, maps.Titles, *mapScan, []string, error) {
	in := maps.Inputs{}
	titles := maps.Titles{}
	scan := &mapScan{sites: map[string]bool{}, entries: maps.Titles{}}
	warnings := []string{}
	seen := map[string]bool{}
	for _, ss := range scope.Sites {
		if seen[ss.SiteID] {
			continue
		}
		seen[ss.SiteID] = true
		links, sch, lists, err := s.mapSiteScan(ss.SiteID)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("site %s skipped: %v", ss.SiteID, err))
			continue
		}
		scan.sites[ss.SiteID] = true
		for _, l := range lists {
			for _, e := range l.Entries {
				scan.entries[maps.EntryKey(ss.SiteID, e.Ref.Path)] = e.Title
			}
		}
		entries := siteEntries(ss, sch, lists, links)
		for _, e := range entries {
			titles[maps.EntryKey(e.SiteID, e.Path)] = e.Title
		}
		in.Entries = append(in.Entries, entries...)
	}

	if scope.Library.Notes {
		list, err := s.ListNotes()
		if err != nil {
			return maps.Inputs{}, maps.Titles{}, nil, warnings, err
		}
		valid := make(map[string]bool, len(list.Notes))
		for _, n := range list.Notes {
			valid[n.ID] = true
		}
		for _, sum := range list.Notes {
			if sum.ID == notes.ScratchpadID {
				continue
			}
			note, err := s.GetNote(sum.ID)
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("note %s skipped: %v", sum.ID, err))
				continue
			}
			links, urls := noteRefs(note.Body, valid)
			in.Notes = append(in.Notes, maps.NoteInput{
				ID:    sum.ID,
				Title: note.Title,
				Tags:  note.Tags,
				Links: links,
				URLs:  urls,
			})
			titles[maps.NoteKey(sum.ID)] = note.Title
		}
	}

	if scope.Library.Saved {
		items, err := s.ListSaved()
		if err != nil {
			return maps.Inputs{}, maps.Titles{}, nil, warnings, err
		}
		for _, it := range items {
			in.Saved = append(in.Saved, maps.SavedInput{ID: it.ID, Title: it.Title, URL: it.URL})
			titles[maps.SavedKey(it.ID)] = it.Title
		}
	}
	return in, titles, scan, warnings, nil
}

// siteEntries turns the scanned entries of one scoped site into discovery
// inputs, for the collections the scope selects.
func siteEntries(
	ss maps.SiteScope,
	sch schema.Schema,
	lists []EntryList,
	scan linkScan,
) []maps.EntryInput {
	links := map[string][]string{}
	for _, l := range scan.Edges {
		if l.Target != nil {
			links[l.Ref.Path] = append(links[l.Ref.Path], maps.EntryKey(ss.SiteID, l.Target.Path))
		}
	}
	external := map[string][]string{}
	for _, l := range scan.External {
		external[l.Ref.Path] = append(external[l.Ref.Path], l.URL)
	}
	// exists holds the entry paths of each collection, for relation targets.
	exists := map[string]map[string]bool{}
	for i, c := range sch.Collections {
		if i < len(lists) {
			set := map[string]bool{}
			for _, e := range lists[i].Entries {
				set[e.Ref.Path] = true
			}
			exists[c.Name] = set
		}
	}

	var out []maps.EntryInput
	for i, c := range sch.Collections {
		if i >= len(lists) ||
			(len(ss.Collections) > 0 && !slices.Contains(ss.Collections, c.Name)) {
			continue
		}
		for _, sum := range lists[i].Entries {
			p := sum.Ref.Path
			e := maps.EntryInput{
				SiteID:     ss.SiteID,
				Path:       p,
				Title:      sum.Title,
				Collection: c.Name,
				Tags:       tagValues(sum.Fields["tags"]),
				Links:      distinct(links[p]),
				External:   distinct(external[p]),
			}
			for _, f := range c.Fields {
				if f.Type != schema.Relation &&
					!(f.Type == schema.List && f.Of == schema.Relation) {
					continue
				}
				for _, v := range relationValues(sum.Fields[f.Name]) {
					if exists[f.To][v] {
						e.Relations = append(e.Relations, maps.EntryKey(ss.SiteID, v))
					}
				}
			}
			e.Relations = distinct(e.Relations)
			out = append(out, e)
		}
	}
	return out
}

// tagValues reads an entry's tags field: a list of strings, or one string.
func tagValues(v any) []string {
	var out []string
	add := func(s string) {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	switch t := v.(type) {
	case string:
		add(t)
	case []string:
		for _, s := range t {
			add(s)
		}
	case []any:
		for _, x := range t {
			if s, ok := x.(string); ok {
				add(s)
			}
		}
	}
	return out
}

// noteRefs reads a note body's links: note IDs (valid ones only) from relative
// links to <id>.md, and absolute http(s) URLs.
func noteRefs(body string, valid map[string]bool) (links, urls []string) {
	for _, rl := range extractLinks(body) {
		u := strings.TrimSpace(rl.URL)
		if l := strings.ToLower(u); strings.HasPrefix(l, "http://") ||
			strings.HasPrefix(l, "https://") {
			urls = append(urls, u)
			continue
		}
		p := u
		if i := strings.IndexAny(p, "#?"); i >= 0 {
			p = p[:i]
		}
		if m := noteLinkRef.FindStringSubmatch(p); m != nil && valid[m[1]] {
			links = append(links, m[1])
		}
	}
	return distinct(links), distinct(urls)
}

// distinct returns the non-empty strings of in once each, in first-seen order.
func distinct(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
