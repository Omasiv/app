package frontmatter

import (
	"fmt"
	"math"

	"gopkg.in/yaml.v3"
)

type yamlCodec struct{}

const (
	yamlMergeKey = "<<"
	// Limits on what one block may expand to. Aliases let a few lines stand
	// for millions of values; real frontmatter is nowhere near these.
	yamlMaxDepth = 64
	yamlMaxNodes = 100_000
)

// yamlRoot parses block and returns its top-level mapping, or nil if the
// block has no content (empty, or only comments).
func yamlRoot(block []byte) (*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(block, &doc); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSyntax, err)
	}
	if doc.Kind == 0 || len(doc.Content) == 0 {
		return nil, nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%w: frontmatter must be a mapping of keys to values", ErrSyntax)
	}
	seen := map[string]bool{}
	for i := 0; i+1 < len(root.Content); i += 2 {
		k := root.Content[i]
		if k.Kind != yaml.ScalarNode {
			return nil, fmt.Errorf("%w: line %d: key is not a plain value", ErrSyntax, k.Line)
		}
		if seen[k.Value] {
			return nil, fmt.Errorf("%w: line %d: key %q is defined twice", ErrSyntax, k.Line, k.Value)
		}
		seen[k.Value] = true
	}
	return root, nil
}

func isYAMLMerge(k *yaml.Node) bool {
	return k.Tag == "!!merge" || (k.Value == yamlMergeKey && k.Style == 0 && k.Tag != "!!str")
}

func (yamlCodec) spans(block []byte) ([]keySpan, error) {
	root, err := yamlRoot(block)
	if err != nil || root == nil {
		return nil, err
	}
	lines := splitLines(block)
	flow := root.Style&yaml.FlowStyle != 0
	var out []keySpan
	for i := 0; i+1 < len(root.Content); i += 2 {
		k := root.Content[i]
		out = append(out, keySpan{key: k.Value, start: k.Line - 1, editable: !flow && !isYAMLMerge(k)})
	}
	for i := range out {
		end := len(lines)
		if i+1 < len(out) {
			end = out[i+1].start
		}
		if flow {
			// All keys share lines; there is nothing to trim or patch.
			out[i].end = out[i].start + 1
			continue
		}
		// Blank lines and comments at column 0 after a value belong to the
		// file, not to the key. Indented comment lines stay: inside a block
		// scalar they are text.
		for end > out[i].start+1 && isBlankOrTopComment(lines[end-1]) {
			end--
		}
		out[i].end = end
	}
	return out, nil
}

func isBlankOrTopComment(line []byte) bool {
	return len(trimLine(line)) == 0 || line[0] == '#' || isYAMLDocEnd(line)
}

// isYAMLDocEnd reports whether line is "...", which ends a YAML document.
func isYAMLDocEnd(line []byte) bool {
	return string(trimLine(line)) == "..."
}

// splitLines cuts b into lines, each keeping its line ending.
func splitLines(b []byte) [][]byte {
	var out [][]byte
	for len(b) > 0 {
		var line []byte
		line, b = cutLine(b)
		out = append(out, line)
	}
	return out
}

func (yamlCodec) decode(block []byte) (map[string]any, error) {
	root, err := yamlRoot(block)
	if err != nil {
		return nil, err
	}
	if root == nil {
		return map[string]any{}, nil
	}
	w := yamlWalker{}
	v, err := w.value(root, 0)
	if err != nil {
		return nil, err
	}
	return v.(map[string]any), nil
}

// yamlWalker turns nodes into JSON-shaped values. It walks the tree itself
// instead of using Node.Decode so that dates stay as written and aliases are bounded.
type yamlWalker struct {
	nodes  int
	active map[*yaml.Node]bool // anchored nodes being expanded: catches a: &a [*a]
}

func (w *yamlWalker) value(n *yaml.Node, depth int) (any, error) {
	if w.nodes++; w.nodes > yamlMaxNodes || depth > yamlMaxDepth {
		return nil, fmt.Errorf("%w: frontmatter is too large or too deeply nested", ErrSyntax)
	}
	switch n.Kind {
	case yaml.AliasNode:
		if n.Alias == nil {
			return nil, fmt.Errorf("%w: line %d: unknown alias", ErrSyntax, n.Line)
		}
		if w.active[n.Alias] {
			return nil, fmt.Errorf("%w: line %d: alias refers to itself", ErrSyntax, n.Line)
		}
		if w.active == nil {
			w.active = map[*yaml.Node]bool{}
		}
		w.active[n.Alias] = true
		defer delete(w.active, n.Alias)
		return w.value(n.Alias, depth+1)
	case yaml.ScalarNode:
		return yamlScalar(n)
	case yaml.SequenceNode:
		out := make([]any, 0, len(n.Content))
		for _, c := range n.Content {
			v, err := w.value(c, depth+1)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case yaml.MappingNode:
		return w.mapping(n, depth)
	}
	return nil, fmt.Errorf("%w: line %d: unexpected content", ErrSyntax, n.Line)
}

func (w *yamlWalker) mapping(n *yaml.Node, depth int) (any, error) {
	out := make(map[string]any, len(n.Content)/2)
	var merges []*yaml.Node
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		if k.Kind != yaml.ScalarNode {
			return nil, fmt.Errorf("%w: line %d: key is not a plain value", ErrSyntax, k.Line)
		}
		if isYAMLMerge(k) {
			merges = append(merges, v)
			continue
		}
		dv, err := w.value(v, depth+1)
		if err != nil {
			return nil, err
		}
		out[k.Value] = dv
	}
	// "<<" brings in keys from other mappings; keys written here win.
	for _, m := range merges {
		mv, err := w.value(m, depth+1)
		if err != nil {
			return nil, err
		}
		sources, ok := mv.([]any)
		if !ok {
			sources = []any{mv}
		}
		for _, s := range sources {
			sm, ok := s.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("%w: line %d: << must refer to a mapping", ErrSyntax, m.Line)
			}
			for k, v := range sm {
				if _, exists := out[k]; !exists {
					out[k] = cloneValue(v)
				}
			}
		}
	}
	return out, nil
}

// yamlScalar decodes one scalar to string, bool, int64, float64 or nil.
// Anything JSON cannot hold as that type comes back as its source text.
func yamlScalar(n *yaml.Node) (any, error) {
	switch n.ShortTag() {
	case "!!null":
		return nil, nil
	case "!!bool":
		var b bool
		if err := n.Decode(&b); err != nil {
			return nil, fmt.Errorf("%w: line %d: %v", ErrSyntax, n.Line, err)
		}
		return b, nil
	case "!!int":
		var i int64
		if err := n.Decode(&i); err == nil {
			return i, nil
		}
		// Too big for int64: fall through to float.
		fallthrough
	case "!!float":
		var f float64
		if err := n.Decode(&f); err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
			return n.Value, nil
		}
		return f, nil
	}
	// Strings, timestamps (kept as written), binary and custom tags.
	return n.Value, nil
}
