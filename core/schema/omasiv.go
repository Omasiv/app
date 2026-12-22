package schema

import "gopkg.in/yaml.v3"

// ParseOmasiv reads our own config format (spec/omasiv.schema.json).
// Keys it does not know are ignored, so newer files still load.
func ParseOmasiv(data []byte) (Schema, error) {
	s := Schema{Source: SourceOmasiv, Collections: []Collection{}}
	w := &walk{}
	root, err := parseYAMLMap(data)
	if err != nil {
		return Schema{}, err
	}
	if v := get(root, "version"); v == nil || v.Kind != yaml.ScalarNode || v.Value != "1" {
		line := 1
		if v != nil {
			line = v.Line
		}
		return Schema{}, at(
			&yaml.Node{Line: line},
			"\"version: 1\" is required; this app reads version 1 only",
		)
	}
	if s.Media, err = omasivMedia(root); err != nil {
		return Schema{}, err
	}
	if s.Public, err = omasivPublic(root); err != nil {
		return Schema{}, err
	}
	items, err := seq(root, "collections")
	if err != nil {
		return Schema{}, err
	}
	for _, n := range items {
		if !isMap(n) {
			return Schema{}, at(n, "a collection must be a mapping with name, path and fields")
		}
		c := Collection{}
		if c.Name, err = str(n, "name"); err != nil {
			return Schema{}, err
		}
		if c.Name == "" {
			return Schema{}, at(n, "a collection needs a name")
		}
		if c.Label, err = str(n, "label"); err != nil {
			return Schema{}, err
		}
		if c.Icon, err = str(n, "icon"); err != nil {
			return Schema{}, err
		}
		if c.Path, err = str(n, "path"); err != nil {
			return Schema{}, err
		}
		if c.Filename, err = str(n, "filename"); err != nil {
			return Schema{}, err
		}
		if c.URL, err = str(n, "url"); err != nil {
			return Schema{}, err
		}
		format, err := str(n, "format")
		if err != nil {
			return Schema{}, err
		}
		switch c.Format = Format(format); c.Format {
		case "", YAMLFrontmatter, TOMLFrontmatter, JSONFrontmatter:
		default:
			return Schema{}, at(get(n, "format"), "unknown format %q", format)
		}
		if get(n, "fields") == nil {
			return Schema{}, at(n, "collection %q needs fields", c.Name)
		}
		if c.Fields, err = omasivFields(n, 1, w); err != nil {
			return Schema{}, err
		}
		if c.View, err = readView(n, c.Name, c.Fields, true, w); err != nil {
			return Schema{}, err
		}
		finishCollection(&c)
		s.Collections = append(s.Collections, c)
	}
	files, err := seq(root, "files")
	if err != nil {
		return Schema{}, err
	}
	for _, n := range files {
		f, err := omasivFile(n, w)
		if err != nil {
			return Schema{}, err
		}
		s.Files = append(s.Files, f)
	}
	s.Warnings = append(s.Warnings, w.warnings...)
	if err := s.Validate(); err != nil {
		return Schema{}, err
	}
	return s, nil
}

func omasivFields(parent *yaml.Node, depth int, w *walk) ([]Field, error) {
	if err := w.enter(parent, depth); err != nil {
		return nil, err
	}
	items, err := seq(parent, "fields")
	if err != nil {
		return nil, err
	}
	fields := make([]Field, 0, len(items))
	for _, n := range items {
		if !isMap(n) {
			return nil, at(n, "a field must be a mapping with name and type")
		}
		if err := w.count(n); err != nil {
			return nil, err
		}
		f := Field{}
		if f.Name, err = str(n, "name"); err != nil {
			return nil, err
		}
		if f.Name == "" {
			return nil, at(n, "a field needs a name")
		}
		if f.Label, err = str(n, "label"); err != nil {
			return nil, err
		}
		typ, err := str(n, "type")
		if err != nil {
			return nil, err
		}
		if typ == "" {
			return nil, at(n, "field %q needs a type", f.Name)
		}
		if f.Type = FieldType(typ); !fieldTypes[f.Type] {
			return nil, at(get(n, "type"), "field %q: unknown type %q", f.Name, typ)
		}
		if f.Required, err = boolean(n, "required", false); err != nil {
			return nil, err
		}
		if f.Min, err = number(n, "min"); err != nil {
			return nil, err
		}
		if f.Max, err = number(n, "max"); err != nil {
			return nil, err
		}
		if f.Pattern, err = str(n, "pattern"); err != nil {
			return nil, err
		}
		if f.Unique, err = boolean(n, "unique", false); err != nil {
			return nil, err
		}
		if f.Message, err = str(n, "message"); err != nil {
			return nil, err
		}
		options, err := seq(n, "options")
		if err != nil {
			return nil, err
		}
		for _, o := range options {
			if o.Kind != yaml.ScalarNode {
				return nil, at(o, "field %q: options must be plain values", f.Name)
			}
			f.Options = append(f.Options, o.Value)
		}
		if f.Media, err = str(n, "media"); err != nil {
			return nil, err
		}
		if f.To, err = str(n, "to"); err != nil {
			return nil, err
		}
		if f.File, err = str(n, "file"); err != nil {
			return nil, err
		}
		if f.Key, err = str(n, "key"); err != nil {
			return nil, err
		}
		of, err := str(n, "of")
		if err != nil {
			return nil, err
		}
		f.Of = FieldType(of)
		if get(n, "fields") != nil {
			if f.Fields, err = omasivFields(n, depth+1, w); err != nil {
				return nil, err
			}
		}
		fields = append(fields, f)
	}
	return fields, nil
}
