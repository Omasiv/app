package wire

// DraftReview is what publishing a draft would do (ADR 0225). Tip is the draft as it was read: publish with it, so that
// what goes out is what was shown.
type DraftReview struct {
	Draft   string        `json:"draft"`
	Tip     string        `json:"tip"`
	Entries []ReviewEntry `json:"entries"`
	Files   []ReviewFile  `json:"files"` // the draft's files that are not entries
	Rules   []RulesEntry  `json:"rules"` // the field rules its entries break; a publish is refused while there are any
}

// ReviewChange is how one file changes. Kind is "added", "changed" or "deleted". Size is 0 when it is not known.
// Clashes: the file also changed on the publish branch since the draft began, so a publish asks which version to keep.
type ReviewChange struct {
	Path    string `json:"path"`
	Kind    string `json:"kind"`
	Size    int64  `json:"size"`
	Clashes bool   `json:"clashes"`
}

// ReviewEntry is an entry before and after the publish. A renamed entry has both, at two paths.
type ReviewEntry struct {
	Change ReviewChange `json:"change"`
	Title  string       `json:"title"`
	HasWas bool         `json:"hasWas"`
	Was    Entry        `json:"was"`
	HasNow bool         `json:"hasNow"`
	Now    Entry        `json:"now"`
}

// ReviewFile is another file. Was and Now are its text when IsText; a side without the file is "".
type ReviewFile struct {
	Change ReviewChange `json:"change"`
	IsText bool         `json:"isText"`
	Was    string       `json:"was"`
	Now    string       `json:"now"`
}
