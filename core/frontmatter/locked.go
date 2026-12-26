package frontmatter

// Why a value is locked.
const (
	LockedComments = "comments" // a change would lose comments in it
	LockedLayout   = "layout"   // it is written in a way that can't be changed on its own, such as TOML tables
)

// Locked says which of a file's top-level lists and mappings can't be edited, and why. set tries an edit on a copy of the
// file, refusing one that loses comments when keepComments is true.
func Locked(fields map[string]any, set func(key string, v any, keepComments bool) error) map[string]string {
	out := map[string]string{}
	for k, v := range fields {
		var other any
		switch v := v.(type) {
		case []any:
			more := any("x")
			if len(v) > 0 {
				more = v[0]
			}
			other = append(append([]any{}, v...), more)
		case map[string]any:
			m := map[string]any{"x": "x"}
			for name, x := range v {
				m[name+"x"] = x
			}
			other = m
		default:
			continue
		}
		switch {
		case set(k, other, true) == nil:
		case set(k, other, false) == nil:
			out[k] = LockedComments
		default:
			out[k] = LockedLayout
		}
	}
	return out
}

// Locked says which lists and mappings Set can't change in this file, all of them LockedLayout.
func (d *Doc) Locked() map[string]string {
	if d.p.format == JSON {
		return map[string]string{}
	}
	return Locked(d.fields, func(key string, v any, _ bool) error {
		c := *d // the edit is made to a copy and thrown away
		return c.Set(key, v)
	})
}
