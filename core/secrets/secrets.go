package secrets

// Store holds per-site credentials. Implemented by each shell (desktop: keychain/keyring).
type Store interface {
	Get(key string) (string, error)
	Set(key, value string) error
	Delete(key string) error
}
