// Package wire is the contract between the Go core and the Swift shells (ADR 0010): the stable
// error codes and the JSON shapes of the structured fields in a Reply. cmd/gen-swift reads this
// package and writes the Swift models, so the two sides cannot drift.
//
// Keep this package to plain constants and plain structs with json tags: the generator reads only
// those.
package wire

// Stable codes. The shells switch on these strings; the message is for logs only.
// Repo codes keep their repo names; the site and bridge codes are listed here too.
const (
	CodeAuth            = "auth"            // the host refused the credential, or none was given
	CodeRepoNotFound    = "repoNotFound"    // the repository does not exist at the URL
	CodeStale           = "stale"           // a ref did not have the expected value; nothing moved
	CodeRejected        = "rejected"        // the server refused an update; nothing was applied
	CodeNotFound        = "notFound"        // the revision or path does not exist in the clone
	CodeBlobNotLocal    = "blobNotLocal"    // the file's content is missing from the partial clone
	CodeNetwork         = "network"         // a fetch or push failed for another reason
	CodeInvalid         = "invalid"         // the caller passed something the core cannot act on
	CodeConflict        = "conflict"        // Publish needs a choice for a path
	CodeSyncConflict    = "syncConflict"    // Sync needs a choice for a path in one or more drafts
	CodeNoDraft         = "noDraft"         // the draft exists neither here nor on origin
	CodeNoPublishBranch = "noPublishBranch" // origin has no publish branch to build on
	CodeUnknown         = "unknown"         // no typed code applies
)

// ConflictDetail is Reply.DetailJSON for "conflict".
type ConflictDetail struct {
	Paths []string `json:"paths"`
}

// DraftDetail is one draft in a SyncDetail.
type DraftDetail struct {
	Draft string   `json:"draft"`
	Paths []string `json:"paths"`
}

// SyncDetail is Reply.DetailJSON for "syncConflict".
type SyncDetail struct {
	Drafts []DraftDetail `json:"drafts"`
}
