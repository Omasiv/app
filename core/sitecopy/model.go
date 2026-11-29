// Package sitecopy contains pure helpers for adapting entry fields and
// references between sites. It deliberately has no repository or storage
// dependencies.
package sitecopy

import (
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"strings"
)

// Mapping pairs a source field path with a destination field path.
type Mapping struct {
	SourcePath      []string `json:"sourcePath"`
	DestinationPath []string `json:"destinationPath"`
}

// Diagnostic is a stable, machine-readable mapping or portability issue.
type Diagnostic struct {
	ID        string   `json:"id"`
	Severity  string   `json:"severity"` // blocker or warning
	Code      string   `json:"code"`
	Message   string   `json:"message"`
	FieldPath []string `json:"fieldPath,omitempty"`
	AssetID   string   `json:"assetId,omitempty"`
}

// StorageLocation describes the effective object-store destination. Prefixes
// are intentionally excluded: a shared bucket can serve objects uploaded by
// either site's prefix.
type StorageLocation struct {
	Endpoint string `json:"endpoint,omitempty"`
	Bucket   string `json:"bucket"`
}

// Target describes a media target used by an asset occurrence.
type Target struct {
	Name    string `json:"name"`
	Storage string `json:"storage"`
	Path    string `json:"path,omitempty"`
}

// Occurrence identifies one reference in the body or in structured fields.
// Start and End are byte offsets into Body or, when FieldPath is set, the
// Markdown field string. Image-valued fields use negative offsets for the
// entire field value.
type Occurrence struct {
	ID        string   `json:"id"`
	Kind      string   `json:"kind"` // image, attachment, contentLink, external
	Start     int      `json:"start,omitempty"`
	End       int      `json:"end,omitempty"`
	FieldPath []string `json:"fieldPath,omitempty"`
	Reference string   `json:"reference"`
	Suffix    string   `json:"suffix,omitempty"`
}

// Asset groups identical source references while retaining their individual
// occurrences for precise, byte-preserving edits.
type Asset struct {
	ID          string       `json:"id"`
	Reference   string       `json:"reference"`
	Kind        string       `json:"kind"`
	SourcePath  string       `json:"sourcePath,omitempty"`
	ObjectKey   string       `json:"objectKey,omitempty"`
	Occurrences []Occurrence `json:"occurrences"`
}

// Inventory is a snapshot-independent inventory of supported references.
type Inventory struct {
	Assets      []Asset      `json:"assets"`
	Occurrences []Occurrence `json:"occurrences"`
	Diagnostics []Diagnostic `json:"diagnostics"`
}

// SameStorage reports whether both locations identify the same known endpoint
// and bucket. Unknown endpoints are never considered equal.
func SameStorage(a, b StorageLocation) bool {
	ea, oka := effectiveEndpoint(a.Endpoint)
	eb, okb := effectiveEndpoint(b.Endpoint)
	return oka && okb && ea == eb && strings.TrimSpace(a.Bucket) != "" &&
		strings.TrimSpace(a.Bucket) == strings.TrimSpace(b.Bucket)
}

func effectiveEndpoint(raw string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", false
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	u.Path = strings.TrimRight(u.Path, "/")
	u.RawPath = ""
	return u.String(), true
}

func stableID(parts ...string) string {
	h := sha256.New()
	for _, part := range parts {
		h.Write([]byte{0})
		h.Write([]byte(part))
	}
	return hex.EncodeToString(h.Sum(nil)[:12])
}
