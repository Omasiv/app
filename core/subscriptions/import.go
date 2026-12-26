package subscriptions

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/Omasiv/app/core/reader"
	"github.com/Omasiv/app/core/repo"
)

// Imported is how many sources an import added and how many it skipped as already subscribed (ADR 0079).
type Imported struct {
	Added, Skipped int
}

// Import merges an OPML file's subscriptions into the Reader repository as one local commit, unless nothing is new. A
// file that is not OPML is reader.ErrOPML and an invalid address is reader.ErrAddress; both write nothing.
func Import(ctx context.Context, r *repo.Repo, opml []byte, now time.Time) (Imported, error) {
	incoming, err := reader.ReadOPML(bytes.NewReader(opml))
	if err != nil {
		return Imported{}, fmt.Errorf("%w: %w", reader.ErrOPML, err)
	}
	var out Imported
	err = Change(ctx, r, "Import subscriptions", now, func(cur []reader.Source) ([]reader.Source, error) {
		next, added, err := reader.Merge(cur, incoming)
		if err != nil {
			return nil, err
		}
		out = Imported{Added: added, Skipped: len(incoming) - added}
		return next, nil
	})
	if err != nil {
		return Imported{}, err
	}
	return out, nil
}

// Export is the subscriptions file as it is at the branch tip, byte for byte (ADR 0234). A repository without one gives an
// OPML document with no subscriptions.
func Export(ctx context.Context, r *repo.Repo) ([]byte, error) {
	raw, err := stored(ctx, r)
	if err != nil || raw != nil {
		return raw, err
	}
	return reader.EncodeSubscriptions(nil)
}
