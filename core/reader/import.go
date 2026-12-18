package reader

import (
	"errors"
	"fmt"
	"slices"
)

// ErrOPML is a file that is not an OPML subscriptions document.
var ErrOPML = errors.New("reader: not an OPML file")

// Merge adds incoming sources to sources, in order, and returns the result and how many were added. A source whose ID is
// already there, or that appears earlier in incoming, is skipped; the one already there keeps its options, title and folder.
// An address that is not valid for its kind refuses the whole merge (ErrAddress), naming the address. sources is not changed.
func Merge(sources, incoming []Source) ([]Source, int, error) {
	for _, s := range incoming {
		if err := checkAddress(s.Kind, s.URL); err != nil {
			return nil, 0, fmt.Errorf("%w: %s", err, s.URL)
		}
	}
	out := slices.Clone(sources)
	added := 0
	for _, s := range incoming {
		if slices.ContainsFunc(out, func(x Source) bool { return x.ID == s.ID }) {
			continue
		}
		out = append(out, s)
		added++
	}
	return out, added, nil
}
