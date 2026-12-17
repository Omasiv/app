package wire

// SiteCopyField is a field of a site collection, as a copy sees it.
type SiteCopyField struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
	Of       string `json:"of"`
}

// SiteCopyMapping copies the source field Source into the destination field Destination (ADR 0065).
type SiteCopyMapping struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
}

// SiteCopyDiagnostic is a reason the copy needs attention. Severity is "blocker" or "warning".
type SiteCopyDiagnostic struct {
	Severity string `json:"severity"`
	Code     string `json:"code"`
	Message  string `json:"message"`
	Field    string `json:"field"`
}

// SiteCopySourceField is one field of the source entry. ValueJSON is the value as JSON; HasValue says it is set.
type SiteCopySourceField struct {
	Field     SiteCopyField `json:"field"`
	HasValue  bool          `json:"hasValue"`
	ValueJSON string        `json:"valueJson"`
}

// SiteCopyPlan is a review of a copy. The shell passes it back unchanged to create, which checks it against both sites
// as they are now.
type SiteCopyPlan struct {
	SourceCollection      string                `json:"sourceCollection"`
	SourcePath            string                `json:"sourcePath"`
	SourceRev             string                `json:"sourceRev"`
	SourceBase            string                `json:"sourceBase"`
	DestinationCollection string                `json:"destinationCollection"`
	DestinationRev        string                `json:"destinationRev"`
	Slug                  string                `json:"slug"`
	SourceFields          []SiteCopySourceField `json:"sourceFields"`
	DestinationFields     []SiteCopyField       `json:"destinationFields"`
	SuggestedMappings     []SiteCopyMapping     `json:"suggestedMappings"`
	InitialJSON           string                `json:"initialJson"`
	Diagnostics           []SiteCopyDiagnostic  `json:"diagnostics"`
	Blocked               bool                  `json:"blocked"`
}
