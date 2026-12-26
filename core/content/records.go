package content

import (
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/Omasiv/app/core/datafile"
)

// ErrNoDataFile means a ref field's data file is not in the site.
var ErrNoDataFile = errors.New("the data file is not in the site")

// Record is one record of a data file, as a ref field offers it: Value is the key the field stores, Label its name.
type Record struct {
	Value string
	Label string
}

// Records lists the records of data file file in site for a ref field (ADR 0228). key is the top-level key that holds
// them, "" for the file itself. They are a mapping (each key is a record, in file order when it is the file itself,
// else sorted), or a list of plain strings and of mappings with an "id", "slug" or "key". The label is the record's
// "name", "title" or "label", else its key; a key with a string value is labelled with that. Anything else gives none.
func Records(site fs.FS, file, key string) ([]Record, error) {
	src, err := fs.ReadFile(site, file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s", ErrNoDataFile, file)
	}
	if err != nil {
		return nil, err
	}
	d, err := datafile.Open(file, src, "")
	if err != nil {
		return nil, err
	}
	if key == "" {
		return records(d.Fields(), d.Keys()), nil
	}
	return records(d.Fields()[key], nil), nil
}

func records(v any, order []string) []Record {
	out := []Record{}
	switch v := v.(type) {
	case map[string]any:
		if order == nil {
			for k := range v {
				order = append(order, k)
			}
			sort.Strings(order)
		}
		for _, k := range order {
			switch r := v[k].(type) {
			case map[string]any:
				out = append(out, Record{Value: k, Label: recordLabel(r, k)})
			case string:
				out = append(out, Record{Value: k, Label: orElse(r, k)})
			}
		}
	case []any:
		for _, item := range v {
			switch r := item.(type) {
			case string:
				if r != "" {
					out = append(out, Record{Value: r, Label: r})
				}
			case map[string]any:
				if id := textOf(r, "id", "slug", "key"); id != "" {
					out = append(out, Record{Value: id, Label: recordLabel(r, id)})
				}
			}
		}
	}
	return out
}

func recordLabel(r map[string]any, fallback string) string {
	return orElse(textOf(r, "name", "title", "label"), fallback)
}

// textOf is the first of the keys that r has text under.
func textOf(r map[string]any, keys ...string) string {
	for _, k := range keys {
		if s, ok := r[k].(string); ok && strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

func orElse(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}
