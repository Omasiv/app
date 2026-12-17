package platform

// Secrets stores credentials (for example, a host token) in the platform's secure store. On
// Apple platforms the shell implements it with the Keychain. Values never go in files or logs.
type Secrets interface {
	// Get returns the value for key. ok is false when nothing is stored under key.
	Get(key string) (value string, ok bool, err error)
	// Set stores value under key, replacing any earlier value.
	Set(key, value string) error
	// Delete removes key. Deleting a key that is not stored is not an error.
	Delete(key string) error
}
