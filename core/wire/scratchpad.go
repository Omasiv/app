package wire

// ScratchpadExtraction is the new note and the scratchpad after one extraction commit (ADR 0073).
type ScratchpadExtraction struct {
	Note       Note `json:"note"`
	Scratchpad Note `json:"scratchpad"`
}

// ScratchpadAttempt is an extraction that was made, or was rejected before any commit. When Rejected, Note is empty (its id
// is ""), Scratchpad is the current scratchpad, and Error says why.
type ScratchpadAttempt struct {
	Rejected   bool   `json:"rejected"`
	Error      string `json:"error"`
	Note       Note   `json:"note"`
	Scratchpad Note   `json:"scratchpad"`
}
