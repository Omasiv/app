package schema

import (
	"fmt"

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

// get returns the value of key in mapping m, or nil.
func get(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return resolve(m.Content[i+1])
		}
	}
	return nil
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
