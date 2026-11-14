package frontmatter

import (
	"bytes"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
)

// tomlCodec edits root key/value pairs: the "key = value" lines before the
// first [table]. Tables and dotted keys are read but not editable.
type tomlCodec struct{}

func (tomlCodec) decode(block []byte) (map[string]any, error) {
	raw := map[string]any{}
	if err := toml.Unmarshal(block, &raw); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSyntax, err)
	}
	return tomlJSONValue(raw).(map[string]any), nil
}

// tomlJSONValue converts what go-toml decodes into JSON-shaped values.
// Dates and times become text.
func tomlJSONValue(v any) any {
	switch v := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, e := range v {
			out[k] = tomlJSONValue(e)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = tomlJSONValue(e)
		}
		return out
	case []map[string]any:
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = tomlJSONValue(e)
		}
		return out
	case time.Time:
		return v.Format(time.RFC3339Nano)
	case toml.LocalDate:
		return v.String()
	case toml.LocalDateTime:
		return v.String()
	case toml.LocalTime:
		return v.String()
	case float64:
		if math.IsInf(v, 0) || math.IsNaN(v) {
			return strings.ToLower(strconv.FormatFloat(v, 'g', -1, 64))
		}
		return v
	case int:
		return int64(v)
	}
	return v
}

// tomlExpr is one top-level expression of a block.
type tomlExpr struct {
	name   string // first part of the key or table name
	line   int    // line index where it starts
	table  bool   // [table] or [[array table]] header
	dotted bool   // key has more than one part: a.b = 1
}

func tomlExprs(block []byte) (exprs []tomlExpr, err error) {
	// The unstable parser panics on some malformed input instead of
	// returning an error; either way the block is not valid TOML.
	defer func() {
		if r := recover(); r != nil {
			exprs, err = nil, fmt.Errorf("%w: %v", ErrSyntax, r)
		}
	}()
	var p unstable.Parser
	p.Reset(block)
	for p.NextExpression() {
		e := p.Expression()
		if e.Kind != unstable.KeyValue && e.Kind != unstable.Table && e.Kind != unstable.ArrayTable {
			continue
		}
		keys := e.Key()
		if !keys.Next() {
			continue
		}
		first := keys.Node()
		x := tomlExpr{
			name:  string(first.Data),
			line:  bytes.Count(block[:first.Raw.Offset], []byte("\n")),
			table: e.Kind != unstable.KeyValue,
		}
		x.dotted = keys.Next()
		exprs = append(exprs, x)
	}
	if err := p.Error(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSyntax, err)
	}
	return exprs, nil
}

func (tomlCodec) spans(block []byte) ([]keySpan, error) {
	exprs, err := tomlExprs(block)
	if err != nil {
		return nil, err
	}
	lines := splitLines(block)
	var out []keySpan
	seen := map[string]bool{}
	inTable := false
	for i, x := range exprs {
		inTable = inTable || x.table
		if (inTable && !x.table) || seen[x.name] {
			continue // a pair inside a table, or more of a name already listed
		}
		seen[x.name] = true
		out = append(out, keySpan{
			key: x.name, start: x.line, end: tomlExprEnd(exprs, i, lines),
			editable: !x.table && !x.dotted, table: x.table,
		})
	}
	return out, nil
}

// tomlExprEnd is the line after expression i's last line. Blank and comment
// lines before the next expression are not part of it. Trimming them cannot
// cut into a value: a multi-line string or array ends on a line that holds
// its closing quotes or bracket.
func tomlExprEnd(exprs []tomlExpr, i int, lines [][]byte) int {
	end := len(lines)
	if i+1 < len(exprs) {
		end = exprs[i+1].line
	}
	for end > exprs[i].line+1 {
		l := bytes.TrimLeft(trimLine(lines[end-1]), " \t")
		if len(l) != 0 && l[0] != '#' {
			break
		}
		end--
	}
	return end
}

// insertLine puts a new key after the last root pair. At the end of the
// block it would land inside the last table.
func (tomlCodec) insertLine(block []byte) int {
	exprs, err := tomlExprs(block)
	if err != nil {
		return 0
	}
	at := 0
	for i, x := range exprs {
		if x.table {
			break
		}
		at = tomlExprEnd(exprs, i, splitLines(block))
	}
	return at
}

func (tomlCodec) encode(key string, v any, old []byte, eol string) ([]byte, error) {
	prefix, suffix := []byte(tomlKey(key)+" = "), []byte(eol)
	literal, wasDate := false, false
	if lines := splitLines(old); len(lines) > 0 {
		first := lines[0]
		if start := tomlValueStart(first); start >= 0 {
			prefix = first[:start]
			if len(lines) == 1 {
				if end := tomlTokenEnd(first, start); end >= 0 && tomlOnlyComment(first[end:]) {
					suffix = first[end:]
					tok := first[start:end]
					literal = len(tok) >= 2 && tok[0] == '\'' && !bytes.HasPrefix(tok, []byte("'''"))
					wasDate = tomlIsDate(string(tok))
				}
			}
		}
	}
	var tok string
	var err error
	switch s, isString := v.(string); {
	case isString && wasDate && tomlIsDate(s):
		tok = s // a date stays a date
	case isString && literal && !strings.Contains(s, "'") && !needsEscapes(s):
		tok = "'" + s + "'"
	default:
		tok, err = tomlValue(v)
	}
	if err != nil {
		return nil, err
	}
	return bytes.Join([][]byte{prefix, []byte(tok), suffix}, nil), nil
}

// tomlIsDate reports whether s is a bare TOML date, time or datetime.
func tomlIsDate(s string) bool {
	if s == "" || strings.ContainsAny(s, "\r\n#\"'") {
		return false
	}
	raw := map[string]any{}
	if toml.Unmarshal([]byte("k = "+s+"\n"), &raw) != nil || len(raw) != 1 {
		return false
	}
	switch raw["k"].(type) {
	case time.Time, toml.LocalDate, toml.LocalDateTime, toml.LocalTime:
		return true
	}
	return false
}

// tomlValue writes a normalized value on one line.
func tomlValue(v any) (string, error) {
	switch v := v.(type) {
	case nil:
		return "", fmt.Errorf("%w: TOML has no null value", ErrUnsupported)
	case string:
		return tomlString(v), nil
	case Plain:
		if strings.ContainsAny(string(v), "\r\n") {
			return "", fmt.Errorf("%w: plain text must fit on one line", ErrUnsafeEdit)
		}
		return string(v), nil
	case bool:
		return strconv.FormatBool(v), nil
	case int64:
		return strconv.FormatInt(v, 10), nil
	case float64:
		s := strconv.FormatFloat(v, 'g', -1, 64)
		if !strings.ContainsAny(s, ".e") {
			s += ".0" // without it TOML reads an integer
		}
		return s, nil
	case []any:
		toks := make([]string, len(v))
		for i, e := range v {
			tok, err := tomlValue(e)
			if err != nil {
				return "", err
			}
			toks[i] = tok
		}
		return "[" + strings.Join(toks, ", ") + "]", nil
	case map[string]any:
		if len(v) == 0 {
			return "{}", nil
		}
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		toks := make([]string, len(keys))
		for i, k := range keys {
			tok, err := tomlValue(v[k])
			if err != nil {
				return "", err
			}
			toks[i] = tomlKey(k) + " = " + tok
		}
		return "{ " + strings.Join(toks, ", ") + " }", nil
	}
	return "", fmt.Errorf("%w: value of type %T", ErrUnsupported, v)
}

// tomlString writes s as a basic ("...") string.
func tomlString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\t':
			b.WriteString(`\t`)
		case '\n':
			b.WriteString(`\n`)
		case '\f':
			b.WriteString(`\f`)
		case '\r':
			b.WriteString(`\r`)
		default:
			if r < 0x20 || r == 0x7f {
				fmt.Fprintf(&b, `\u%04X`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

var tomlBareKey = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func tomlKey(key string) string {
	if tomlBareKey.MatchString(key) {
		return key
	}
	return tomlString(key)
}

// tomlValueStart returns the offset of the value on a "key = value" line, or -1.
func tomlValueStart(line []byte) int {
	i := skipBlanks(line, 0)
	if i < len(line) && (line[i] == '"' || line[i] == '\'') {
		if i = tomlQuotedEnd(line, i); i < 0 {
			return -1
		}
	} else {
		for i < len(line) && line[i] != '=' && line[i] != ' ' && line[i] != '\t' {
			i++
		}
	}
	i = skipBlanks(line, i)
	if i >= len(line) || line[i] != '=' {
		return -1
	}
	return skipBlanks(line, i+1)
}

func skipBlanks(line []byte, i int) int {
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	return i
}

// tomlTokenEnd returns the offset just past the value token starting at
// line[start], or -1 if it does not end on this line.
func tomlTokenEnd(line []byte, start int) int {
	if start >= len(line) {
		return -1
	}
	switch line[start] {
	case '"', '\'':
		return tomlQuotedEnd(line, start)
	case '[', '{':
		depth := 0
		for i := start; i < len(line); i++ {
			switch line[i] {
			case '"', '\'':
				end := tomlQuotedEnd(line, i)
				if end < 0 {
					return -1
				}
				i = end - 1
			case '#':
				return -1 // a comment inside: the value continues on later lines
			case '[', '{':
				depth++
			case ']', '}':
				if depth--; depth == 0 {
					return i + 1
				}
			}
		}
		return -1
	}
	end := len(bytes.TrimRight(line, "\r\n"))
	if i := bytes.IndexByte(line[start:end], '#'); i >= 0 {
		end = start + i
	}
	for end > start && (line[end-1] == ' ' || line[end-1] == '\t') {
		end--
	}
	return end
}

// tomlQuotedEnd returns the offset just past the string opening at
// line[start], or -1. Basic strings ("...") use backslash escapes; literal
// strings ('...') have none. Triple-quoted strings must close on this line.
func tomlQuotedEnd(line []byte, start int) int {
	q := line[start]
	if triple := []byte{q, q, q}; bytes.HasPrefix(line[start:], triple) {
		for i := start + 3; i < len(line); i++ {
			switch {
			case q == '"' && line[i] == '\\':
				i++
			case bytes.HasPrefix(line[i:], triple):
				end := i + 3
				for end < len(line) && line[end] == q { // up to two more quotes belong to the string
					end++
				}
				return end
			}
		}
		return -1
	}
	for i := start + 1; i < len(line); i++ {
		switch {
		case q == '"' && line[i] == '\\':
			i++
		case line[i] == q:
			return i + 1
		}
	}
	return -1
}

// tomlOnlyComment reports whether rest holds nothing but blanks and an optional comment.
func tomlOnlyComment(rest []byte) bool {
	rest = bytes.TrimLeft(bytes.TrimRight(rest, "\r\n"), " \t")
	return len(rest) == 0 || rest[0] == '#'
}
