package platform

// Secrets stores credentials (for example, a host token) in the platform's secure store. On
// Apple platforms the shell implements it with the Keychain. Values never go in files or logs.
//
// The signatures use only what gomobile can bind (ADR 0010), so Swift can implement this.
type Secrets interface {
	// Get returns the value for key, or "" when nothing is stored. A stored value is never empty.
	Get(key string) (string, error)
	// Set stores value under key, replacing any earlier value. value must not be empty.
	Set(key, value string) error
	// Delete removes key. Deleting a key that is not stored is not an error.
	Delete(key string) error
}
