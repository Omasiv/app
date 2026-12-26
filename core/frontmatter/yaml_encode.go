package frontmatter

import (
	"bytes"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// yamlOld is what encode learns from a key's current lines.
type yamlOld struct {
	lines  [][]byte
	key    *yaml.Node
	val    *yaml.Node // nil if the lines do not parse on their own (e.g. they use an alias)
	indent []byte     // blanks before the key
}

func parseYAMLOld(old []byte) yamlOld {
	o := yamlOld{lines: yamlLines(old)}
	if len(o.lines) > 0 {
		first := o.lines[0]
		o.indent = first[:len(first)-len(bytes.TrimLeft(first, " "))]
	}
	var doc yaml.Node
	if yaml.Unmarshal(old, &doc) != nil || len(doc.Content) != 1 {
		return o
	}
	if m := doc.Content[0]; m.Kind == yaml.MappingNode && len(m.Content) == 2 {
		o.key, o.val = m.Content[0], m.Content[1]
	}
	return o
}

func (yamlCodec) encode(key string, v any, old []byte, eol string) ([]byte, error) {
	o := parseYAMLOld(old)
	if isScalarValue(v) {
		style, tag := yaml.Style(0), ""
		if o.val != nil && o.val.Kind == yaml.ScalarNode {
			style, tag = o.val.Style, o.val.ShortTag()
		}
		tok, err := yamlScalarToken(v, style, tag)
		if err != nil {
			return nil, err
		}
		if line, ok := o.replaceScalar(tok); ok {
			return line, nil
		}
		return bytes.Join(
			[][]byte{o.indent, []byte(yamlKeyToken(key)), []byte(": "), []byte(tok), []byte(eol)},
			nil,
		), nil
	}
	if list, ok := v.([]any); ok && allScalars(list) && o.val != nil &&
		o.val.Kind == yaml.SequenceNode &&
		o.val.Anchor == "" {
		if o.val.Style&yaml.FlowStyle != 0 {
			if line, ok, err := o.replaceFlowList(list); err != nil || ok {
				return line, err
			}
		} else if len(list) > 0 {
			if lines, ok, err := o.replaceBlockList(list, eol); err != nil || ok {
				return lines, err
			}
		}
	}
	return yamlEncodeKey(key, v, old, o.indent, eol)
}

// insertLine puts a new key at the end of the block, or before a closing "..." line.
func (yamlCodec) insertLine(block []byte) int {
	lines := yamlLines(block)
	for i := len(lines) - 1; i >= 0 && isBlankOrTopComment(lines[i]); i-- {
		if isYAMLDocEnd(lines[i]) {
			return i
		}
	}
	return len(lines)
}

// yamlEncodeKey writes "key: value" from scratch with yaml.v3's encoder. It
// is the fallback when there is no old style to keep: new keys, maps, nested
// lists and multi-line strings.
func yamlEncodeKey(key string, v any, old, indent []byte, eol string) ([]byte, error) {
	val, err := yamlNode(v, old)
	if err != nil {
		return nil, err
	}
	doc := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{
		yamlKeyNode(key), val,
	}}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnsupported, err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnsupported, err)
	}
	var out bytes.Buffer
	for _, line := range splitLines(buf.Bytes()) {
		out.Write(indent)
		out.Write(bytes.TrimRight(line, "\n"))
		out.WriteString(eol)
	}
	return out.Bytes(), nil
}

// yamlKeyNode is a mapping key, quoted if some parser would misread it bare.
func yamlKeyNode(key string) *yaml.Node {
	n := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}
	if yamlMisread(key) {
		n.Style = yaml.DoubleQuotedStyle
	}
	return n
}

// yamlNode builds the node tree for a normalized value. Map keys are in the order old has them.
func yamlNode(v any, old []byte) (*yaml.Node, error) {
	switch v := v.(type) {
	case Plain:
		var doc yaml.Node
		if strings.ContainsAny(string(v), "\r\n") || yaml.Unmarshal([]byte(v), &doc) != nil ||
			len(doc.Content) != 1 || doc.Content[0].Kind != yaml.ScalarNode {
			return nil, fmt.Errorf("%w: %q is not a plain YAML value", ErrUnsafeEdit, string(v))
		}
		return doc.Content[0], nil
	case []any:
		n := &yaml.Node{Kind: yaml.SequenceNode}
		for _, e := range v {
			c, err := yamlNode(e, old)
			if err != nil {
				return nil, err
			}
			n.Content = append(n.Content, c)
		}
		return n, nil
	case map[string]any:
		n := &yaml.Node{Kind: yaml.MappingNode}
		for _, k := range keysAsWritten(v, old) {
			c, err := yamlNode(v[k], old)
			if err != nil {
				return nil, err
			}
			n.Content = append(n.Content, yamlKeyNode(k), c)
		}
		return n, nil
	}
	if f, ok := v.(float64); ok {
		s, whole := formatFloat(f)
		tag := "!!float"
		if whole {
			tag = "!!int"
		}
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: tag, Value: s}, nil
	}
	if s, ok := v.(string); ok && yamlDateAsWritten(s, old) {
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!timestamp", Value: s}, nil
	}
	if s, ok := v.(string); ok && yamlMisread(s) {
		return &yaml.Node{
			Kind:  yaml.ScalarNode,
			Tag:   "!!str",
			Value: s,
			Style: yaml.DoubleQuotedStyle,
		}, nil
	}
	n := &yaml.Node{}
	if err := n.Encode(v); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnsupported, err)
	}
	return n, nil
}
