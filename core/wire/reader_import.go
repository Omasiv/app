package wire

// ReaderImport is the result of importing an OPML file into the Reader repository (ADR 0079): how many sources were added
// and how many were skipped as already subscribed.
type ReaderImport struct {
	Added   int `json:"added"`
	Skipped int `json:"skipped"`
}
