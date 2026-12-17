package frontmatter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

// decodeJSON reads a JSON block. JSON frontmatter is read-only: it has no
// comments or styles to preserve, but also no line structure to patch.
func decodeJSON(block []byte) (fields map[string]any, keys []string, err error) {
	dec := json.NewDecoder(bytes.NewReader(block))
	dec.UseNumber()
	var raw map[string]any
	if err := dec.Decode(&raw); err != nil {
		return nil, nil, fmt.Errorf("%w: %v", ErrSyntax, err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, nil, fmt.Errorf("%w: text after the JSON object", ErrSyntax)
	}
	fields = jsonValue(raw).(map[string]any)

	// A second pass for the order of the top-level keys, which a map loses.
	dec = json.NewDecoder(bytes.NewReader(block))
	if _, err := dec.Token(); err != nil { // the opening "{"
		return nil, nil, fmt.Errorf("%w: %v", ErrSyntax, err)
	}
	seen := map[string]bool{}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, nil, fmt.Errorf("%w: %v", ErrSyntax, err)
		}
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return nil, nil, fmt.Errorf("%w: %v", ErrSyntax, err)
		}
		if k, ok := tok.(string); ok && !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	return fields, keys, nil
}

// jsonValue turns json.Number into int64 where it fits, else float64.
func jsonValue(v any) any {
	switch v := v.(type) {
	case map[string]any:
		for k, e := range v {
			v[k] = jsonValue(e)
		}
	case []any:
		for i, e := range v {
			v[i] = jsonValue(e)
		}
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return i
		}
		if f, err := v.Float64(); err == nil {
			return f
		}
		return v.String()
	}
	return v
}
