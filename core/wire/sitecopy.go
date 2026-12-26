package wire

// SiteCopyNote is a field a copy leaves out, or something that blocks it (ADR 0230). Code says why; Detail is what in the
// field, such as the link. The body's Field is "body".
type SiteCopyNote struct {
	Field  string `json:"field"`
	Label  string `json:"label"`
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

// SiteCopyPlan is a review of a copy to another site. The shell passes the three revisions back to create, which checks
// them against both sites as they are then.
type SiteCopyPlan struct {
	SourceRev      string `json:"sourceRev"`
	SourceBase     string `json:"sourceBase"`
	DestinationRev string `json:"destinationRev"`
	Slug           string `json:"slug"`
	// Fields are the labels of the fields that come along.
	Fields  []string `json:"fields"`
	HasText bool     `json:"hasText"`
	// Pictures and Files are copied, into Folder; Linked is how many of both stay on the source site.
	Pictures int    `json:"pictures"`
	Files    int    `json:"files"`
	Folder   string `json:"folder"`
	Linked   int    `json:"linked"`
	// Links is how many links became full web addresses.
	Links int `json:"links"`
	// SiteMarkup says the text has template tags or the like, which go along as they are.
	SiteMarkup bool           `json:"siteMarkup"`
	LeftOut    []SiteCopyNote `json:"leftOut"`
	Blockers   []SiteCopyNote `json:"blockers"`
}
