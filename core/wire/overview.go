package wire

// OverviewIssue is one thing on the site that needs attention (ADR 0063). Check says which: "draft", "seo", "largeImage"
// or "brokenLink". HasRef says whether Ref is set; Draft is the draft's name for a "draft" issue.
type OverviewIssue struct {
	Check  string   `json:"check"`
	HasRef bool     `json:"hasRef"`
	Ref    EntryRef `json:"ref"`
	File   string   `json:"file"`
	Title  string   `json:"title"`
	Detail string   `json:"detail"`
	Draft  string   `json:"draft"`
	Size   int64    `json:"size"`
}

// SiteOverview is a site's status as this device sees it. Issues is never null. Unmeasured counts repository images
// whose file is not on this device, so their size is not known.
type SiteOverview struct {
	Rev           string          `json:"rev"`
	CheckedAt     string          `json:"checkedAt"`
	DraftCount    int             `json:"draftCount"`
	ConflictCount int             `json:"conflictCount"`
	Conflicts     []string        `json:"conflicts"`
	Issues        []OverviewIssue `json:"issues"`
	Entries       int             `json:"entries"`
	Skipped       int             `json:"skipped"`
	Unmeasured    int             `json:"unmeasured"`
	Truncated     bool            `json:"truncated"`
}
