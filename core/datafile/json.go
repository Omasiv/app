package datafile

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// jsonFile is a JSON object kept in order, re-encoded in the file's own
// style: its indent, its line ending, and whether it ends with one.
type jsonFile struct {
	root   *object
	indent string // "" = compact
	eol    string
	final  bool // ends with a line ending
}

type member struct {
	key string
	val any // string, json.Number, bool, nil, []any, *object
}

type object struct{ members []member }

func (f *File) openJSON(src []byte) error {
	dec := json.NewDecoder(bytes.NewReader(src))
	dec.UseNumber()
	v, err := decodeOrdered(dec)
	if err != nil {
		return fmt.Errorf("datafile: %s: %w", f.name, err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return fmt.Errorf("datafile: %s: more than one JSON value", f.name)
	}
	root, ok := v.(*object)
	if !ok {
		return fmt.Errorf("datafile: %s: not a JSON object", f.name)
	}
	j := &jsonFile{root: root, eol: "\n"}
	if bytes.Contains(src, []byte("\r\n")) {
		j.eol = "\r\n"
	}
	j.final = bytes.HasSuffix(src, []byte("\n"))
	// The indent is whatever the first member line starts with.
	if i := bytes.IndexByte(src, '\n'); i >= 0 {
		rest := src[i+1:]
		j.indent = string(rest[:len(rest)-len(bytes.TrimLeft(rest, " \t"))])
	}
	if len(root.members) == 0 {
		j.indent = "  " // an empty file has no style of its own to keep
	}
	f.fields, f.keys = plain(root).(map[string]any), keysOf(root)
	if !bytes.Equal(j.bytes(), src) {
		f.readOnly = f.name + " is formatted in a way the app can't keep, so it's shown but not edited"
		return nil
	}
	f.js = j
	return nil
}

func decodeOrdered(dec *json.Decoder) (any, error) {
	t, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := t.(type) {
	case json.Delim:
		switch t {
		case '{':
			o := &object{}
			seen := map[string]bool{}
			for dec.More() {
				k, err := dec.Token()
				if err != nil {
					return nil, err
				}
				key := k.(string)
				if seen[key] {
					return nil, fmt.Errorf("key %q appears twice", key)
				}
				seen[key] = true
				v, err := decodeOrdered(dec)
				if err != nil {
					return nil, err
				}
				o.members = append(o.members, member{key, v})
			}
			_, err := dec.Token()
			return o, err
		case '[':
			a := []any{}
			for dec.More() {
				v, err := decodeOrdered(dec)
				if err != nil {
					return nil, err
				}
				a = append(a, v)
			}
			_, err := dec.Token()
			return a, err
		}
		return nil, errors.New("unexpected delimiter")
	}
	return t, nil
}

// plain converts to frontmatter-style values: map[string]any, int64, float64.
func plain(v any) any {
	switch v := v.(type) {
	case *object:
		m := make(map[string]any, len(v.members))
		for _, x := range v.members {
			m[x.key] = plain(x.val)
		}
		return m
	case []any:
		out := make([]any, len(v))
		for i, x := range v {
			out[i] = plain(x)
		}
		return out
	case json.Number:
		if i, err := strconv.ParseInt(string(v), 10, 64); err == nil {
			return i
		}
		f, _ := v.Float64()
		return f
	}
	return v
}

func keysOf(o *object) []string {
	out := make([]string, len(o.members))
	for i, m := range o.members {
		out[i] = m.key
	}
	return out
}

// ordered turns a value from the editor into an ordered one, keeping the
// key order of old where the keys match; new keys go after, sorted.
func ordered(v any, old any) (any, error) {
	switch v := v.(type) {
	case map[string]any:
		o := &object{}
		prev, _ := old.(*object)
		done := map[string]bool{}
		if prev != nil {
			for _, m := range prev.members {
				if nv, ok := v[m.key]; ok {
					x, err := ordered(nv, m.val)
					if err != nil {
						return nil, err
					}
					o.members = append(o.members, member{m.key, x})
					done[m.key] = true
				}
			}
		}
		var rest []string
		for k := range v {
			if !done[k] {
				rest = append(rest, k)
			}
		}
		sort.Strings(rest)
		for _, k := range rest {
			x, err := ordered(v[k], nil)
			if err != nil {
				return nil, err
			}
			o.members = append(o.members, member{k, x})
		}
		return o, nil
	case []any:
		prev, _ := old.([]any)
		out := make([]any, len(v))
		for i, x := range v {
			var p any
			if len(prev) > 0 {
				p = prev[min(i, len(prev)-1)] // a new item has its keys in the order of the last one
			}
			y, err := ordered(x, p)
			if err != nil {
				return nil, err
			}
			out[i] = y
		}
		return out, nil
	case []string:
		out := make([]any, len(v))
		for i, x := range v {
			out[i] = x
		}
		return out, nil
	case string, bool, nil:
		return v, nil
	case int:
		return json.Number(strconv.Itoa(v)), nil
	case int64:
		return json.Number(strconv.FormatInt(v, 10)), nil
	case float64:
		b, err := json.Marshal(v)
		return json.Number(b), err
	case json.Number:
		return v, nil
	}
	return nil, fmt.Errorf("datafile: can't write a %T to JSON", v)
}

func (j *jsonFile) set(key string, v any, f *File) error {
	var old any
	at := -1
	for i, m := range j.root.members {
		if m.key == key {
			old, at = m.val, i
		}
	}
	if at >= 0 && sameJSON(plain(old), plainOf(v)) {
		return nil
	}
	x, err := ordered(v, old)
	if err != nil {
		return err
	}
	next := &object{members: append([]member{}, j.root.members...)}
	if at >= 0 {
		next.members[at] = member{key, x}
	} else {
		next.members = append(next.members, member{key, x})
	}
	return j.commit(next, f)
}

func (j *jsonFile) del(key string, f *File) error {
	next := &object{}
	for _, m := range j.root.members {
		if m.key != key {
			next.members = append(next.members, m)
		}
	}
	return j.commit(next, f)
}

// commit keeps next only if it encodes to JSON that reads back as next.
func (j *jsonFile) commit(next *object, f *File) error {
	prev := j.root
	j.root = next
	out := j.bytes()
	var got any
	if err := json.Unmarshal(out, &got); err != nil || !sameJSON(got, plainJSON(next)) {
		j.root = prev
		return fmt.Errorf(
			"datafile: %s: the edit didn't read back as written; nothing was changed",
			f.name,
		)
	}
	f.fields, f.keys = plain(next).(map[string]any), keysOf(next)
	return nil
}

// plainOf is v as the decoder would return it, for comparing.
func plainOf(v any) any {
	x, err := ordered(v, nil)
	if err != nil {
		return v
	}
	return plain(x)
}

// plainJSON is the value as encoding/json reads it (float64 numbers).
func plainJSON(o *object) any {
	var v any
	b, _ := json.Marshal(plain(o))
	_ = json.Unmarshal(b, &v)
	return v
}

func (j *jsonFile) bytes() []byte {
	var b strings.Builder
	j.write(&b, j.root, "")
	if j.final {
		b.WriteString(j.eol)
	}
	return []byte(b.String())
}

func (j *jsonFile) write(b *strings.Builder, v any, at string) {
	nl := func(depth string) {
		if j.indent != "" {
			b.WriteString(j.eol + depth)
		}
	}
	sep := ":"
	if j.indent != "" {
		sep = ": "
	}
	switch v := v.(type) {
	case *object:
		if len(v.members) == 0 {
			b.WriteString("{}")
			return
		}
		b.WriteString("{")
		for i, m := range v.members {
			if i > 0 {
				b.WriteString(",")
			}
			nl(at + j.indent)
			b.WriteString(quote(m.key) + sep)
			j.write(b, m.val, at+j.indent)
		}
		nl(at)
		b.WriteString("}")
	case []any:
		if len(v) == 0 {
			b.WriteString("[]")
			return
		}
		b.WriteString("[")
		for i, x := range v {
			if i > 0 {
				b.WriteString(",")
			}
			nl(at + j.indent)
			j.write(b, x, at+j.indent)
		}
		nl(at)
		b.WriteString("]")
	case string:
		b.WriteString(quote(v))
	case json.Number:
		b.WriteString(string(v))
	case bool:
		b.WriteString(strconv.FormatBool(v))
	case nil:
		b.WriteString("null")
	}
}

// quote writes a JSON string without escaping <, > and & (as most tools do).
func quote(s string) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.TrimSuffix(b.String(), "\n")
}
