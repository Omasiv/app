package schema

import "gopkg.in/yaml.v3"

// ListView sets up a collection's entry list. It has the shape of Pages CMS's
// view block, so the same settings read from .pages.yml and are written to
// omasiv.yml unchanged.
type ListView struct {
	Fields  []string     `json:"fields,omitempty"`  // columns shown, in order; empty = the tags
	Sort    []string     `json:"sort,omitempty"`    // columns a reader may sort by; empty = all
	Search  []string     `json:"search,omitempty"`  // fields the search box matches, besides the title
	Default *ListDefault `json:"default,omitempty"` // the order the list opens in
}

// ListDefault is the order a list opens in: a column name, and "asc" or "desc".
type ListDefault struct {
	Sort  string `json:"sort,omitempty"`
	Order string `json:"order,omitempty"`
}

// listOrders are the directions a view default may name.
var listOrders = map[string]bool{"asc": true, "desc": true}

// isEmpty reports whether v sets nothing; a nil view is empty.
func (v *ListView) isEmpty() bool {
	return v == nil || len(v.Fields)+len(v.Sort)+len(v.Search) == 0 &&
		(v.Default == nil || v.Default.Sort == "" && v.Default.Order == "")
}

// readView reads the view block of a collection named name, whose fields are
// fields. Built-in columns (title, state, date) are always valid. With strict
// set, a name that is not a column is an error. Otherwise it is a warning and
// is dropped: Pages CMS configs name fields this app has no editor for.
func readView(n *yaml.Node, name string, fields []Field, strict bool, w *walk) (*ListView, error) {
	v := get(n, "view")
	if v == nil || v.ShortTag() == "!!null" {
		return nil, nil
	}
	if !isMap(v) {
		return nil, at(v, `"view" must be a mapping`)
	}
	known := map[string]bool{"title": true, "state": true, "date": true}
	for _, f := range fields {
		known[f.Name] = true
	}
	// names reads a list of column names under key.
	names := func(key string) ([]string, error) {
		items, err := seq(v, key)
		if err != nil {
			return nil, err
		}
		var out []string
		for _, it := range items {
			switch {
			case it.Kind != yaml.ScalarNode:
				if strict {
					return nil, at(it, "a view %s entry must be a field name", key)
				}
				w.warnf(
					"collection %q: view %s has an entry that is not a field name; left out",
					name,
					key,
				)
			case !known[it.Value]:
				if strict {
					return nil, at(
						it,
						"view %s names %q, which is not a field of this collection",
						key,
						it.Value,
					)
				}
				w.warnf(
					"collection %q: view %s names %q, which is not a field; left out",
					name,
					key,
					it.Value,
				)
			default:
				out = append(out, it.Value)
			}
		}
		return out, nil
	}
	out := &ListView{}
	var err error
	if out.Fields, err = names("fields"); err != nil {
		return nil, err
	}
	if out.Sort, err = names("sort"); err != nil {
		return nil, err
	}
	if out.Search, err = names("search"); err != nil {
		return nil, err
	}
	if d := get(v, "default"); d != nil && d.ShortTag() != "!!null" {
		if !isMap(d) {
			return nil, at(d, `view "default" must be a mapping`)
		}
		var ld ListDefault
		if ld.Sort, err = str(d, "sort"); err != nil {
			return nil, err
		}
		if ld.Order, err = str(d, "order"); err != nil {
			return nil, err
		}
		if ld.Sort != "" && !known[ld.Sort] {
			if strict {
				return nil, at(
					d,
					"view default sort names %q, which is not a field of this collection",
					ld.Sort,
				)
			}
			w.warnf(
				"collection %q: view default sort names %q, which is not a field; left out",
				name,
				ld.Sort,
			)
			ld.Sort = ""
		}
		if ld.Order != "" && !listOrders[ld.Order] {
			if strict {
				return nil, at(d, `view default order must be "asc" or "desc"`)
			}
			w.warnf(
				"collection %q: view default order %q is not asc or desc; left out",
				name,
				ld.Order,
			)
			ld.Order = ""
		}
		if ld.Sort != "" || ld.Order != "" {
			out.Default = &ld
		}
	}
	if out.isEmpty() {
		return nil, nil
	}
	return out, nil
}

// viewNode renders a view block for omasiv.yml, with only the parts that are set.
func viewNode(v *ListView) *yaml.Node {
	m := &yaml.Node{Kind: yaml.MappingNode}
	for _, p := range []struct {
		key   string
		names []string
	}{{"fields", v.Fields}, {"sort", v.Sort}, {"search", v.Search}} {
		if len(p.names) == 0 {
			continue
		}
		list := &yaml.Node{Kind: yaml.SequenceNode}
		for _, s := range p.names {
			list.Content = append(list.Content, scalar(s))
		}
		pair(m, p.key, list)
	}
	if d := v.Default; d != nil && (d.Sort != "" || d.Order != "") {
		dm := &yaml.Node{Kind: yaml.MappingNode}
		if d.Sort != "" {
			pair(dm, "sort", scalar(d.Sort))
		}
		if d.Order != "" {
			pair(dm, "order", scalar(d.Order))
		}
		pair(m, "default", dm)
	}
	return m
}
