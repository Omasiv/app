package api

import (
	"io/fs"
	"sort"
	"strings"

	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// maxSuggestions bounds the values suggested for one field.
const maxSuggestions = 200

// maxCachedSuggestions bounds the suggestion cache (sites × collections).
const maxCachedSuggestions = 64

// FieldValues are values already used for one field across a collection,
// most used first, for the editor to suggest (tags, categories, authors).
type FieldValues struct {
	Field  string   `json:"field"`
	Values []string `json:"values"`
}

// SuggestValues lists, for each list-of-text field of the collection, the
// values its entries use, and for each text field, the values two or more
// entries share. Read from the publish branch; no network.
func (s *Service) SuggestValues(siteID, collection string) ([]FieldValues, error) {
	out := []FieldValues{}
	err := s.withSiteRepo(
		siteID,
		"suggest values",
		func(_ *gitsync.Repo, mainRev string, site fs.FS) error {
			key := siteID + "\x00" + mainRev + "\x00" + collection
			s.mu.Lock()
			hit, ok := s.suggest[key]
			s.mu.Unlock()
			if ok {
				out = hit
				return nil
			}
			keep := func() {
				s.mu.Lock()
				if s.suggest == nil || len(s.suggest) >= maxCachedSuggestions {
					s.suggest = map[string][]FieldValues{} // the publish branch moved on: older revisions are stale
				}
				s.suggest[key] = out
				s.mu.Unlock()
			}
			c, err := findCollection(site, collection)
			if err != nil {
				return err
			}
			lists, texts := map[string]bool{}, map[string]bool{}
			var order []string
			for _, f := range c.Fields {
				switch {
				case f.Type == schema.List && (f.Of == schema.String || f.Of == ""):
					lists[f.Name] = true
				case f.Type == schema.String:
					texts[f.Name] = true
				default:
					continue
				}
				order = append(order, f.Name)
			}
			if len(order) == 0 {
				keep()
				return nil
			}
			paths, err := mainEntryPaths(site, c)
			if err != nil {
				return err
			}
			counts := map[string]map[string]int{}
			spelled := map[string]map[string]string{} // case-folded -> first spelling
			add := func(field, v string) {
				v = strings.TrimSpace(v)
				if v == "" || len(v) > 200 {
					return
				}
				if counts[field] == nil {
					counts[field], spelled[field] = map[string]int{}, map[string]string{}
				}
				k := strings.ToLower(v)
				if _, ok := spelled[field][k]; !ok {
					spelled[field][k] = v
				}
				counts[field][k]++
			}
			for _, p := range paths {
				data, err := fs.ReadFile(site, p)
				if err != nil {
					continue
				}
				doc, err := frontmatter.Parse(data)
				if err != nil {
					continue
				}
				fields := doc.Fields()
				for name := range lists {
					if l, ok := fields[name].([]any); ok {
						for _, x := range l {
							if v, ok := x.(string); ok {
								add(name, v)
							}
						}
					} else if v, ok := fields[name].(string); ok {
						add(name, v) // a single tag written as a string
					}
				}
				for name := range texts {
					if v, ok := fields[name].(string); ok && !strings.Contains(v, "\n") {
						add(name, v)
					}
				}
			}
			for _, name := range order {
				type kv struct {
					k string
					n int
				}
				var all []kv
				for k, n := range counts[name] {
					if texts[name] && n < 2 {
						continue // a title, not a shared value
					}
					all = append(all, kv{k, n})
				}
				if len(all) == 0 {
					continue
				}
				sort.Slice(all, func(i, j int) bool {
					if all[i].n != all[j].n {
						return all[i].n > all[j].n
					}
					return all[i].k < all[j].k
				})
				if len(all) > maxSuggestions {
					all = all[:maxSuggestions]
				}
				fv := FieldValues{Field: name}
				for _, x := range all {
					fv.Values = append(fv.Values, spelled[name][x.k])
				}
				out = append(out, fv)
			}
			keep()
			return nil
		},
	)
	return out, err
}
