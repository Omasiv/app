package datafile

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"gopkg.in/yaml.v3"
)

// tomlHeader is a table header at the start of a line: [a], [a.b], [[a]].
var tomlHeader = regexp.MustCompile(`^\[\[?\s*([^\[\]#]+?)\s*\]\]?\s*(#.*)?$`)

// openSection finds the section's lines and wraps them.
func (f *File) openSection(src []byte) error {
	lines := splitLines(src)
	trim := func(l string) string { return strings.TrimRight(l, "\r\n") }
	start, end := -1, len(lines)
	if f.kind == TOML {
		for i, l := range lines {
			m := tomlHeader.FindStringSubmatch(trim(l))
			if m == nil {
				continue
			}
			name := strings.Trim(strings.TrimSpace(m[1]), `"'`)
			switch {
			case start < 0 && name == f.section && !strings.HasPrefix(l, "[["):
				start = i
			case start >= 0 && end == len(lines):
				end = i
			}
			if name != f.section && strings.HasPrefix(name, f.section+".") {
				f.notes = append(
					f.notes,
					fmt.Sprintf("[%s] is a table of its own; edit it in %s", name, f.name),
				)
			}
		}
	} else {
		head := regexp.MustCompile(`^` + regexp.QuoteMeta(f.section) + `:\s*(#.*)?$`)
		for i, l := range lines {
			if start < 0 {
				if head.MatchString(trim(l)) {
					start = i
				}
				continue
			}
			t := trim(l)
			if t != "" && t[0] != ' ' && t[0] != '\t' && t[0] != '#' {
				end = i
				break
			}
		}
		// Comments and blank lines at the end belong to what follows.
		for end > start+1 && start >= 0 {
			t := strings.TrimSpace(lines[end-1])
			if t != "" && !strings.HasPrefix(t, "#") {
				break
			}
			end--
		}
	}
	if start < 0 {
		if _, ok := f.whole[f.section]; ok {
			return f.fallback(
				fmt.Sprintf(
					"%s: %q isn't written as a %s of its own, which the app doesn't edit",
					f.name,
					f.section,
					map[Kind]string{TOML: "[" + f.section + "] table", YAML: "mapping"}[f.kind],
				),
			)
		}
		return f.create(src)
	}
	if v, ok := f.whole[f.section]; ok {
		if _, isMap := v.(map[string]any); !isMap && v != nil {
			return f.fallback(fmt.Sprintf("%s: %q is not a table or mapping", f.name, f.section))
		}
	}
	f.head = []byte(strings.Join(lines[:start+1], ""))
	f.tail = []byte(strings.Join(lines[end:], ""))
	block := strings.Join(lines[start+1:end], "")
	if f.kind == YAML {
		var err error
		if block, err = f.dedent(lines[start+1 : end]); err != nil {
			return f.fallback(err.Error())
		}
	}
	return f.wrap([]byte(block))
}

// create sets up a section the file doesn't have: it's added at the end on
// the first edit. Until then Bytes is the file as it was.
func (f *File) create(src []byte) error {
	eol := "\n"
	if bytes.Contains(src, []byte("\r\n")) {
		eol = "\r\n"
	}
	head := string(src)
	if head != "" && !strings.HasSuffix(head, "\n") {
		head += eol
	}
	if head != "" {
		head += eol
	}
	if f.kind == TOML {
		head += "[" + f.section + "]" + eol
	} else {
		head += f.section + ":" + eol
		f.indent = "  "
	}
	f.head, f.tail = []byte(head), nil
	f.pristine = src
	if err := f.wrap(nil); err != nil {
		return err
	}
	return nil
}

// dedent removes the section's indent from each line, so the lines read as
// a mapping of their own. Every line that isn't empty must have that indent.
func (f *File) dedent(lines []string) (string, error) {
	ind := ""
	for _, l := range lines {
		if t := strings.TrimRight(l, "\r\n"); strings.TrimSpace(t) != "" {
			ind = t[:len(t)-len(strings.TrimLeft(t, " "))]
			break
		}
	}
	if ind == "" && len(lines) > 0 {
		for _, l := range lines {
			if strings.TrimSpace(l) != "" {
				return "", fmt.Errorf(
					"%s: the %q mapping isn't indented with spaces, which the app doesn't edit",
					f.name,
					f.section,
				)
			}
		}
	}
	if ind == "" {
		ind = "  "
	}
	f.indent = ind
	var b strings.Builder
	for _, l := range lines {
		if l == "\n" || l == "\r\n" {
			b.WriteString(l)
			continue
		}
		if t := strings.TrimRight(l, "\r\n"); strings.TrimSpace(t) == "" {
			// A line of only spaces: kept as a marker comment, so join puts
			// its exact bytes back.
			b.WriteString(wsMarker + strconv.Quote(t) + l[len(t):])
			continue
		}
		rest, ok := strings.CutPrefix(l, ind)
		if !ok {
			return "", fmt.Errorf(
				"%s: the %q mapping's lines aren't all indented alike, which the app doesn't edit",
				f.name,
				f.section,
			)
		}
		b.WriteString(rest)
	}
	return b.String(), nil
}

// wsMarker stands in for a line of only spaces while a YAML section is
// de-indented.
const wsMarker = "#pressroom-blank:"

// reindent puts the indent back on every line that isn't empty, and lines
// of only spaces back as they were.
func reindent(b, ind string) string {
	var out strings.Builder
	for _, l := range splitLines([]byte(b)) {
		if l == "\n" || l == "\r\n" || l == "" {
			out.WriteString(l)
			continue
		}
		if rest, ok := strings.CutPrefix(l, wsMarker); ok {
			body := strings.TrimRight(rest, "\r\n")
			if ws, err := strconv.Unquote(body); err == nil {
				out.WriteString(ws + rest[len(body):])
				continue
			}
		}
		out.WriteString(ind + l)
	}
	return out.String()
}

func splitLines(b []byte) []string {
	if len(b) == 0 {
		return nil
	}
	ls := strings.SplitAfter(string(b), "\n")
	if ls[len(ls)-1] == "" {
		ls = ls[:len(ls)-1]
	}
	return ls
}

// decodeWhole reads a whole YAML or TOML file, for comparing before and after.
func decodeWhole(k Kind, src []byte) (map[string]any, error) {
	out := map[string]any{}
	var err error
	if k == TOML {
		err = toml.Unmarshal(src, &out)
	} else {
		err = yaml.Unmarshal(bytes.TrimPrefix(src, utf8BOM), &out)
	}
	if err != nil {
		return nil, err
	}
	if out == nil {
		out = map[string]any{}
	}
	return out, nil
}

func sameJSON(a, b any) bool {
	ja, err1 := json.Marshal(a)
	jb, err2 := json.Marshal(b)
	return err1 == nil && err2 == nil && bytes.Equal(ja, jb)
}

func sortedKeys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
