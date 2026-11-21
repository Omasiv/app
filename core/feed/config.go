package feed

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/webxsid/pressroom/core/frontmatter"
)

// config is a generator's config file, edited through the frontmatter line
// patcher: the whole file is wrapped as a frontmatter block, so only changed
// keys' lines change and every edit is checked by parsing it back.
type config struct {
	path     string
	fields   map[string]any
	doc      *frontmatter.Doc // nil when readOnly
	readOnly string           // why the file can't be edited, "" if it can
	bom      []byte
	open     string // delimiter line added in front ("" if the file had its own)
	close    string // delimiter line added at the end
	addedEOL bool   // the file had no final line ending; one was added
}

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

func readConfig(site fs.FS, name string) (*config, error) {
	src, err := fs.ReadFile(site, name)
	if err != nil {
		return nil, err
	}
	c := &config{path: name}
	if path.Ext(name) == ".json" {
		if err := json.Unmarshal(src, &c.fields); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		c.readOnly = name + " is JSON, which the app shows but doesn't edit"
		return c, nil
	}
	if bytes.HasPrefix(src, utf8BOM) {
		c.bom, src = utf8BOM, src[len(utf8BOM):]
	}
	delim := "---"
	if path.Ext(name) == ".toml" {
		delim = "+++"
	}
	eol := "\n"
	if bytes.Contains(src, []byte("\r\n")) {
		eol = "\r\n"
	}
	body := string(src)
	if body != "" && !strings.HasSuffix(body, "\n") {
		body += eol
		c.addedEOL = true
	}
	lines := strings.SplitAfter(body, "\n")
	firstIsDelim := delim == "---" && len(lines) > 0 && strings.TrimSpace(lines[0]) == "---"
	for i, l := range lines {
		t := strings.TrimRight(l, " \t\r\n")
		if (t == delim || (delim == "---" && t == "...")) && !(i == 0 && firstIsDelim) {
			return c.fallback(
				src,
				fmt.Sprintf("%s has a %q line, which the app doesn't edit around", name, t),
			)
		}
	}
	if !firstIsDelim {
		c.open = delim + eol
	}
	c.close = delim + eol
	c.doc, err = frontmatter.Parse([]byte(c.open + body + c.close))
	if err != nil {
		return c.fallback(src, fmt.Sprintf("%s can't be edited safely: %v", name, err))
	}
	c.fields = c.doc.Fields()
	return c, nil
}

// fallback reads the fields without the patcher and marks the file read-only.
func (c *config) fallback(src []byte, why string) (*config, error) {
	c.doc, c.readOnly = nil, why
	f := map[string]any{}
	delim := "---\n"
	if path.Ext(c.path) == ".toml" {
		delim = "+++\n"
	}
	// Only the part before a second document or a stray delimiter is read.
	var head []string
	for i, l := range strings.SplitAfter(strings.ReplaceAll(string(src), "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(l)
		if t == "---" || t == "..." || t == "+++" {
			if i == 0 {
				continue
			}
			break
		}
		head = append(head, l)
	}
	body := strings.Join(head, "")
	if !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	d, err := frontmatter.Parse([]byte(delim + body + delim))
	if err == nil {
		f = d.Fields()
	}
	c.fields = f
	return c, nil
}

func (c *config) set(key string, v any) error {
	if c.doc == nil {
		return fmt.Errorf("feed: %s", c.readOnly)
	}
	if err := c.doc.Set(key, v); err != nil {
		return fmt.Errorf("feed: %s: %s: %w", c.path, key, err)
	}
	c.fields = c.doc.Fields()
	return nil
}

func (c *config) del(key string) error {
	if c.doc == nil {
		return fmt.Errorf("feed: %s", c.readOnly)
	}
	if err := c.doc.Delete(key); err != nil {
		return fmt.Errorf("feed: %s: %s: %w", c.path, key, err)
	}
	c.fields = c.doc.Fields()
	return nil
}

// bytes is the file as it now stands.
func (c *config) bytes() []byte {
	b := string(c.doc.Bytes())
	b = strings.TrimPrefix(b, c.open)
	b = strings.TrimSuffix(b, c.close)
	if c.addedEOL {
		b = strings.TrimSuffix(strings.TrimSuffix(b, "\n"), "\r")
	}
	return append(append([]byte(nil), c.bom...), b...)
}

// lookup finds key case-insensitively (Hugo's keys are), returning the
// spelling the file uses.
func lookup(m map[string]any, key string) (string, any, bool) {
	if v, ok := m[key]; ok {
		return key, v, true
	}
	for k, v := range m {
		if strings.EqualFold(k, key) {
			return k, v, true
		}
	}
	return "", nil, false
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func num(v any) (int, bool) {
	switch n := v.(type) {
	case int64:
		return int(n), true
	case float64:
		return int(n), true
	case int:
		return n, true
	}
	return 0, false
}

func list(v any) []string {
	var out []string
	switch l := v.(type) {
	case []any:
		for _, x := range l {
			if s, ok := x.(string); ok {
				out = append(out, s)
			}
		}
	case string:
		out = append(out, l)
	}
	return out
}

func anyList(xs []string) []any {
	out := make([]any, len(xs))
	for i, x := range xs {
		out[i] = x
	}
	return out
}

func copyMap(v any) map[string]any {
	out := map[string]any{}
	if m, ok := v.(map[string]any); ok {
		for k, x := range m {
			out[k] = x
		}
	}
	return out
}

func exists(site fs.FS, name string) bool {
	info, err := fs.Stat(site, name)
	return err == nil && info.Mode().IsRegular()
}

func firstFile(site fs.FS, names ...string) string {
	for _, n := range names {
		if exists(site, n) {
			return n
		}
	}
	return ""
}
