package frontmatter

import (
	"bytes"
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
			return nil, fmt.Errorf(
				"%w: line %d: key %q is defined twice",
				ErrSyntax,
				k.Line,
				k.Value,
			)
		}
		seen[k.Value] = true
	}
	return root, nil
}

func isYAMLMerge(k *yaml.Node) bool {
	return k.Tag == "!!merge" || (k.Value == yamlMergeKey && k.Style == 0 && k.Tag != "!!str")
}

func (yamlCodec) lines(block []byte) [][]byte { return yamlLines(block) }

func (yamlCodec) spans(block []byte) ([]keySpan, error) {
	root, err := yamlRoot(block)
	if err != nil || root == nil {
		return nil, err
	}
	lines := yamlLines(block)
	starts := make([]int, len(lines)) // byte offset of each line
	for i, off := 0, 0; i < len(lines); i++ {
		starts[i] = off
		off += len(lines[i])
	}
	flow := root.Style&yaml.FlowStyle != 0
	var out []keySpan
	for i := 0; i+1 < len(root.Content); i += 2 {
		k := root.Content[i]
		start := k.Line - 1
		if start < 0 || start >= len(lines) || (len(out) > 0 && start < out[len(out)-1].start) {
			// Our lines and the parser's disagree. Never guess where a key is.
			return nil, fmt.Errorf("%w: cannot locate key %q", ErrSyntax, k.Value)
		}
		out = append(out, keySpan{key: k.Value, start: start, editable: !flow && !isYAMLMerge(k)})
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
		k, v := root.Content[2*i], root.Content[2*i+1]
		// Lines after the value belong to the file, not the key: blank
		// lines, a closing "...", and comments. What follows a value cannot
		// be judged by looks alone, though:
		//  - a quoted string may continue on a line that looks like a
		//    comment, so never trim above the line of its closing quote;
		//  - under a block scalar (| or >), a "#" line indented deeper than
		//    the scalar's key is text.
		floor := max(
			out[i].start+1,
			yamlQuotedEnd(k, block, lines, starts),
			yamlQuotedEnd(v, block, lines, starts),
		)
		blockScalar, indent := yamlEndsInBlockScalar(v, k.Column-1)
		for end > floor {
			line := lines[end-1]
			text := bytes.TrimLeft(trimLine(line), " ")
			isComment := len(text) > 0 && text[0] == '#'
			if len(text) != 0 && !isYAMLDocEnd(line) && !isComment {
				break
			}
			if isComment && blockScalar && len(line)-len(bytes.TrimLeft(line, " ")) > indent {
				break
			}
			end--
		}
		out[i].end = end
	}
	return out, nil
}

// yamlQuotedEnd returns the index of the line after the last line on which a
// quoted string under n closes, or 0 if n holds none.
func yamlQuotedEnd(n *yaml.Node, block []byte, lines [][]byte, starts []int) int {
	end := 0
	switch n.Kind {
	case yaml.MappingNode, yaml.SequenceNode:
		for _, c := range n.Content {
			end = max(end, yamlQuotedEnd(c, block, lines, starts))
		}
	case yaml.ScalarNode:
		if n.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) == 0 || n.Line < 1 ||
			n.Line > len(lines) {
			return 0
		}
		open := starts[n.Line-1] + colOffset(lines[n.Line-1], n.Column)
		if open >= len(block) || (block[open] != '"' && block[open] != '\'') {
			return 0
		}
		closing := quotedEnd(block, open)
		if closing < 0 {
			return 0
		}
		for end < len(starts) && starts[end] < closing {
			end++
		}
	}
	return end
}

// yamlEndsInBlockScalar reports whether the last thing written under n is a
// block scalar, and the indent of the key or list dash it hangs from. Lines
// indented deeper than that are the scalar's text.
func yamlEndsInBlockScalar(n *yaml.Node, indent int) (bool, int) {
	switch n.Kind {
	case yaml.MappingNode:
		if c := n.Content; len(c) >= 2 && n.Style&yaml.FlowStyle == 0 {
			return yamlEndsInBlockScalar(c[len(c)-1], c[len(c)-2].Column-1)
		}
	case yaml.SequenceNode:
		if c := n.Content; len(c) >= 1 && n.Style&yaml.FlowStyle == 0 {
			return yamlEndsInBlockScalar(c[len(c)-1], n.Column-1)
		}
	case yaml.ScalarNode:
		return n.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0, indent
	}
	return false, indent
}

func isBlankOrTopComment(line []byte) bool {
	return len(trimLine(line)) == 0 || line[0] == '#' || isYAMLDocEnd(line)
}

// isYAMLDocEnd reports whether line is "...", which ends a YAML document.
func isYAMLDocEnd(line []byte) bool {
	return string(trimLine(line)) == "..."
}

// yamlLines cuts b into lines the way a YAML parser counts them: besides \n
// and \r\n, a lone \r, U+0085, U+2028 and U+2029 each end a line. Line
// numbers from yaml.v3 are only meaningful against this split.
func yamlLines(b []byte) [][]byte {
	var out [][]byte
	start := 0
	for i := 0; i < len(b); {
		n := 0
		switch {
		case b[i] == '\n':
			n = 1
		case b[i] == '\r':
			n = 1
			if i+1 < len(b) && b[i+1] == '\n' {
				n = 2
			}
		case b[i] == 0xC2 && i+1 < len(b) && b[i+1] == 0x85:
			n = 2
		case b[i] == 0xE2 && i+2 < len(b) && b[i+1] == 0x80 && (b[i+2] == 0xA8 || b[i+2] == 0xA9):
			n = 3
		}
		if n == 0 {
			i++
			continue
		}
		i += n
		out = append(out, b[start:i])
		start = i
	}
	if start < len(b) {
		out = append(out, b[start:])
	}
	return out
}

// splitLines cuts b into lines at \n, each keeping its line ending.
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
