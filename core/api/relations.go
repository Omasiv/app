package api

import (
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/webxsid/pressroom/core/datafile"
)

// Option is one choice for a relation or ref field.
type Option struct {
	Value string `json:"value"` // what is stored: an entry's path, or a key in a data file
	Label string `json:"label"` // what the editor shows
}

// RelationOptions lists the entries of a collection as choices for a relation
// field: the value is the entry's repository path, the label its title,
// sorted by label. It reads the last synced revision; entries that exist only
// in a draft are not offered.
func (s *Service) RelationOptions(siteID, collection string) ([]Option, error) {
	out := []Option{}
	err := s.withSiteFS(siteID, "relation options", func(site fs.FS) error {
		c, err := findCollection(site, collection)
		if err != nil {
			return err
		}
		list, err := listEntries(site, c, nil, maxEntries)
		if err != nil {
			return err
		}
		for _, e := range list.Entries {
			out = append(out, Option{Value: e.Ref.Path, Label: e.Title})
		}
		sort.SliceStable(
			out,
			func(i, j int) bool { return strings.ToLower(out[i].Label) < strings.ToLower(out[j].Label) },
		)
		return nil
	})
	return out, err
}

// DataRefOptions lists the records of a data file as choices for a ref field.
// key is the top-level key that holds the records, or "" for the file itself.
// Records are either a mapping (each key is a record, in file order when they
// are at the top level, else sorted) or a list whose items are mappings with
// an "id", "slug" or "key", or plain strings. The label is the record's
// "name", "title" or "label", else its key; a key whose value is a string is
// labelled with it. Anything else yields no options.
func (s *Service) DataRefOptions(siteID, file, key string) ([]Option, error) {
	if file == "" || !fs.ValidPath(file) || strings.Contains(file, `\`) {
		return nil, fmt.Errorf("%q is not a file in the site", file)
	}
	out := []Option{}
	err := s.withSiteFS(siteID, "data options", func(site fs.FS) error {
		src, err := fs.ReadFile(site, file)
		if errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("file %s: %w", file, ErrNotFound)
		}
		if err != nil {
			return err
		}
		d, err := datafile.Open(file, src, "")
		if err != nil {
			return err
		}
		fields := d.Fields()
		var records any = fields
		order := d.Keys()
		if key != "" {
			records, order = fields[key], nil
		}
		out = append(out, recordOptions(records, order)...)
		return nil
	})
	return out, err
}

func recordOptions(records any, order []string) []Option {
	opts := []Option{}
	label := func(m map[string]any, fallback string) string {
		for _, k := range []string{"name", "title", "label"} {
			if v, ok := m[k].(string); ok && v != "" {
				return v
			}
		}
		return fallback
	}
	switch r := records.(type) {
	case map[string]any:
		if len(order) == 0 {
			for k := range r {
				order = append(order, k)
			}
			sort.Strings(order)
		}
		for _, k := range order {
			switch v := r[k].(type) {
			case map[string]any:
				opts = append(opts, Option{Value: k, Label: label(v, k)})
			case string: // an id with its label
				opts = append(opts, Option{Value: k, Label: v})
			}
		}
	case []any:
		for _, item := range r {
			switch it := item.(type) {
			case string:
				if it != "" {
					opts = append(opts, Option{Value: it, Label: it})
				}
			case map[string]any:
				for _, k := range []string{"id", "slug", "key"} {
					if v, ok := it[k].(string); ok && v != "" {
						opts = append(opts, Option{Value: v, Label: label(it, v)})
						break
					}
				}
			}
		}
	}
	if len(opts) > maxEntries {
		opts = opts[:maxEntries]
	}
	return opts
}
