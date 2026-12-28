package maps

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/links"
	"github.com/Omasiv/app/core/schema"
)

// SiteEntries is what was read from the sites of a map (ADR 0143). It is read before the write that uses it.
type SiteEntries struct {
	// Entries holds every entry of each site that was read, by the site's id.
	Entries map[string][]EntryInput
	// Skipped says why each of the other sites was not read, such as `"Blog" can't be read now`, by the site's id.
	Skipped map[string]string
}

// ScopeOf returns what a map is drawn from.
func ScopeOf(ctx context.Context, s Store, id string) (Scope, error) {
	f, err := readMapFiles(ctx, s, id)
	if err != nil {
		return Scope{}, err
	}
	p, err := parseFiles(id, f)
	if err != nil {
		return Scope{}, err
	}
	return normalizeScope(p.m.Scope), nil
}

// inputs is what discovery reads for scope. skipped is why a site of the scope was not read. Discovery must not run then,
// because it would take that site's entries off the map.
func inputs(ctx context.Context, s Store, scope Scope) (in Inputs, skipped []string, err error) {
	if in, err = s.Library(ctx); err != nil {
		return in, nil, err
	}
	sites := s.Sites()
	seen := map[string]bool{}
	for _, site := range scope.Sites {
		if seen[site.SiteID] {
			continue
		}
		seen[site.SiteID] = true
		if why, ok := sites.Skipped[site.SiteID]; ok {
			// Several sites can be missing for one reason, which is said once.
			if !slices.Contains(skipped, why) {
				skipped = append(skipped, why)
			}
			continue
		}
		entries, ok := sites.Entries[site.SiteID]
		if !ok {
			// The scope was changed after the sites were read.
			return in, nil, ErrStale
		}
		in.Entries = append(in.Entries, entries...)
	}
	return in, skipped, nil
}

// skippedError refuses a change that needs a site that was not read. Its words are for the user.
type skippedError struct{ why []string }

func (e skippedError) Error() string { return strings.Join(e.why, ". ") + "." }
func (e skippedError) Unwrap() error { return ErrInvalid }

// ReadSite returns every entry of a site as snap shows it, with the drafts. Files that are not on this device yet are
// fetched.
func ReadSite(snap content.Snapshot, siteID string) ([]EntryInput, error) {
	// The scan reads, and fetches, every entry.
	idx, err := links.Scan(snap)
	if err != nil {
		return nil, err
	}
	sch, err := schema.Load(snap.Main)
	if err != nil {
		return nil, err
	}
	var out []EntryInput
	for _, c := range sch.Collections {
		list, err := content.Entries(snap, c, 0)
		if err != nil {
			return nil, err
		}
		if list.Truncated {
			return nil, fmt.Errorf("maps: collection %q has more entries than a map reads", c.Name)
		}
		for _, sum := range list.Entries {
			p := sum.Ref.Path
			e, err := content.Open(snap, c, p)
			if err != nil {
				return nil, err
			}
			item := EntryInput{
				SiteID: siteID, Path: p, Title: sum.Title, Collection: c.Name, Tags: stringValues(e.Fields["tags"]),
			}
			for _, l := range idx.Outgoing(p) {
				switch {
				case l.Kind == "internal" && l.Target != nil:
					item.Links = append(item.Links, l.Target.Path)
				case l.Kind == "external":
					item.External = append(item.External, l.URL)
				}
			}
			for _, f := range c.Fields {
				if f.Type == schema.Relation || (f.Type == schema.List && f.Of == schema.Relation) {
					// One that names nothing on the map is dropped by discovery.
					item.Relations = append(item.Relations, stringValues(e.Fields[f.Name])...)
				}
			}
			out = append(out, item)
		}
	}
	return out, nil
}

// stringValues returns the non-empty strings of v, which is one string or a list of them.
func stringValues(v any) []string {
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
