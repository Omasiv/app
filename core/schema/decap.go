package schema

import (
	"fmt"
	"regexp"

	"gopkg.in/yaml.v3"
)

var decapToken = regexp.MustCompile(`\{\{\s*([^{}\s]+)\s*\}\}`)

// ParseDecap reads a Decap CMS (formerly Netlify CMS) or Sveltia CMS
// config.yml. Only folder collections become collections; file collections
// and widgets we have no editor for get a warning.
func ParseDecap(data []byte) (Schema, error) {
	s := Schema{Source: SourceDecap, Collections: []Collection{}}
	root, err := parseYAMLMap(data)
	if err != nil {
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
			why := "has neither a folder nor files"
			if get(n, "files") != nil {
				why = "is a set of single files, which is not supported yet"
			}
			s.Warnings = append(s.Warnings, fmt.Sprintf("collection %q %s; skipped", c.Name, why))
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
		c.Filename = decapToken.ReplaceAllString(slug, "{$1}") + "." + ext
		format, err := str(n, "format")
		if err != nil {
			return Schema{}, err
		}
		switch format {
		case "", "frontmatter", string(YAMLFrontmatter):
			c.Format = YAMLFrontmatter
		case string(TOMLFrontmatter), string(JSONFrontmatter):
			c.Format = Format(format)
		default:
			s.Warnings = append(s.Warnings, fmt.Sprintf("collection %q: format %q is not supported; treated as YAML frontmatter", c.Name, format))
		}
		if c.Fields, err = decapFields(n, c.Name, &s.Warnings); err != nil {
			return Schema{}, err
		}
		finishCollection(&c)
		s.Collections = append(s.Collections, c)
	}
	if err := s.Validate(); err != nil {
		return Schema{}, err
	}
	return s, nil
}

func decapFields(parent *yaml.Node, where string, warnings *[]string) ([]Field, error) {
	items, err := seq(parent, "fields")
	if err != nil {
		return nil, err
	}
	fields := make([]Field, 0, len(items))
	for _, n := range items {
		f, err := decapField(n, where, warnings)
		if err != nil {
			return nil, err
		}
		fields = append(fields, f)
	}
	return fields, nil
}

func decapField(n *yaml.Node, where string, warnings *[]string) (Field, error) {
	if !isMap(n) {
		return Field{}, at(n, "a field must be a mapping with name and widget")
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
		if tf := get(n, "time_format"); tf != nil && tf.ShortTag() == "!!bool" && tf.Value == "false" {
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
	case "object":
		f.Type = Object
		if f.Fields, err = decapFields(n, where+"."+f.Name, warnings); err != nil {
			return Field{}, err
		}
	case "list":
		f.Type, f.Of = List, String
		if single := get(n, "field"); single != nil {
			item, err := decapField(single, where+"."+f.Name, warnings)
			if err != nil {
				return Field{}, err
			}
			f.Of, f.Options, f.Fields = item.Type, item.Options, item.Fields
		} else if get(n, "fields") != nil {
			f.Of = Object
			if f.Fields, err = decapFields(n, where+"."+f.Name, warnings); err != nil {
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
		*warnings = append(*warnings, fmt.Sprintf("%s: field %q uses the %q widget, which has no editor yet; shown as raw YAML", where, f.Name, widget))
	}
	return f, nil
}
