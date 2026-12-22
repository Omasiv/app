package schema

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// WriteOmasiv returns omasiv.yml with collections replaced by cs.
// existing is the current file, or nil to write a new one (then media, if
// configured rather than guessed, is written too, so the new file stands on
// its own: omasiv.yml takes precedence over every other config).
//
// Only the collections block changes: every other line of an existing file
// stays byte-identical (hard rule 5), and if cs equals what the file already
// says, existing is returned as is. The result is checked by parsing it back.
func WriteOmasiv(existing []byte, cs []Collection, media []Media) ([]byte, error) {
	want := make([]Collection, len(cs))
	for i, c := range cs {
		c.Fields = cloneFields(c.Fields)
		finishCollection(&c)
		want[i] = c
	}
	want = canon(want)
	if err := (Schema{Collections: want, Media: media}).Validate(); err != nil {
		return nil, err
	}
	block, err := collectionsBlock(want)
	if err != nil {
		return nil, err
	}

	var out []byte
	if existing == nil {
		var b bytes.Buffer
		b.WriteString(
			"# Content model for this site (see spec/omasiv.schema.json)\nversion: 1\n",
		)
		if m := configuredMedia(media); len(m) > 0 {
			mb, err := mediaBlock(m)
			if err != nil {
				return nil, err
			}
			b.Write(mb)
		}
		b.Write(block)
		out = b.Bytes()
	} else {
		old, err := ParseOmasiv(existing)
		if err == nil && reflect.DeepEqual(canon(old.Collections), want) {
			return existing, nil
		}
		if out, err = spliceCollections(existing, block); err != nil {
			return nil, err
		}
	}

	got, err := ParseOmasiv(out)
	if err != nil {
		return nil, fmt.Errorf("schema: the written config does not read back: %w", err)
	}
	if read := canon(got.Collections); !reflect.DeepEqual(read, want) {
		return nil, fmt.Errorf("schema: the written config reads back differently: %s", difference(want, read))
	}
	return out, nil
}

// canon makes parsed collections comparable with what WriteOmasiv builds.
func canon(cs []Collection) []Collection {
	out := make([]Collection, len(cs))
	for i, c := range cs {
		c.Fields = cloneFields(c.Fields)
		if c.Fields == nil {
			c.Fields = []Field{}
		}
		c.URLGuess = "" // a guess is never written, so never compared
		c.View = canonView(c.View)
		out[i] = c
	}
	return out
}

// canonView makes a list view comparable with what the parser reads: empty lists are none, and a view with nothing set
// is no view, since neither is written.
func canonView(v *ListView) *ListView {
	if v == nil {
		return nil
	}
	none := func(xs []string) []string {
		if len(xs) == 0 {
			return nil
		}
		return append([]string(nil), xs...)
	}
	out := ListView{Fields: none(v.Fields), Sort: none(v.Sort), Search: none(v.Search)}
	if d := v.Default; d != nil && (d.Sort != "" || d.Order != "") {
		out.Default = &ListDefault{Sort: d.Sort, Order: d.Order}
	}
	if out.Fields == nil && out.Sort == nil && out.Search == nil && out.Default == nil {
		return nil
	}
	return &out
}

// cloneFields copies fs; an empty list of sub-fields becomes nil, as the
// parser reads a field without "fields:".
func cloneFields(fs []Field) []Field {
	if len(fs) == 0 {
		return nil
	}
	out := make([]Field, len(fs))
	for i, f := range fs {
		f.Options = append([]string(nil), f.Options...)
		f.Fields = cloneFields(f.Fields)
		out[i] = f
	}
	return out
}

func configuredMedia(ms []Media) []Media {
	var out []Media
	for _, m := range ms {
		if !m.Inferred {
			out = append(out, m)
		}
	}
	return out
}

// spliceCollections replaces the top-level collections key (and its value)
// with block, keeping every other line, including the comments above the
// next key. A file without the key gets the block appended.
func spliceCollections(src, block []byte) ([]byte, error) {
	return spliceKey(src, "collections", block)
}

// spliceKey is spliceCollections for any top-level key; an empty block removes the key.
func spliceKey(src []byte, key string, block []byte) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrConfig, err)
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%w: omasiv.yml must be a mapping", ErrConfig)
	}
	// Only an all-CRLF file is written back as CRLF; a mixed one keeps LF
	// in the new block and every other line as it was.
	crlf := bytes.Count(src, []byte("\r\n")) == bytes.Count(src, []byte("\n"))
	text := string(src)
	if crlf {
		text = strings.ReplaceAll(text, "\r\n", "\n")
	}
	lines := strings.SplitAfter(text, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	root := doc.Content[0]
	start, end := -1, -1
	for i := 0; i+1 < len(root.Content); i += 2 {
		k := root.Content[i]
		if k.Value != key {
			continue
		}
		if k.Column != 1 {
			return nil, fmt.Errorf(
				"%w: omasiv.yml: %s must be a top-level key on its own line",
				ErrConfig,
				key,
			)
		}
		if v := root.Content[i+1]; v.Anchor != "" || hasAnchor(v) {
			return nil, fmt.Errorf(
				"%w: omasiv.yml: the %s block defines a YAML anchor; remove it to edit it here",
				ErrConfig,
				key,
			)
		}
		start = k.Line - 1
		end = blockEnd(lines, start)
		break
	}
	var b strings.Builder
	if start < 0 && len(block) == 0 {
		return src, nil
	}
	if start < 0 {
		b.WriteString(text)
		if !strings.HasSuffix(text, "\n") {
			b.WriteString("\n")
		}
		b.Write(block)
	} else {
		b.WriteString(strings.Join(lines[:start], ""))
		b.Write(block)
		b.WriteString(strings.Join(lines[end:], ""))
	}
	out := b.String()
	if crlf {
		out = strings.ReplaceAll(out, "\n", "\r\n")
	} else if bytes.Contains(src, []byte("\r\n")) {
		return nil, fmt.Errorf("%w: omasiv.yml mixes line endings; save it with one kind to edit collections here", ErrConfig)
	}
	return []byte(out), nil
}

// scalar is always a string, so the encoder quotes null, ~, true, 1 and the like.
func scalar(
	v string,
) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v}
}

// blockEnd is the line after the collections value that starts on line
// start: the indented lines and column-0 "- " items below it, and column-0
// comments only when more of the block follows them. Comments, blank lines,
// document markers and keys after the block are left alone.
func blockEnd(lines []string, start int) int {
	inBlock := func(l string) bool {
		return strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t") ||
			(strings.HasPrefix(l, "-") && !strings.HasPrefix(l, "---"))
	}
	blank := func(l string) bool { return strings.TrimSpace(l) == "" }
	comment := func(l string) bool { return strings.HasPrefix(l, "#") }
	last := start // last line that belongs to the block
	for i := start + 1; i < len(lines); i++ {
		l := lines[i]
		switch {
		case inBlock(l):
			last = i
		case blank(l):
		case comment(l):
			// Part of the block only if the block goes on after it.
			k := i + 1
			for k < len(lines) && (blank(lines[k]) || comment(lines[k])) {
				k++
			}
			if k < len(lines) && inBlock(lines[k]) {
				i = k - 1
				continue
			}
			return last + 1
		default:
			return last + 1
		}
	}
	return last + 1
}

func hasAnchor(n *yaml.Node) bool {
	for _, c := range n.Content {
		if c.Anchor != "" || hasAnchor(c) {
			return true
		}
	}
	return false
}

func pair(m *yaml.Node, k string, v *yaml.Node) {
	m.Content = append(m.Content, scalar(k), v)
}

// collectionsBlock renders "collections:" and its list; defaults are left
// out (a label that is just the name, {slug}.md, YAML frontmatter).
func collectionsBlock(cs []Collection) ([]byte, error) {
	seq := &yaml.Node{Kind: yaml.SequenceNode}
	for _, c := range cs {
		m := &yaml.Node{Kind: yaml.MappingNode}
		pair(m, "name", scalar(c.Name))
		if c.Label != labelFor(c.Name) {
			pair(m, "label", scalar(c.Label))
		}
		if c.Icon != "" {
			pair(m, "icon", scalar(c.Icon))
		}
		pair(m, "path", scalar(c.Path))
		if c.Filename != "{slug}.md" {
			pair(m, "filename", scalar(c.Filename))
		}
		if c.URL != "" {
			pair(m, "url", scalar(c.URL))
		}
		if c.Format != YAMLFrontmatter {
			pair(m, "format", scalar(string(c.Format)))
		}
		if !c.View.isEmpty() {
			pair(m, "view", viewNode(c.View))
		}
		pair(m, "fields", fieldsNode(c.Fields))
		seq.Content = append(seq.Content, m)
	}
	root := &yaml.Node{Kind: yaml.MappingNode}
	pair(root, "collections", seq)
	return encodeNode(root)
}

func fieldsNode(fs []Field) *yaml.Node {
	seq := &yaml.Node{Kind: yaml.SequenceNode}
	for _, f := range fs {
		m := &yaml.Node{Kind: yaml.MappingNode}
		pair(m, "name", scalar(f.Name))
		pair(m, "type", scalar(string(f.Type)))
		if f.Label != labelFor(f.Name) {
			pair(m, "label", scalar(f.Label))
		}
		if f.Required {
			pair(m, "required", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: "true"})
		}
		for _, kv := range []struct {
			key string
			v   *float64
		}{{"min", f.Min}, {"max", f.Max}} {
			if kv.v != nil {
				tag := "!!float"
				if *kv.v == float64(int64(*kv.v)) {
					tag = "!!int"
				}
				pair(
					m,
					kv.key,
					&yaml.Node{
						Kind:  yaml.ScalarNode,
						Tag:   tag,
						Value: strconv.FormatFloat(*kv.v, 'f', -1, 64),
					},
				)
			}
		}
		if f.Pattern != "" {
			pair(m, "pattern", scalar(f.Pattern))
		}
		if f.Unique {
			pair(m, "unique", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: "true"})
		}
		if f.Message != "" {
			pair(m, "message", scalar(f.Message))
		}
		if len(f.Options) > 0 {
			o := &yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle}
			for _, v := range f.Options {
				o.Content = append(
					o.Content,
					&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v},
				)
			}
			pair(m, "options", o)
		}
		if f.Type == List && f.Of != "" && (f.Of != String || len(f.Fields) != 0) &&
			(f.Of != Object || len(f.Fields) == 0) {
			pair(m, "of", scalar(string(f.Of)))
		}
		if f.Media != "" {
			pair(m, "media", scalar(f.Media))
		}
		for _, kv := range [][2]string{{"to", f.To}, {"file", f.File}, {"key", f.Key}} {
			if kv[1] != "" {
				pair(m, kv[0], scalar(kv[1]))
			}
		}
		if len(f.Fields) > 0 {
			pair(m, "fields", fieldsNode(f.Fields))
		} else {
			m.Style = yaml.FlowStyle
		}
		seq.Content = append(seq.Content, m)
	}
	return seq
}

func mediaBlock(ms []Media) ([]byte, error) {
	items := &yaml.Node{Kind: yaml.SequenceNode}
	for _, m := range ms {
		n := &yaml.Node{Kind: yaml.MappingNode}
		if m.Name != "" && m.Name != DefaultMediaName {
			pair(n, "name", scalar(m.Name))
		}
		if m.Storage != "" && m.Storage != StorageRepo {
			pair(n, "storage", scalar(string(m.Storage)))
		}
		if m.Input != "" {
			pair(n, "input", scalar(m.Input))
		}
		if m.Output != "" {
			pair(n, "output", scalar(m.Output))
		}
		if m.MaxWidth > 0 {
			pair(
				n,
				"maxWidth",
				&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: fmt.Sprint(m.MaxWidth)},
			)
		}
		if c := m.S3; c != nil {
			s := &yaml.Node{Kind: yaml.MappingNode}
			for _, kv := range [][2]string{{"endpoint", c.Endpoint}, {"bucket", c.Bucket}, {"publicUrl", c.PublicURL}, {"prefix", c.Prefix}} {
				if kv[1] != "" {
					pair(s, kv[0], scalar(kv[1]))
				}
			}
			pair(n, "s3", s)
		}
		items.Content = append(items.Content, n)
	}
	root := &yaml.Node{Kind: yaml.MappingNode}
	if len(ms) == 1 && (ms[0].Name == "" || ms[0].Name == DefaultMediaName) {
		pair(root, "media", items.Content[0])
	} else {
		pair(root, "media", items)
	}
	return encodeNode(root)
}

func encodeNode(n *yaml.Node) ([]byte, error) {
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(n); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// FilesBlock is a omasiv.yml "files:" block for files, to append to a
// new file.
func FilesBlock(files []File) ([]byte, error) {
	type fieldOut struct {
		Name     string     `yaml:"name"`
		Label    string     `yaml:"label,omitempty"`
		Type     FieldType  `yaml:"type"`
		Required bool       `yaml:"required,omitempty"`
		Min      *float64   `yaml:"min,omitempty"`
		Max      *float64   `yaml:"max,omitempty"`
		Pattern  string     `yaml:"pattern,omitempty"`
		Unique   bool       `yaml:"unique,omitempty"`
		Message  string     `yaml:"message,omitempty"`
		Options  []string   `yaml:"options,omitempty"`
		Of       FieldType  `yaml:"of,omitempty"`
		Fields   []fieldOut `yaml:"fields,omitempty"`
		Media    string     `yaml:"media,omitempty"`
		To       string     `yaml:"to,omitempty"`
		File     string     `yaml:"file,omitempty"`
		Key      string     `yaml:"key,omitempty"`
	}
	var conv func([]Field) []fieldOut
	conv = func(fs []Field) []fieldOut {
		out := make([]fieldOut, len(fs))
		for i, f := range fs {
			out[i] = fieldOut{
				f.Name,
				f.Label,
				f.Type,
				f.Required,
				f.Min,
				f.Max,
				f.Pattern,
				f.Unique,
				f.Message,
				f.Options,
				f.Of,
				conv(f.Fields),
				f.Media,
				f.To,
				f.File,
				f.Key,
			}
		}
		return out
	}
	type fileOut struct {
		Name    string     `yaml:"name"`
		Label   string     `yaml:"label,omitempty"`
		Path    string     `yaml:"path"`
		Section string     `yaml:"section,omitempty"`
		Fields  []fieldOut `yaml:"fields,omitempty"`
	}
	list := make([]fileOut, len(files))
	for i, f := range files {
		list[i] = fileOut{f.Name, f.Label, f.Path, f.Section, conv(f.Fields)}
	}
	return yaml.Marshal(map[string]any{"files": list})
}

// WriteMedia writes a site's media targets to omasiv.yml. With no existing
// file it writes a new one holding collections and media; otherwise only the
// media key changes and every other line stays byte-identical. An empty list
// removes the key.
func WriteMedia(existing []byte, collections []Collection, media []Media) ([]byte, error) {
	media = append([]Media(nil), media...)
	for i := range media {
		m := &media[i]
		m.Inferred = false
		if m.Storage == "" {
			m.Storage = StorageRepo
		}
		if m.Storage == StorageRepo {
			r := repoMedia(m.Input, m.Output)
			m.Input, m.Output = r.Input, r.Output
		}
	}
	if err := (Schema{Collections: collections, Media: media}).Validate(); err != nil {
		return nil, err
	}
	if existing == nil {
		return WriteOmasiv(nil, collections, media)
	}
	if old, err := ParseOmasiv(existing); err == nil &&
		reflect.DeepEqual(configuredMedia(old.Media), configuredMedia(media)) {
		return existing, nil
	}
	var block []byte
	if len(media) > 0 {
		var err error
		if block, err = mediaBlock(media); err != nil {
			return nil, err
		}
	}
	out, err := spliceKey(existing, "media", block)
	if err != nil {
		return nil, err
	}
	got, err := ParseOmasiv(out)
	if err != nil {
		return nil, fmt.Errorf("schema: the written config does not read back: %w", err)
	}
	if !reflect.DeepEqual(configuredMedia(got.Media), configuredMedia(media)) {
		return nil, errors.New("schema: the written media reads back differently")
	}
	return out, nil
}

// difference says where two lists of collections first differ, for the error that refuses a write: the collection, the
// part of it, and both versions as JSON.
func difference(wrote, read []Collection) string {
	if len(wrote) != len(read) {
		return fmt.Sprintf("wrote %d collections, read back %d", len(wrote), len(read))
	}
	show := func(v any) string {
		b, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprintf("%+v", v)
		}
		return string(b)
	}
	for i := range wrote {
		w, r := wrote[i], read[i]
		if reflect.DeepEqual(w, r) {
			continue
		}
		at := fmt.Sprintf("collection %q", w.Name)
		if len(w.Fields) != len(r.Fields) {
			return fmt.Sprintf("%s: wrote %d fields, read back %d", at, len(w.Fields), len(r.Fields))
		}
		for j := range w.Fields {
			if !reflect.DeepEqual(w.Fields[j], r.Fields[j]) {
				return fmt.Sprintf("%s: field %q: wrote %s, read back %s", at, w.Fields[j].Name, show(w.Fields[j]), show(r.Fields[j]))
			}
		}
		if !reflect.DeepEqual(w.View, r.View) {
			return fmt.Sprintf("%s: list view: wrote %s, read back %s", at, show(w.View), show(r.View))
		}
		w.Fields, r.Fields, w.View, r.View = nil, nil, nil, nil
		return fmt.Sprintf("%s: wrote %s, read back %s", at, show(w), show(r))
	}
	return "no difference found"
}
