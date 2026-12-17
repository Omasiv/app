package site

import (
	"errors"

	"github.com/Omasiv/app/core/repo"
)

// Stable codes for errors the shells see (ADR 0010). The shells switch on these strings; the
// error text is for logs only.
const (
	CodeConflict        = "conflict"        // Publish needs a choice for a path
	CodeSyncConflict    = "syncConflict"    // Sync needs a choice for a path in one or more drafts
	CodeNoDraft         = "noDraft"         // the draft exists neither here nor on origin
	CodeNoPublishBranch = "noPublishBranch" // origin has no publish branch to build on
	CodeUnknown         = "unknown"         // no typed code applies
)

// CodeOf returns the stable code for err. Errors from core/repo keep their repo code, so a
// shell sees one vocabulary: repo codes such as "stale" and "auth", and site codes above.
func CodeOf(err error) string {
	var c *Conflict
	var sc *SyncConflict
	switch {
	case err == nil:
		return ""
	case errors.As(err, &c):
		return CodeConflict
	case errors.As(err, &sc):
		return CodeSyncConflict
	case errors.Is(err, ErrNoDraft):
		return CodeNoDraft
	case errors.Is(err, ErrNoPublishBranch):
		return CodeNoPublishBranch
	}
	if code := repo.CodeOf(err); code != "" {
		return string(code)
	}
	return CodeUnknown
}
