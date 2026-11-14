package frontmatter

// keySpan locates one top-level key inside the block.
type keySpan struct {
	key        string
	start, end int  // line indexes into the block, end exclusive
	editable   bool // false: written in a way Set cannot rewrite line by line
}

// codec is one frontmatter syntax. It never rewrites a block: it decodes
// values, says which lines each top-level key occupies, and encodes single keys.
type codec interface {
	decode(block []byte) (map[string]any, error)
	spans(block []byte) ([]keySpan, error)
}

// codecFor returns the codec for a format, or nil if it has none (yet).
func codecFor(f Format) codec {
	switch f {
	case YAML:
		return yamlCodec{}
	}
	return nil
}

// cloneValue deep-copies a decoded value so callers cannot reach the document's own.
func cloneValue(v any) any {
	switch v := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, e := range v {
			out[k] = cloneValue(e)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = cloneValue(e)
		}
		return out
	}
	return v
}
