package frontmatter

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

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
