package content

import (
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/validate"
)

// ValidateEntry returns the rule issues of an entry at path (empty for a new entry) with fields, as it would be after an
// edit (ADR 0080). A unique field is checked against the collection's entries as snap shows them, drafts applied, and the
// entry is never a duplicate of itself. The other entries are read only when the collection has a unique field. Local; it
// makes no network call. An entry that cannot be read is an error, so a broken entry is not silently left out of the check.
func ValidateEntry(snap Snapshot, c schema.Collection, path string, fields map[string]any) ([]validate.Issue, error) {
	var ix *validate.Index
	if validate.HasUnique(c.Fields) {
		ix = validate.NewIndex()
		list, err := Entries(snap, c, MaxEntries)
		if err != nil {
			return nil, err
		}
		for _, sum := range list.Entries {
			e, err := Open(snap, c, sum.Ref.Path)
			if err != nil {
				return nil, err
			}
			ix.Add(e.Ref.Path, c.Fields, e.Fields)
		}
	}
	return validate.Entry(c.Fields, fields, ix, path)
}
