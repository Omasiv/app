package schema

import (
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

var decapToken = regexp.MustCompile(`\{\{\s*([^{}]*?)\s*\}\}`)

// ParseDecap reads a Decap CMS (formerly Netlify CMS) or Sveltia CMS
// config.yml. Only folder collections become collections; file collections
// and widgets we have no editor for get a warning.
func ParseDecap(data []byte) (Schema, error) {
	s := Schema{Source: SourceDecap, Collections: []Collection{}}
	w := &walk{}
	root, err := parseYAMLMap(data)
	if err != nil {
		return Schema{}, err
	}
	if s.Media, err = decapMedia(root); err != nil {
		return Schema{}, err
	}
	items, err := seq(root, "collections")
	if err != nil {
		return Schema{}, err
	}
	for _, n := range items {
		if !isMap(n) {
			return Schema{}, at(n, "a collection must be a mapping")
		}
		c := Collection{}
		if c.Name, err = str(n, "name"); err != nil {
			return Schema{}, err
		}
		if c.Name == "" {
			return Schema{}, at(n, "a collection needs a name")
		}
		if c.Path, err = str(n, "folder"); err != nil {
			return Schema{}, err
		}
		if c.Path == "" {
			if get(n, "files") == nil {
				w.warnf("collection %q has neither a folder nor files; skipped", c.Name)
				continue
			}
			items, err := seq(n, "files")
			if err != nil {
				return Schema{}, err
			}
			for _, fn := range items {
				if !isMap(fn) {
					return Schema{}, at(fn, "a file must be a mapping with name, file and fields")
				}
				f := File{}
				name, err := str(fn, "name")
				if err != nil {
					return Schema{}, err
				}
				f.Name = c.Name + "/" + name
				if f.Label, err = str(fn, "label"); err != nil {
					return Schema{}, err
				}
				if f.Path, err = str(fn, "file"); err != nil {
					return Schema{}, err
				}
				if name == "" || f.Path == "" {
					return Schema{}, at(
						fn,
						"a file of collection %q needs a name and a file",
						c.Name,
					)
				}
				if f.Fields, err = decapFields(fn, f.Name, 1, w); err != nil {
					return Schema{}, err
				}
				f.Format = formatOf(f.Path)
				s.Files = append(s.Files, f)
			}
			continue
		}
		if c.Label, err = str(n, "label"); err != nil {
			return Schema{}, err
		}
		slug, err := str(n, "slug")
		if err != nil {
			return Schema{}, err
		}
		ext, err := str(n, "extension")
		if err != nil {
			return Schema{}, err
		}
		if slug == "" {
			slug = "{{slug}}"
		}
		if ext == "" {
			ext = "md"
		}
		// "path" places the entry below the folder: '{{slug}}/index' is a bundle.
		entry, err := str(n, "path")
		if err != nil {
			return Schema{}, err
		}
		if entry != "" {
			slug = strings.ReplaceAll(entry, "{{slug}}", slug)
		}
		c.Filename = decapToken.ReplaceAllString(slug, "{$1}") + "." + ext
		format, err := str(n, "format")
		if err != nil {
			return Schema{}, err
		}
		if format == "" {
			// With no format, Decap goes by the extension.
			switch strings.ToLower(ext) {
			case "yml", "yaml":
				format = "yaml"
			case "json", "toml":
				format = strings.ToLower(ext)
			}
		}
		switch format {
		case "", "frontmatter", string(YAMLFrontmatter):
			c.Format = YAMLFrontmatter
		case string(TOMLFrontmatter), string(JSONFrontmatter):
			c.Format = Format(format)
		default:
			w.warnf(
				"collection %q stores data files (format %q), which is not supported yet; skipped",
				c.Name,
				format,
			)
			continue
		}
		if c.Fields, err = decapFields(n, c.Name, 1, w); err != nil {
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

func decapFields(parent *yaml.Node, where string, depth int, w *walk) ([]Field, error) {
	if err := w.enter(parent, depth); err != nil {
		return nil, err
	}
	items, err := seq(parent, "fields")
	if err != nil {
		return nil, err
	}
	fields := make([]Field, 0, len(items))
	for _, n := range items {
		f, err := decapField(n, where, depth, w)
		if err != nil {
			return nil, err
		}
		if depth == 1 {
			w.body(&f, where)
		}
		fields = append(fields, f)
	}
	return fields, nil
}

func decapField(n *yaml.Node, where string, depth int, w *walk) (Field, error) {
	if !isMap(n) {
		return Field{}, at(n, "a field must be a mapping with name and widget")
	}
	if err := w.enter(n, depth); err != nil {
		return Field{}, err
	}
	if err := w.count(n); err != nil {
		return Field{}, err
	}
	f := Field{}
	var err error
	if f.Name, err = str(n, "name"); err != nil {
		return Field{}, err
	}
	if f.Name == "" {
		return Field{}, at(n, "a field needs a name")
	}
	if f.Label, err = str(n, "label"); err != nil {
		return Field{}, err
	}
	// Decap fields are required unless they say otherwise.
	if f.Required, err = boolean(n, "required", true); err != nil {
		return Field{}, err
	}
	widget, err := str(n, "widget")
	if err != nil {
		return Field{}, err
	}
	switch widget {
	case "", "string":
		f.Type = String
	case "text", "markdown", "number", "boolean", "image", "date":
		f.Type = FieldType(widget)
	case "datetime":
		f.Type = DateTime
		// time_format: false means the widget only picks a day.
		if tf := get(n, "time_format"); tf != nil && tf.ShortTag() == "!!bool" &&
			tf.Value == "false" {
			f.Type = Date
		}
	case "select":
		f.Type = Select
		options, err := seq(n, "options")
		if err != nil {
			return Field{}, err
		}
		// Decap writes {label, value}; optionValues reads the value.
		if f.Options, err = optionValues(options); err != nil {
			return Field{}, err
		}
		// A select that takes several values stores a list.
		if multiple, _ := boolean(n, "multiple", false); multiple {
			f.Type, f.Of = List, Select
		}
	case "object":
		f.Type = Object
		if f.Fields, err = decapFields(n, where+"."+f.Name, depth+1, w); err != nil {
			return Field{}, err
		}
	case "list":
		f.Type, f.Of = List, String
		if get(n, "types") != nil {
			// Items of several shapes, told apart by a type key.
			f.Type, f.Of = Raw, ""
			w.warnf(
				"%s: field %q is a list of several item types, which has no editor yet; shown as raw YAML",
				where,
				f.Name,
			)
		} else if single := get(n, "field"); single != nil {
			item, err := decapField(single, where+"."+f.Name, depth+1, w)
			if err != nil {
				return Field{}, err
			}
			f.Of, f.Options, f.Fields = item.Type, item.Options, item.Fields
		} else if get(n, "fields") != nil {
			f.Of = Object
			if f.Fields, err = decapFields(n, where+"."+f.Name, depth+1, w); err != nil {
				return Field{}, err
			}
		}
	case "hidden":
		// A hidden field carries a fixed value; its type is that value's.
		f.Type = String
		if def := get(n, "default"); def != nil && def.Kind == yaml.ScalarNode {
			switch def.ShortTag() {
			case "!!int", "!!float":
				f.Type = Number
			case "!!bool":
				f.Type = Boolean
			}
		}
	default:
		f.Type = Raw
		w.warnf(
			"%s: field %q uses the %q widget, which has no editor yet; shown as raw YAML",
			where,
			f.Name,
			widget,
		)
	}
	if err := decapRules(n, &f, widget, where, w); err != nil {
		return Field{}, err
	}
	return f, nil
}
