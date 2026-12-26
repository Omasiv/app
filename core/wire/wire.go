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
	CodeDraftMoved      = "draftMoved"      // the draft changed after the caller read it; read it again
	CodeRulesFailed     = "rulesFailed"     // a publish refused: the draft's entries break field rules (ADR 0081)
	CodeUnknown         = "unknown"         // no typed code applies
)

// ConflictDetail is Reply.DetailJSON for "conflict": each path the caller must choose a side for, with both
// versions so the choice can be shown (ADR 0045).
type ConflictDetail struct {
	Paths []PathChoice `json:"paths"`
}

// PathChoice is one conflicting path and its two versions.
type PathChoice struct {
	Path   string      `json:"path"`
	Mine   PathVersion `json:"mine"`   // the draft's version
	Theirs PathVersion `json:"theirs"` // the version on the publish branch (publish) or origin's draft (sync)
	Token  string      `json:"token"`  // names the two versions; the choice about them carries it back (ADR 0220)
}

// VersionChoice is what the shell sends back for a path: "mine" or "theirs", and the PathChoice's token. A choice about
// versions that have changed since does not count, and the path is a conflict again.
type VersionChoice struct {
	Side  string `json:"side"`
	Token string `json:"token"`
}

// PathVersion is one side of a conflicting path. Text is empty for a binary file, and Truncated says a long text
// was cut to the size the bridge sends.
type PathVersion struct {
	Exists    bool   `json:"exists"`
	Binary    bool   `json:"binary"`
	Size      int    `json:"size"`
	Text      string `json:"text"`
	Truncated bool   `json:"truncated"`
}

// DraftDetail is one draft in a SyncDetail.
type DraftDetail struct {
	Draft string       `json:"draft"`
	Paths []PathChoice `json:"paths"`
}

// SyncDetail is Reply.DetailJSON for "syncConflict".
type SyncDetail struct {
	Drafts []DraftDetail `json:"drafts"`
}

// CodeRedirectRefused: the server would not register the redirect address given. Retry with the out-of-band address.
const CodeRedirectRefused = "redirectRefused"
