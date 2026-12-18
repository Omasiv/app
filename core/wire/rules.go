package wire

// RulesFailed is the detail of a "rulesFailed" reply: a publish the draft's entries break the field rules of (ADR 0081).
// Entries lists each entry the draft changes that has an issue.
type RulesFailed struct {
	Draft   string       `json:"draft"`
	Entries []RulesEntry `json:"entries"`
}

// RulesEntry is one entry with the rules it breaks.
type RulesEntry struct {
	Collection string            `json:"collection"`
	Path       string            `json:"path"`
	Title      string            `json:"title"`
	Issues     []ValidationIssue `json:"issues"`
}
