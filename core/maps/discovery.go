package maps

import (
	"fmt"
	"strings"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/links"
	"github.com/Omasiv/app/core/schema"
)

// titlesOf is the live title of every entry of every collection, keyed by node key.
func titlesOf(snap content.Snapshot) (Titles, error) {
	sch, err := schema.Load(snap.Main)
	if err != nil {
		return nil, err
	}
	titles := Titles{}
	for _, c := range sch.Collections {
		list, err := content.Entries(snap, c, 0)
		if err != nil {
			return nil, err
		}
		if list.Truncated {
			return nil, fmt.Errorf("maps: collection %q has more entries than a map reads", c.Name)
		}
		for _, sum := range list.Entries {
			titles[EntryKey(sum.Ref.Path)] = sum.Title
		}
	}
	return titles, nil
}

// gather is what discovery reads for scope, from the site as snap shows it (drafts applied), and the live titles of every
// entry. Every collection is read, so a node whose entry is gone is known to be missing, while an entry outside the scope
// is not mistaken for a deleted one.
func gather(snap content.Snapshot, scope Scope) (Inputs, Titles, error) {
	sch, err := schema.Load(snap.Main)
	if err != nil {
		return Inputs{}, nil, err
	}
	idx, err := links.Scan(snap)
	if err != nil {
		return Inputs{}, nil, err
	}
	type listed struct {
		c    schema.Collection
		sum  content.Summary
		inOK bool
	}
	var all []listed
	titles := Titles{}
	for _, c := range sch.Collections {
		list, err := content.Entries(snap, c, 0)
		if err != nil {
			return Inputs{}, nil, err
		}
		if list.Truncated {
			return Inputs{}, nil, fmt.Errorf("maps: collection %q has more entries than a map reads", c.Name)
		}
		for _, sum := range list.Entries {
			titles[EntryKey(sum.Ref.Path)] = sum.Title
			all = append(all, listed{c: c, sum: sum, inOK: inCollections(scope.Collections, c.Name)})
		}
	}
	var in Inputs
	for _, l := range all {
		if !l.inOK {
			continue
		}
		e, err := content.Open(snap, l.c, l.sum.Ref.Path)
		if err != nil {
			return Inputs{}, nil, err
		}
		item := EntryInput{
			Path:       l.sum.Ref.Path,
			Title:      l.sum.Title,
			Collection: l.c.Name,
			Tags:       tagValues(e.Fields["tags"]),
		}
		for _, out := range idx.Outgoing(l.sum.Ref.Path) {
			switch out.Kind {
			case "internal":
				if out.Target != nil {
					item.Links = append(item.Links, out.Target.Path)
				}
			case "external":
				item.External = append(item.External, out.URL)
			}
		}
		for _, f := range l.c.Fields {
			isRelation := f.Type == schema.Relation || (f.Type == schema.List && f.Of == schema.Relation)
			if !isRelation {
				continue
			}
			for _, v := range relationValues(e.Fields[f.Name]) {
				if _, ok := titles[EntryKey(v)]; ok {
					item.Relations = append(item.Relations, v)
				}
			}
		}
		in.Entries = append(in.Entries, item)
	}
	return in, titles, nil
}

// tagValues reads an entry's tags field: a list of strings, or one string.
func tagValues(v any) []string {
	return stringValues(v)
}

// relationValues reads a relation field: one path, or a list of paths.
func relationValues(v any) []string {
	return stringValues(v)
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
