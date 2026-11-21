package frontmatter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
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
	return yamlEncodeKey(key, v, o.indent, eol)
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

func allScalars(list []any) bool {
	for _, e := range list {
		if !isScalarValue(e) {
			return false
		}
	}
	return true
}

// itemKey identifies a list item by the value it reads back as.
func itemKey(v any) string {
	b, _ := json.Marshal(unplain(v))
	return string(b)
}

// replaceFlowList rewrites a one-line "key: [a, b]" list in place. Items the
// new list still has keep their exact text; new ones are quoted like the
// first old item.
func (o yamlOld) replaceFlowList(list []any) (line []byte, ok bool, err error) {
	if len(o.lines) != 1 || o.val.Line != o.key.Line {
		return nil, false, nil
	}
	old := o.lines[0]
	start := colOffset(old, o.val.Column)
	end := tokenEnd(old, start)
	if end < 0 || !onlyComment(old[end:]) {
		return nil, false, nil
	}
	kept := map[string]string{}
	style := yaml.Style(0)
	for i, item := range o.val.Content {
		if item.Kind != yaml.ScalarNode || item.Line != o.val.Line {
			continue
		}
		if i == 0 {
			style = item.Style
		}
		s := colOffset(old, item.Column)
		e := flowItemEnd(old, s, end-1)
		if v, err := yamlScalar(item); err == nil && e > s {
			if _, dup := kept[itemKey(v)]; !dup {
				kept[itemKey(v)] = string(old[s:e])
			}
		}
	}
	toks := make([]string, len(list))
	for i, v := range list {
		if tok, ok := kept[itemKey(v)]; ok {
			toks[i] = tok
			continue
		}
		if toks[i], err = yamlItemToken(v, style, true); err != nil {
			return nil, false, err
		}
	}
	tok := "[" + strings.Join(toks, ", ") + "]"
	return bytes.Join([][]byte{old[:start], []byte(tok), old[end:]}, nil), true, nil
}

// flowItemEnd returns where the flow-list item starting at line[start] ends;
// limit is the offset of the list's closing bracket.
func flowItemEnd(line []byte, start, limit int) int {
	if line[start] == '"' || line[start] == '\'' {
		return quotedEnd(line, start)
	}
	end := start
	for end < limit && line[end] != ',' {
		end++
	}
	for end > start && (line[end-1] == ' ' || line[end-1] == '\t') {
		end--
	}
	return end
}

// replaceBlockList rewrites a "key:" line followed by "- item" lines. The
// key line stays as it is; an item the new list still has keeps its whole
// line (and comment); new items use the old indent and the first item's quoting.
func (o yamlOld) replaceBlockList(list []any, eol string) (lines []byte, ok bool, err error) {
	items := o.val.Content
	if len(items) == 0 || o.val.Line <= o.key.Line || o.val.Line > len(o.lines) {
		return nil, false, nil
	}
	first := o.lines[o.val.Line-1]
	dash := bytes.IndexByte(first, '-')
	if dash < 0 || len(bytes.TrimLeft(first[:dash], " ")) != 0 {
		return nil, false, nil
	}
	indent := first[:dash]
	kept := map[string][]byte{}
	for i, item := range items {
		next := len(o.lines) + 1
		if i+1 < len(items) {
			next = items[i+1].Line
		}
		if item.Kind != yaml.ScalarNode || item.Anchor != "" || next != item.Line+1 {
			continue // not a one-line scalar item
		}
		if v, err := yamlScalar(item); err == nil {
			if _, dup := kept[itemKey(v)]; !dup {
				kept[itemKey(v)] = o.lines[item.Line-1]
			}
		}
	}
	style := yaml.Style(0)
	if items[0].Kind == yaml.ScalarNode {
		style = items[0].Style &^ (yaml.LiteralStyle | yaml.FoldedStyle)
	}
	out := [][]byte{bytes.Join(o.lines[:o.val.Line-1], nil)}
	for _, v := range list {
		if line, ok := kept[itemKey(v)]; ok {
			out = append(out, line)
			continue
		}
		tok, err := yamlItemToken(v, style, false)
		if err != nil {
			return nil, false, err
		}
		out = append(out, indent, []byte("- "+tok+eol))
	}
	return bytes.Join(out, nil), true, nil
}

// yamlItemToken writes one list item. In a flow list, text that would end or
// split the list is quoted too.
func yamlItemToken(v any, style yaml.Style, flow bool) (string, error) {
	tok, err := yamlScalarToken(v, style, "")
	if s, isString := v.(string); err == nil && isString && flow && tok == s && !yamlFlowSafe(s) {
		return strconv.Quote(s), nil
	}
	return tok, err
}

// yamlFlowSafe reports whether s, unquoted inside [ ], reads back as the one string s.
func yamlFlowSafe(s string) bool {
	var doc yaml.Node
	if yaml.Unmarshal([]byte("k: ["+s+"]\n"), &doc) != nil || len(doc.Content) != 1 {
		return false
	}
	m := doc.Content[0]
	if m.Kind != yaml.MappingNode || len(m.Content) != 2 ||
		m.Content[1].Kind != yaml.SequenceNode ||
		len(m.Content[1].Content) != 1 {
		return false
	}
	item := m.Content[1].Content[0]
	return item.Kind == yaml.ScalarNode && item.Value == s && item.Style == 0 &&
		item.ShortTag() == "!!str"
}

// yamlEncodeKey writes "key: value" from scratch with yaml.v3's encoder. It
// is the fallback when there is no old style to keep: new keys, maps, nested
// lists and multi-line strings.
func yamlEncodeKey(key string, v any, indent []byte, eol string) ([]byte, error) {
	val, err := yamlNode(v)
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

// yamlNode builds the node tree for a normalized value. Map keys are sorted.
func yamlNode(v any) (*yaml.Node, error) {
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
			c, err := yamlNode(e)
			if err != nil {
				return nil, err
			}
			n.Content = append(n.Content, c)
		}
		return n, nil
	case map[string]any:
		n := &yaml.Node{Kind: yaml.MappingNode}
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			c, err := yamlNode(v[k])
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
	if len(o.lines) != 1 || o.val == nil || o.val.Kind != yaml.ScalarNode ||
		o.val.Line != o.key.Line ||
		o.val.Anchor != "" ||
		o.val.Style&(yaml.TaggedStyle|yaml.LiteralStyle|yaml.FoldedStyle) != 0 {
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
		s, whole := formatFloat(v)
		if whole && tag == "!!float" {
			s += ".0" // the key held a float: keep it one
		}
		return s, nil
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
	if k.Value != "k" || v.Kind != yaml.ScalarNode || v.Value != s || v.Style != 0 ||
		v.Anchor != "" {
		return false
	}
	for _, n := range []*yaml.Node{&doc, m, k, v} {
		if n.HeadComment != "" || n.LineComment != "" || n.FootComment != "" {
			return false
		}
	}
	if dateOK && v.ShortTag() == "!!timestamp" {
		return true
	}
	if v.ShortTag() != "!!str" {
		return false
	}
	// yaml.v3 reads YAML 1.2, but Hugo, Jekyll and others still use YAML 1.1
	// parsers, where yes, no, on, off and 1:30 are not strings. The encoder
	// knows that list and quotes them, so ask it.
	out, err := yaml.Marshal(s)
	return err == nil && string(out) == s+"\n" && !yamlMisread(s)
}

var yamlGroupedNumber = regexp.MustCompile(`^[-+]?[0-9][0-9_,.]*$`)

// yamlMisread reports whether some YAML parser in use reads the unquoted
// text s as something other than a string, beyond what yaml.v3 itself
// guards against. Ruby's parser (Jekyll) matches booleans and null in any
// letter case, reads "1,000" and "1_000" as numbers, and ":name" as a symbol.
func yamlMisread(s string) bool {
	switch strings.ToLower(s) {
	case "y", "yes", "n", "no", "on", "off", "true", "false", "null", "~":
		return true
	}
	return strings.HasPrefix(s, ":") ||
		(strings.ContainsAny(s, ",_") && yamlGroupedNumber.MatchString(s))
}

// formatFloat writes f without an exponent where it reasonably can, because
// "1e+06" is a string to some YAML parsers. whole reports that the text is
// an integer ("1000000"): numbers from a JavaScript caller are all float64.
func formatFloat(f float64) (s string, whole bool) {
	abs := math.Abs(f)
	switch {
	case f == math.Trunc(f) && abs < 1<<53:
		return strconv.FormatInt(int64(f), 10), true
	case abs >= 1e-6 && abs < 1e21:
		return strconv.FormatFloat(f, 'f', -1, 64), false
	}
	s = strconv.FormatFloat(f, 'g', -1, 64)
	if mant, exp, ok := strings.Cut(s, "e"); ok && !strings.Contains(mant, ".") {
		s = mant + ".0e" + exp
	}
	return s, false
}

// yamlKeyToken writes a key, quoted only if it has to be.
func yamlKeyToken(key string) string {
	var doc yaml.Node
	out, err := yaml.Marshal(key)
	safe := err == nil && string(out) == key+"\n" && !yamlMisread(key)
	if safe && !needsEscapes(key) && strings.TrimSpace(key) == key &&
		yaml.Unmarshal([]byte(key+": 1\n"), &doc) == nil &&
		len(doc.Content) == 1 {
		if m := doc.Content[0]; m.Kind == yaml.MappingNode && len(m.Content) == 2 &&
			m.Content[0].Value == key &&
			m.Content[0].ShortTag() == "!!str" &&
			m.Content[1].Value == "1" {
			return key
		}
	}
	return strconv.Quote(key)
}
