package frontmatter

import (
	"bytes"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
)

// tomlCodec edits root key/value pairs: the "key = value" lines before the
// first [table]. Tables and dotted keys are read but not editable.
type tomlCodec struct{}

func (tomlCodec) lines(block []byte) [][]byte { return splitLines(block) }

func (tomlCodec) decode(block []byte) (map[string]any, error) {
	raw := map[string]any{}
	if err := toml.Unmarshal(block, &raw); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSyntax, err)
	}
	fields := tomlJSONValue(raw).(map[string]any)
	exprs, err := tomlExprs(block)
	if err != nil {
		return nil, err
	}
	// The decoder parses dates, and formatting them again would not give
	// back what the file says ("2026-01-01 10:00:00Z", ".50"). Put the
	// source text back wherever a date sits at a plain key path.
	var table []string
	for _, x := range exprs {
		if x.table {
			table = x.path
			continue
		}
		if x.date == "" {
			continue
		}
		path := append(append([]string{}, table...), x.path...)
		m := fields
		for _, p := range path[:len(path)-1] {
			next, ok := m[p].(map[string]any)
			if !ok {
				m = nil // through an array table: left as decoded
				break
			}
			m = next
		}
		if _, isString := m[path[len(path)-1]].(string); m != nil && isString {
			m[path[len(path)-1]] = x.date
		}
	}
	return fields, nil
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
	name    string   // first part of the key or table name
	path    []string // every part of the key or table name
	line    int      // line index where it starts
	endLine int      // line index of its last byte
	table   bool     // [table] or [[array table]] header
	dotted  bool     // key has more than one part: a.b = 1
	date    string   // source text of the value, if it is a date or time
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
	// Line of a byte offset, counted forward from the last one asked for.
	lastOff, lastLine := 0, 0
	lineAt := func(off int) int {
		off = min(max(off, lastOff), len(block))
		lastLine += bytes.Count(block[lastOff:off], []byte("\n"))
		lastOff = off
		return lastLine
	}
	for p.NextExpression() {
		e := p.Expression()
		if e.Kind != unstable.KeyValue && e.Kind != unstable.Table &&
			e.Kind != unstable.ArrayTable {
			continue
		}
		x := tomlExpr{table: e.Kind != unstable.KeyValue}
		first := -1
		for keys := e.Key(); keys.Next(); {
			k := keys.Node()
			if first < 0 {
				first = int(k.Raw.Offset)
			}
			x.path = append(x.path, string(k.Data))
		}
		if len(x.path) == 0 {
			continue
		}
		x.name, x.dotted = x.path[0], len(x.path) > 1
		x.line = lineAt(first)
		x.endLine = x.line
		if !x.table {
			// The expression's range runs to the end of its value, which
			// for a multi-line string or array is some lines further down.
			if end := int(e.Raw.Offset + e.Raw.Length); e.Raw.Length > 0 && end > first {
				x.endLine = lineAt(end - 1)
			}
			switch v := e.Value(); v.Kind {
			case unstable.DateTime, unstable.LocalDateTime, unstable.LocalDate, unstable.LocalTime:
				x.date = string(v.Data)
			}
		}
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
// lines before the next expression are not part of it, but only below the
// value's own last line: a multi-line string may end on a line that looks
// like a comment.
func tomlExprEnd(exprs []tomlExpr, i int, lines [][]byte) int {
	end := len(lines)
	if i+1 < len(exprs) {
		end = exprs[i+1].line
	}
	floor := min(max(exprs[i].line, exprs[i].endLine)+1, end)
	for end > floor {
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
	last := -1
	for i, x := range exprs {
		if x.table {
			break
		}
		last = i
	}
	if last < 0 {
		return 0
	}
	return tomlExprEnd(exprs, last, splitLines(block))
}

func (tomlCodec) encode(key string, v any, old []byte, eol string) ([]byte, error) {
	prefix, suffix := []byte(tomlKey(key)+" = "), []byte(eol)
	literal, wasDate, wasFloat := false, false, false
	if lines := splitLines(old); len(lines) > 0 {
		first := lines[0]
		if start := tomlValueStart(first); start >= 0 {
			prefix = first[:start]
			if len(lines) == 1 {
				if end := tomlTokenEnd(first, start); end >= 0 && tomlOnlyComment(first[end:]) {
					suffix = first[end:]
					tok := first[start:end]
					literal = len(tok) >= 2 && tok[0] == '\'' &&
						!bytes.HasPrefix(tok, []byte("'''"))
					wasDate = tomlIsDate(string(tok))
					wasFloat = tomlIsFloat(string(tok))
				}
			}
		}
	}
	var tok string
	var err error
	f, isFloat := v.(float64)
	switch s, isString := v.(string); {
	case isFloat && wasFloat && f == math.Trunc(f) && math.Abs(f) < 1<<53:
		tok = strconv.FormatInt(int64(f), 10) + ".0" // the key held a float: keep it one
	case isString && wasDate && tomlIsDate(s):
		tok = s // a date stays a date
	case isString && literal && !strings.Contains(s, "'") && !needsEscapes(s):
		tok = "'" + s + "'"
	default:
		tok, err = tomlValue(v, old)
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

// tomlIsFloat reports whether s is a bare TOML float.
func tomlIsFloat(s string) bool {
	if s == "" || strings.ContainsAny(s, "\r\n#\"'") {
		return false
	}
	raw := map[string]any{}
	if toml.Unmarshal([]byte("k = "+s+"\n"), &raw) != nil {
		return false
	}
	_, ok := raw["k"].(float64)
	return ok
}

// tomlValue writes a normalized value on one line, its keys in the order old has them.
func tomlValue(v any, old []byte) (string, error) {
	switch v := v.(type) {
	case nil:
		return "", fmt.Errorf("%w: TOML has no null value", ErrUnsupported)
	case string:
		if bareDate.Match(old) && tomlIsDate(v) {
			return v, nil // a date in a list or a table stays one
		}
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
		// A whole number is written as an integer: numbers from a
		// JavaScript caller are all float64. encode adds ".0" back when
		// the key held a float.
		s, _ := formatFloat(v)
		return s, nil
	case []any:
		toks := make([]string, len(v))
		for i, e := range v {
			tok, err := tomlValue(e, old)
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
		keys := keysAsWritten(v, old)
		toks := make([]string, len(keys))
		for i, k := range keys {
			tok, err := tomlValue(v[k], old)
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
