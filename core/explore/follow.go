package explore

import (
	"errors"

	"github.com/Omasiv/app/core/reader"
)

// Follow returns the subscriptions cur with feeds added, without fetching them: the background refresh fetches them later
// (ADR 0068). A feed already followed is skipped. folder groups them in the sidebar; "" = the feed's own folder. It returns
// the new list and how many were added. An address the Reader rejects stops the whole call. The caller saves the list
// (in the Reader repository, ADR 0077).
func Follow(cur []reader.Source, feeds []reader.Source, folder string) ([]reader.Source, int, error) {
	next := cur
	added := 0
	for _, f := range feeds {
		out, _, err := reader.Subscribe(next, f.Kind, f.URL, f.Title, pick(folder, f.Folder))
		if errors.Is(err, reader.ErrDuplicate) {
			continue
		}
		if err != nil {
			return nil, 0, err
		}
		next = out
		added++
	}
	return next, added, nil
}

// pick returns the caller's folder when it gave one, else the feed's own.
func pick(folder, own string) string {
	if folder != "" {
		return folder
	}
	return own
}
