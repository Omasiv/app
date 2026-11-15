package schema

import (
	"path"
	"strings"

	"gopkg.in/yaml.v3"
)

// Pages CMS names new files by date unless the config says otherwise.
const pagesCMSFilename = "{year}-{month}-{day}-{primary}.md"

// ParsePagesCMS reads a Pages CMS config (.pages.yml). Single-file entries
// and field types we have no editor for are kept out of the way with a
// warning instead of failing the load.
func ParsePagesCMS(data []byte) (Schema, error) {
	s := Schema{Source: SourcePagesCMS, Collections: []Collection{}}
	w := &walk{}
	root, err := parseYAMLMap(data)
	if err != nil {
		return Schema{}, err
	}
	items, err := seq(root, "content")
	if err != nil {
		return Schema{}, err
	}
	for _, n := range items {
		if !isMap(n) {
			return Schema{}, at(n, "a content entry must be a mapping with name, type and path")
		}
		c := Collection{}
		if c.Name, err = str(n, "name"); err != nil {
			return Schema{}, err
		}
		if c.Name == "" {
			return Schema{}, at(n, "a content entry needs a name")
		}
		kind, err := str(n, "type")
		if err != nil {
			return Schema{}, err
		}
		if kind == "file" {
			w.warnf("%q is a single file, which is not supported yet; skipped", c.Name)
			continue
		}
		if c.Label, err = str(n, "label"); err != nil {
			return Schema{}, err
		}
		if c.Path, err = str(n, "path"); err != nil {
			return Schema{}, err
		}
		if c.Path == "" {
			return Schema{}, at(n, "collection %q needs a path", c.Name)
		}
		if c.Filename, err = str(n, "filename"); err != nil {
			return Schema{}, err
		}
		if c.Filename == "" {
			c.Filename = pagesCMSFilename
		}
		c.Filename = strings.ReplaceAll(c.Filename, "{primary}", "{slug}")
		format, err := str(n, "format")
		if err != nil {
			return Schema{}, err
		}
		if format == "" {
			// With no format, Pages CMS goes by the file extension.
			switch strings.ToLower(path.Ext(c.Filename)) {
			case ".yml", ".yaml":
				format = "yaml"
			case ".json":
				format = "json"
			case ".toml":
				format = "toml"
			}
		}
		switch Format(format) {
		case "", YAMLFrontmatter, TOMLFrontmatter, JSONFrontmatter:
			c.Format = Format(format)
		default:
			w.warnf("collection %q stores data files (format %q), which is not supported yet; skipped", c.Name, format)
			continue
		}
		if c.Fields, err = pagesCMSFields(n, c.Name, 1, w); err != nil {
			return Schema{}, err
		}
		finishCollection(&c)
		w.checkFilename(c)
		s.Collections = append(s.Collections, c)
	}
	s.Warnings = w.warnings
	if err := s.Validate(); err != nil {
		return Schema{}, err
	}
	return s, nil
}

func pagesCMSFields(parent *yaml.Node, where string, depth int, w *walk) ([]Field, error) {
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
		if f.Required, err = boolean(n, "required", false); err != nil {
			return nil, err
		}
		typ, err := str(n, "type")
		if err != nil {
			return nil, err
		}
		options := get(n, "options")
		switch typ {
		case "":
			f.Type = Raw
			w.warnf("%s: field %q has no type; shown as raw YAML", where, f.Name)
		case "string":
			f.Type = String
		case "text", "number", "boolean", "image":
			f.Type = FieldType(typ)
		case "rich-text", "code":
			f.Type = Markdown
		case "date":
			f.Type = Date
			if withTime, _ := boolean(options, "time", false); withTime {
				f.Type = DateTime
			}
		case "select":
			f.Type = Select
			values, err := seq(options, "values")
			if err != nil {
				return nil, err
			}
			if f.Options, err = optionValues(values); err != nil {
				return nil, err
			}
			// A select that takes several values stores a list.
			if multiple, _ := boolean(options, "multiple", false); multiple {
				f.Type, f.Of = List, Select
			}
		case "object":
			f.Type = Object
			if f.Fields, err = pagesCMSFields(n, where+"."+f.Name, depth+1, w); err != nil {
				return nil, err
			}
		default:
			f.Type = Raw
			w.warnf("%s: field %q has type %q, which has no editor yet; shown as raw YAML", where, f.Name, typ)
		}
		// "list: true" (or a mapping of list options) makes any type a list of it.
		if l := get(n, "list"); l != nil && (isMap(l) || l.Value == "true") && f.Type != List {
			f.Of, f.Type = f.Type, List
		}
		if depth == 1 {
			w.body(&f, where)
		}
		fields = append(fields, f)
	}
	return fields, nil
}

// optionValues reads select options written as plain values or as
// {value, label} mappings.
func optionValues(items []*yaml.Node) ([]string, error) {
	var out []string
	for _, o := range items {
		switch {
		case o.Kind == yaml.ScalarNode:
			out = append(out, o.Value)
		case isMap(o):
			v, err := str(o, "value")
			if err != nil {
				return nil, err
			}
			if v == "" {
				return nil, at(o, "an option needs a value")
			}
			out = append(out, v)
		default:
			return nil, at(o, "an option must be a value or a {value, label} mapping")
		}
	}
	return out, nil
}
