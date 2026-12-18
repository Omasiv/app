package wire

// The build marker for deploy status (ADR 0088). State is one of "success", "pending", "neutral" or "unknown".

// BuildMarkerStatus is Value for BuildMarkerStatus.
type BuildMarkerStatus struct {
	Generator string `json:"generator"`
	Supported bool   `json:"supported"`
	Enabled   bool   `json:"enabled"`
	State     string `json:"state"`
	Message   string `json:"message"`
}
