package schema

import (
	"fmt"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// The config parsers walk yaml.v3 nodes instead of decoding into structs, so
// an error can say which line has the wrong shape.

// parseYAMLMap parses data and returns its top-level mapping, or nil for an
// empty document.
func parseYAMLMap(data []byte) (*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrConfig, err)
	}
	if doc.Kind == 0 || len(doc.Content) == 0 {
		return nil, nil
	}
	root := resolve(doc.Content[0])
	if root.Kind != yaml.MappingNode {
		return nil, at(root, "the file must be a mapping of keys to values")
	}
	return root, nil
}

// at builds an ErrConfig that names the node's line.
func at(n *yaml.Node, format string, args ...any) error {
	return fmt.Errorf("%w: line %d: %s", ErrConfig, n.Line, fmt.Sprintf(format, args...))
}

// resolve follows an alias to the node it names.
func resolve(n *yaml.Node) *yaml.Node {
	for range 16 { // a config has no business chaining more aliases than this
		if n == nil || n.Kind != yaml.AliasNode || n.Alias == nil {
			break
		}
		n = n.Alias
	}
	return n
}

// get returns the value of key in mapping m, or nil. A key the mapping does
// not have itself is looked up in what it merges in with "<<".
func get(m *yaml.Node, key string) *yaml.Node { return getMerged(m, key, 0) }

func getMerged(m *yaml.Node, key string, depth int) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode ||
		depth > 8 { // 8: merges of merges, and an end to a merge of itself
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return resolve(m.Content[i+1])
		}
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value != "<<" {
			continue
		}
		merged := resolve(m.Content[i+1])
		if merged == nil {
			continue
		}
		sources := []*yaml.Node{merged}
		if merged.Kind == yaml.SequenceNode {
			sources = merged.Content
		}
		for _, src := range sources {
			if n := getMerged(resolve(src), key, depth+1); n != nil {
				return n
			}
		}
	}
	return nil
}

// maxConfigFields bounds the fields one config file may define. Aliases let
// a small file describe a huge tree, so the walk counts as it goes.
const maxConfigFields = 10000

// walk is the state of one pass over a config's fields.
type walk struct {
	warnings []string
	fields   int
	// components are Pages CMS's reusable field definitions, by name.
	components map[string]*yaml.Node
}

func (w *walk) warnf(format string, args ...any) {
	w.warnings = append(w.warnings, fmt.Sprintf(format, args...))
}

// enter checks that fields under parent are not nested too deep. depth is 1
// for a collection's own fields. This is also what ends an anchor that
// contains itself.
func (w *walk) enter(parent *yaml.Node, depth int) error {
	if depth > maxFieldDepth {
		return at(parent, "fields are nested more than %d levels deep", maxFieldDepth)
	}
	return nil
}

// count adds one field to the budget.
func (w *walk) count(n *yaml.Node) error {
	if w.fields++; w.fields > maxConfigFields {
		return at(n, "the file defines more than %d fields", maxConfigFields)
	}
	return nil
}

// body applies the rule Decap and Pages CMS share: a top-level field named
// body is the file's body, whatever editor it asks for.
func (w *walk) body(f *Field, where string) {
	if f.Name != "body" {
		return
	}
	switch f.Type {
	case String, Text, Markdown:
		f.Type = Markdown
	default:
		w.warnf(
			"%s: field \"body\" is the file body but has type %q; it is kept as a frontmatter key",
			where,
			f.Type,
		)
	}
}

var (
	filenameToken = regexp.MustCompile(`\{([^{}]*)\}`)
	knownTokens   = map[string]bool{
		"slug":   true,
		"year":   true,
		"month":  true,
		"day":    true,
		"hour":   true,
		"minute": true,
		"second": true,
	}
)

// checkFilename warns about tokens in a collection's filename pattern that
// are not filled in when a file is created.
func (w *walk) checkFilename(c Collection) {
	var unknown []string
	seen := map[string]bool{}
	for _, m := range filenameToken.FindAllStringSubmatch(c.Filename, -1) {
		if !knownTokens[m[1]] && !seen[m[1]] {
			seen[m[1]] = true
			unknown = append(unknown, "{"+m[1]+"}")
		}
	}
	if len(unknown) > 0 {
		w.warnf(
			"collection %q: filename uses %s, which is not filled in yet",
			c.Name,
			strings.Join(unknown, ", "),
		)
	}
}

// str returns the text of key in m ("" if absent). A non-scalar value is an error.
func str(m *yaml.Node, key string) (string, error) {
	n := get(m, key)
	if n == nil || n.ShortTag() == "!!null" {
		return "", nil
	}
	if n.Kind != yaml.ScalarNode {
		return "", at(n, "%q must be text", key)
	}
	return n.Value, nil
}

// boolean returns the bool at key in m, or def if absent.
func boolean(m *yaml.Node, key string, def bool) (bool, error) {
	n := get(m, key)
	if n == nil {
		return def, nil
	}
	var b bool
	if n.Kind != yaml.ScalarNode || n.ShortTag() != "!!bool" || n.Decode(&b) != nil {
		return def, at(n, "%q must be true or false", key)
	}
	return b, nil
}

// seq returns the items of the list at key in m (nil if absent).
func seq(m *yaml.Node, key string) ([]*yaml.Node, error) {
	n := get(m, key)
	if n == nil || n.ShortTag() == "!!null" {
		return nil, nil
	}
	if n.Kind != yaml.SequenceNode {
		return nil, at(n, "%q must be a list", key)
	}
	items := make([]*yaml.Node, len(n.Content))
	for i, c := range n.Content {
		items[i] = resolve(c)
	}
	return items, nil
}

// isMap reports whether n is a mapping.
func isMap(n *yaml.Node) bool { return n != nil && n.Kind == yaml.MappingNode }

// number returns the number at key in m, or nil if absent.
func number(m *yaml.Node, key string) (*float64, error) {
	n := get(m, key)
	if n == nil || n.ShortTag() == "!!null" {
		return nil, nil
	}
	var v float64
	if n.Kind != yaml.ScalarNode || (n.ShortTag() != "!!int" && n.ShortTag() != "!!float") ||
		n.Decode(&v) != nil {
		return nil, at(n, "%q must be a number", key)
	}
	return &v, nil
}
