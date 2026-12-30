package wire

// ReleaseUpdate is a newer direct download (ADR 0272): its version, its disk image and its page. All are empty when there is none.
type ReleaseUpdate struct {
	Version  string `json:"version"`
	Download string `json:"download"`
	Page     string `json:"page"`
}
