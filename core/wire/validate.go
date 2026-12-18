package wire

// ValidationIssue is one field rule an entry breaks (ADR 0080). Field is the dotted path of the field ("seo.description");
// Rule is "required", "min", "max", "pattern" or "unique"; Message is the wording to show.
type ValidationIssue struct {
	Field   string `json:"field"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}
