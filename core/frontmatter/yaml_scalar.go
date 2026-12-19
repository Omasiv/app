package frontmatter

import (
	"bytes"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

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
