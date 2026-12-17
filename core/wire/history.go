package wire

// The history operations (ADR 0046) return these shapes. Revision is a commit of the publish branch that changed an
// entry; a revision is a full 40-character commit id, which the shell passes back to open or restore it.

// Revision is one commit that changed an entry.
type Revision struct {
	Rev     string `json:"rev"`
	Message string `json:"message"`
	Author  string `json:"author"`
	When    string `json:"when"` // RFC 3339
}

// History is Value for EntryHistory: the entry's revisions, newest first. More says there are older ones past the limit.
type History struct {
	Revisions []Revision `json:"revisions"`
	More      bool       `json:"more"`
}
