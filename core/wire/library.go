package wire

// LibraryStatus is the account library repository on this device (ADR 0071). Set is false when there is none. RepoURL
// is "" for a device-only library, which has no remote yet. No token is ever here.
type LibraryStatus struct {
	Set       bool   `json:"set"`
	RepoURL   string `json:"repoURL"`
	Branch    string `json:"branch"`
	AccountID string `json:"accountID"`
	// LastSync is when this device last matched the remote, in RFC 3339, or "".
	LastSync string `json:"lastSync"`
}
