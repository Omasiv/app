package wire

// The write operations (ADR 0044). Each changes a draft and returns a Saved as its Value.

// Codes for entry writes. The shell switches on them as on the codes in wire.go.
const (
	CodeEntryConflict = "entryConflict" // an edit cannot go in as it is; Detail says why
	CodeReadOnly      = "readOnly"      // the entry can be read but not edited here (JSON front matter, MDX)
)

// Kinds of entry conflict, in EntryConflictDetail.Kind.
const (
	KindStale     = "stale"     // the entry changed since it was opened; reload it
	KindPath      = "path"      // the entry changed on the publish branch since it was opened
	KindHasDraft  = "hasDraft"  // a draft already changes the entry; publish or discard it first
	KindPending   = "pending"   // a draft deletes or moves the entry, so it cannot be edited here
	KindCollision = "collision" // the name a new or moved entry would take is in use
)

// EntryConflictDetail is Reply.DetailJSON for "entryConflict".
type EntryConflictDetail struct {
	Kind string `json:"kind"`
}

// Saved says where a write went: its draft, the draft's new tip, and whether anything changed.
type Saved struct {
	Draft   string `json:"draft"`
	Rev     string `json:"rev"`
	Changed bool   `json:"changed"`
	Path    string `json:"path"` // the file the write made: a new entry, a duplicate, or a moved entry; "" for other writes (ADR 0184, 0222)
}
