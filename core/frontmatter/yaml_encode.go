package frontmatter

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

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
	o := yamlOld{lines: splitLines(old)}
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
		return bytes.Join([][]byte{o.indent, []byte(yamlKeyToken(key)), []byte(": "), []byte(tok), []byte(eol)}, nil), nil
	}
	return nil, fmt.Errorf("%w: value of type %T", ErrUnsupported, v)
}

// isScalarValue reports whether v fits on the key's own line.
func isScalarValue(v any) bool {
	switch v := v.(type) {
	case nil, bool, int64, float64:
		return true
	case string:
		return !strings.ContainsAny(v, "\r\n")
	case Plain:
		return true
	}
	return false
}

// replaceScalar swaps only the value token on a one-line "key: value" span,
// keeping the spacing and any comment. ok is false if the span is not that simple.
func (o yamlOld) replaceScalar(tok string) (line []byte, ok bool) {
	if len(o.lines) != 1 || o.val == nil || o.val.Kind != yaml.ScalarNode || o.val.Line != o.key.Line ||
		o.val.Anchor != "" || o.val.Style&(yaml.TaggedStyle|yaml.LiteralStyle|yaml.FoldedStyle) != 0 {
		return nil, false
	}
	old := o.lines[0]
	if o.val.Value == "" && o.val.Style == 0 {
		// "key:" with nothing after it: put the value right behind the colon.
		p := colOffset(old, o.key.Column)
		if p < len(old) && (old[p] == '"' || old[p] == '\'') {
			if p = quotedEnd(old, p); p < 0 {
				return nil, false
			}
		}
		colon := plainEnd(old, p) - 1
		if colon < p || old[colon] != ':' {
			return nil, false
		}
		return bytes.Join([][]byte{old[:colon+1], []byte(" " + tok), old[colon+1:]}, nil), true
	}
	start := colOffset(old, o.val.Column)
	end := tokenEnd(old, start)
	if end < 0 || !onlyComment(old[end:]) {
		return nil, false
	}
	return bytes.Join([][]byte{old[:start], []byte(tok), old[end:]}, nil), true
}

// yamlScalarToken writes v as it should appear after "key: ". style and tag
// are the old value's, so a quoted string stays quoted the same way and a
// date stays a date.
func yamlScalarToken(v any, style yaml.Style, tag string) (string, error) {
	switch v := v.(type) {
	case nil:
		return "null", nil
	case bool:
		return strconv.FormatBool(v), nil
	case int64:
		return strconv.FormatInt(v, 10), nil
	case float64:
		return strconv.FormatFloat(v, 'g', -1, 64), nil
	case Plain:
		if strings.ContainsAny(string(v), "\r\n") {
			return "", fmt.Errorf("%w: plain text must fit on one line", ErrUnsafeEdit)
		}
		return string(v), nil
	case string:
		switch {
		case needsEscapes(v):
			return strconv.Quote(v), nil
		case style&yaml.DoubleQuotedStyle != 0:
			return strconv.Quote(v), nil
		case style&yaml.SingleQuotedStyle != 0:
			return "'" + strings.ReplaceAll(v, "'", "''") + "'", nil
		case yamlPlainSafe(v, tag == "!!timestamp"):
			return v, nil
		}
		return strconv.Quote(v), nil
	}
	return "", fmt.Errorf("%w: value of type %T", ErrUnsupported, v)
}

// needsEscapes reports whether s holds characters only a double-quoted
// string can carry.
func needsEscapes(s string) bool {
	if !utf8.ValidString(s) {
		return true
	}
	for _, r := range s {
		if !unicode.IsPrint(r) {
			return true
		}
	}
	return false
}

// yamlPlainSafe reports whether s, written unquoted after "key: ", reads back
// as the string s. It asks the parser instead of listing YAML's special cases
// (true, 2026, null, "a: b", "#x", "[x", "- x", "*x", ...). A value that reads
// back as a date is accepted only if dateOK: the key already held a date.
func yamlPlainSafe(s string, dateOK bool) bool {
	if s == "" || strings.TrimSpace(s) != s {
		return false
	}
	var doc yaml.Node
	if yaml.Unmarshal([]byte("k: "+s+"\n"), &doc) != nil || len(doc.Content) != 1 {
		return false
	}
	m := doc.Content[0]
	if m.Kind != yaml.MappingNode || len(m.Content) != 2 {
		return false
	}
	k, v := m.Content[0], m.Content[1]
	if k.Value != "k" || v.Kind != yaml.ScalarNode || v.Value != s || v.Style != 0 || v.Anchor != "" {
		return false
	}
	for _, n := range []*yaml.Node{&doc, m, k, v} {
		if n.HeadComment != "" || n.LineComment != "" || n.FootComment != "" {
			return false
		}
	}
	return v.ShortTag() == "!!str" || (dateOK && v.ShortTag() == "!!timestamp")
}

// yamlKeyToken writes a key, quoted only if it has to be.
func yamlKeyToken(key string) string {
	var doc yaml.Node
	if !needsEscapes(key) && strings.TrimSpace(key) == key && yaml.Unmarshal([]byte(key+": 1\n"), &doc) == nil && len(doc.Content) == 1 {
		if m := doc.Content[0]; m.Kind == yaml.MappingNode && len(m.Content) == 2 && m.Content[0].Value == key &&
			m.Content[0].ShortTag() == "!!str" && m.Content[1].Value == "1" {
			return key
		}
	}
	return strconv.Quote(key)
}
