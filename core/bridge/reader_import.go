package bridge

import (
	"context"
	"errors"
	"time"

	"github.com/Omasiv/app/core/reader"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/subscriptions"
	"github.com/Omasiv/app/core/wire"
)

// ReaderImportOPML merges the subscriptions in opml, the text of an OPML file the shell picked, into the Reader repository as
// one local commit (ADR 0079). A subscription already there is skipped. A file that is not OPML, or one with an invalid
// address, is "invalid" and writes nothing. For an address, Ref is that address.
func ReaderImportOPML(dataDir, opml string) *Reply {
	r, err := subscriptions.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	got, err := subscriptions.Import(context.Background(), r, []byte(opml), time.Now())
	if err != nil {
		out := failureReply(err)
		var bad *reader.AddressError
		if errors.As(err, &bad) {
			out.Ref = bad.Address
		}
		return out
	}
	return &Reply{Value: encode(wire.ReaderImport{Added: got.Added, Skipped: got.Skipped})}
}

// ReaderExportOPML is the text of the Reader's subscriptions file, for the user to keep or give to another reader (ADR 0234).
func ReaderExportOPML(dataDir string) *Reply {
	r, err := subscriptions.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	opml, err := subscriptions.Export(context.Background(), r)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(string(opml))}
}
