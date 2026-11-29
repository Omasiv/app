package api

import (
	"github.com/webxsid/pressroom/core/schema"
	"github.com/webxsid/pressroom/core/sitecopy"
)

func siteCopyStaleConflict(path, message string) error {
	return &ConflictError{Kind: ConflictStale, Path: path, Msg: message}
}

type SiteCopySource struct {
	SiteID string   `json:"siteId"`
	Entry  EntryRef `json:"entry"`
	Base   string   `json:"base"`
}
type SiteCopyDestination struct {
	SiteID     string `json:"siteId"`
	Collection string `json:"collection"`
}
type (
	SiteCopyMapping     = sitecopy.Mapping
	SiteCopyMediaChoice struct {
		GroupID string `json:"groupId"`
		Action  string `json:"action"`
		Target  string `json:"target,omitempty"`
	}
)

type SiteCopyChoices struct {
	Slug           string                `json:"slug"`
	Mappings       []SiteCopyMapping     `json:"mappings"`
	Fields         map[string]any        `json:"fields"`
	Omitted        [][]string            `json:"omitted"`
	Media          []SiteCopyMediaChoice `json:"media"`
	CanonicalField []string              `json:"canonicalField"`
	Acknowledge    []string              `json:"acknowledge"`
}
type SiteCopyPrepareRequest struct {
	Source      SiteCopySource      `json:"source"`
	Destination SiteCopyDestination `json:"destination"`
}
type SiteCopySourceField struct {
	Path  []string     `json:"path"`
	Field schema.Field `json:"field"`
	Value any          `json:"value,omitempty"`
}
type SiteCopyMediaGroup struct {
	ID                        string        `json:"id"`
	SourceStorage             string        `json:"sourceStorage"`
	SourceTarget              string        `json:"sourceTarget,omitempty"`
	RequiredDestinationTarget string        `json:"requiredDestinationTarget,omitempty"`
	EligibleTargets           []MediaTarget `json:"eligibleTargets"`
}
type SiteCopyAsset struct {
	ID           string                `json:"id"`
	GroupIDs     []string              `json:"groupIds"`
	Reference    string                `json:"reference"`
	Kind         string                `json:"kind"`
	SourcePath   string                `json:"sourcePath,omitempty"`
	ObjectKey    string                `json:"objectKey,omitempty"`
	SourceTarget string                `json:"sourceTarget,omitempty"`
	Size         *int64                `json:"size,omitempty"`
	PublicURL    string                `json:"publicUrl,omitempty"`
	Occurrences  []sitecopy.Occurrence `json:"occurrences"`
}
type (
	SiteCopyDiagnostic = sitecopy.Diagnostic
	SiteCopyPlan       struct {
		Source            SiteCopySource        `json:"source"`
		Destination       SiteCopyDestination   `json:"destination"`
		SourceRev         string                `json:"sourceRev"`
		DestinationRev    string                `json:"destinationRev"`
		SchemaDigest      string                `json:"schemaDigest"`
		Token             string                `json:"token"`
		SourceFields      []SiteCopySourceField `json:"sourceFields"`
		DestinationFields []schema.Field        `json:"destinationFields"`
		SuggestedMappings []SiteCopyMapping     `json:"suggestedMappings"`
		InitialFields     map[string]any        `json:"initialFields"`
		MediaGroups       []SiteCopyMediaGroup  `json:"mediaGroups"`
		Assets            []SiteCopyAsset       `json:"assets"`
		CanonicalURL      string                `json:"canonicalUrl,omitempty"`
		Diagnostics       []SiteCopyDiagnostic  `json:"diagnostics"`
	}
)

type SiteCopyReviewRequest struct {
	Plan    SiteCopyPlan    `json:"plan"`
	Choices SiteCopyChoices `json:"choices"`
}
type SiteCopyReview struct {
	Token        string                `json:"token"`
	Fields       map[string]any        `json:"fields"`
	Body         string                `json:"body"`
	Path         string                `json:"path"`
	MediaChoices []SiteCopyMediaChoice `json:"mediaChoices"`
	Diagnostics  []SiteCopyDiagnostic  `json:"diagnostics"`
	CanCreate    bool                  `json:"canCreate"`
}
type SiteCopyCreateRequest struct {
	OperationID string          `json:"operationId"`
	Plan        SiteCopyPlan    `json:"plan"`
	Choices     SiteCopyChoices `json:"choices"`
	ReviewToken string          `json:"reviewToken"`
}
type SiteCopyResult struct {
	OperationID string               `json:"operationId"`
	State       string               `json:"state"`
	Draft       *DraftRef            `json:"draft,omitempty"`
	Copied      int                  `json:"copied"`
	Reused      int                  `json:"reused"`
	Diagnostics []SiteCopyDiagnostic `json:"diagnostics"`
}
