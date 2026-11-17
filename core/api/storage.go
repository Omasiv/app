package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/webxsid/pressroom/core/secrets"
)

// Object storage identities (ADR 0015): a provider account (endpoint,
// region, keys) on this device. Sites bind their S3 media targets to one.
// Keys live only in the secrets store; the file never holds them.

const storageFile = "storage.json"

const storageVersion = 1

// StorageKindS3 is S3-compatible storage (S3, R2, MinIO, B2, ...).
const StorageKindS3 = "s3"

// anyTarget binds every S3 target of a site that has no binding of its own.
// Only the migration of M5b keys sets it.
const anyTarget = "*"

var (
	// ErrStorageInUse: a storage identity is bound to a site.
	ErrStorageInUse = errors.New("storage identity is used by a site")
	// ErrStorageNotBound: an S3 media target has no storage identity on this device.
	ErrStorageNotBound = errors.New("no storage identity is chosen for this media on this device")
)

// StorageIdentity is an S3-compatible provider account. It never holds keys.
type StorageIdentity struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Kind     string `json:"kind"`               // "s3"
	Endpoint string `json:"endpoint,omitempty"` // "" = taken from each site's config
	Region   string `json:"region,omitempty"`
	// AccessKeyHint is the access key's last 4 characters, to tell keys apart.
	AccessKeyHint string    `json:"accessKeyHint"`
	CreatedAt     time.Time `json:"createdAt"`
}

// AddStorageRequest is a new storage identity and its keys.
type AddStorageRequest struct {
	Label     string `json:"label"`
	Endpoint  string `json:"endpoint"`
	Region    string `json:"region,omitempty"`
	AccessKey string `json:"accessKey"`
	Secret    string `json:"secret"`
}

// StorageUpdate changes a storage identity; nil fields stay. Keys change
// only together.
type StorageUpdate struct {
	Label     *string `json:"label,omitempty"`
	Endpoint  *string `json:"endpoint,omitempty"`
	Region    *string `json:"region,omitempty"`
	AccessKey *string `json:"accessKey,omitempty"`
	Secret    *string `json:"secret,omitempty"`
}

type storageDoc struct {
	Version int               `json:"version"`
	Storage []StorageIdentity `json:"storage"`
}

func storageSecretKey(id string) string { return "storage:" + id }

func loadStorage(dir string) (map[string]StorageIdentity, error) {
	out := map[string]StorageIdentity{}
	b, err := os.ReadFile(filepath.Join(dir, storageFile))
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, fmt.Errorf("api: read storage identities: %w", err)
	}
	var doc storageDoc
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("api: parse %s: %w", storageFile, err)
	}
	if doc.Version > storageVersion {
		return nil, fmt.Errorf("api: storage identities version %d is newer than this app supports (%d)", doc.Version, storageVersion)
	}
	for _, x := range doc.Storage {
		out[x.ID] = x
	}
	return out, nil
}

func saveStorage(dir string, m map[string]StorageIdentity) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("api: create data dir: %w", err)
	}
	b, err := json.MarshalIndent(storageDoc{Version: storageVersion, Storage: sortedStorage(m)}, "", "  ")
	if err != nil {
		return fmt.Errorf("api: encode storage identities: %w", err)
	}
	return writeFileAtomic(dir, storageFile, append(b, '\n'), "storage identities")
}

func sortedStorage(m map[string]StorageIdentity) []StorageIdentity {
	out := make([]StorageIdentity, 0, len(m))
	for _, x := range m {
		out = append(out, x)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func cleanEndpoint(e string) (string, error) {
	e = strings.TrimSuffix(strings.TrimSpace(e), "/")
	if e == "" {
		return "", nil
	}
	if !strings.HasPrefix(e, "https://") && !strings.HasPrefix(e, "http://") {
		return "", fmt.Errorf("the endpoint must be an http(s) URL, got %q", e)
	}
	return e, nil
}

func hint(accessKey string) string {
	if len(accessKey) <= 4 {
		return ""
	}
	return accessKey[len(accessKey)-4:]
}

// ListStorage returns this device's storage identities, ordered by ID.
func (s *Service) ListStorage() ([]StorageIdentity, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return sortedStorage(s.storage), nil
}

// AddStorage adds a storage identity; its keys go to the secrets store.
func (s *Service) AddStorage(req AddStorageRequest) (StorageIdentity, error) {
	label := strings.TrimSpace(req.Label)
	endpoint, err := cleanEndpoint(req.Endpoint)
	switch {
	case err != nil:
		return StorageIdentity{}, err
	case label == "":
		return StorageIdentity{}, errors.New("give the storage a label")
	case endpoint == "":
		return StorageIdentity{}, errors.New("the endpoint is needed, e.g. https://<account>.r2.cloudflarestorage.com")
	case strings.TrimSpace(req.AccessKey) == "" || strings.TrimSpace(req.Secret) == "":
		return StorageIdentity{}, errors.New("both the access key and the secret are needed")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.addStorageLocked(StorageIdentity{Label: label, Kind: StorageKindS3, Endpoint: endpoint, Region: strings.TrimSpace(req.Region)},
		strings.TrimSpace(req.AccessKey), strings.TrimSpace(req.Secret))
}

func (s *Service) addStorageLocked(x StorageIdentity, accessKey, secret string) (StorageIdentity, error) {
	id, err := s.newIDLocked(func(id string) bool { _, ok := s.storage[id]; return ok })
	if err != nil {
		return StorageIdentity{}, err
	}
	x.ID, x.CreatedAt, x.AccessKeyHint = id, s.now().UTC(), hint(accessKey)
	if err := s.setStorageKeys(id, accessKey, secret); err != nil {
		return StorageIdentity{}, err
	}
	s.storage[id] = x
	if err := saveStorage(s.dataDir, s.storage); err != nil {
		delete(s.storage, id)
		_ = s.store.Delete(storageSecretKey(id))
		return StorageIdentity{}, err
	}
	return x, nil
}

func (s *Service) setStorageKeys(id, accessKey, secret string) error {
	v, _ := json.Marshal(s3Keys{AccessKey: accessKey, Secret: secret})
	if err := s.store.Set(storageSecretKey(id), string(v)); err != nil {
		return fmt.Errorf("api: save storage keys: %w", err)
	}
	return nil
}

func (s *Service) storageKeys(id string) (s3Keys, bool) {
	v, err := s.store.Get(storageSecretKey(id))
	var k s3Keys
	if err != nil || json.Unmarshal([]byte(v), &k) != nil || k.AccessKey == "" || k.Secret == "" {
		return s3Keys{}, false
	}
	return k, true
}

// UpdateStorage changes a storage identity's label, endpoint, region or keys.
func (s *Service) UpdateStorage(id string, u StorageUpdate) (StorageIdentity, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	x, ok := s.storage[id]
	if !ok {
		return StorageIdentity{}, ErrNotFound
	}
	old := x
	if u.Label != nil {
		if x.Label = strings.TrimSpace(*u.Label); x.Label == "" {
			return StorageIdentity{}, errors.New("give the storage a label")
		}
	}
	if u.Endpoint != nil {
		e, err := cleanEndpoint(*u.Endpoint)
		if err != nil {
			return StorageIdentity{}, err
		}
		x.Endpoint = e
	}
	if u.Region != nil {
		x.Region = strings.TrimSpace(*u.Region)
	}
	if (u.AccessKey == nil) != (u.Secret == nil) {
		return StorageIdentity{}, errors.New("change the access key and the secret together")
	}
	if u.AccessKey != nil {
		ak, sec := strings.TrimSpace(*u.AccessKey), strings.TrimSpace(*u.Secret)
		if ak == "" || sec == "" {
			return StorageIdentity{}, errors.New("both the access key and the secret are needed")
		}
		if err := s.setStorageKeys(id, ak, sec); err != nil {
			return StorageIdentity{}, err
		}
		x.AccessKeyHint = hint(ak)
	}
	s.storage[id] = x
	if err := saveStorage(s.dataDir, s.storage); err != nil {
		s.storage[id] = old
		return StorageIdentity{}, err
	}
	return x, nil
}

// RemoveStorage deletes a storage identity and its keys. It is refused with
// ErrStorageInUse, naming the sites, while any site is bound to it.
func (s *Service) RemoveStorage(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.storage[id]; !ok {
		return ErrNotFound
	}
	users := s.sitesUsingLocked(func(site SiteSummary) bool {
		for _, b := range site.StorageBindings {
			if b == id {
				return true
			}
		}
		return false
	})
	if len(users) > 0 {
		return fmt.Errorf("api: remove storage: %w: %s", ErrStorageInUse, strings.Join(users, ", "))
	}
	if err := s.store.Delete(storageSecretKey(id)); err != nil && !errors.Is(err, secrets.ErrNotFound) {
		return fmt.Errorf("api: remove storage: delete keys: %w", err)
	}
	delete(s.storage, id)
	return saveStorage(s.dataDir, s.storage)
}

// migrateMediaKeys turns S3 keys saved per site before storage identities
// (M5b, "media-s3:<siteID>") into one storage identity per site, bound with
// "*" until settleBindings turns that into one binding per S3 target. Each
// step is undone if a later one fails, and a site already holding a "*"
// binding to a live identity only retries deleting the old secret, so a
// failed run never leaves duplicates. Errors leave the old secret for the
// next start; they do not stop the app.
func (s *Service) migrateMediaKeys() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, site := range sortedSites(s.sites) {
		v, err := s.store.Get(mediaSecretKey(site.ID))
		if err != nil {
			continue
		}
		var k s3Keys
		if json.Unmarshal([]byte(v), &k) != nil || k.AccessKey == "" || k.Secret == "" {
			continue
		}
		if id, ok := site.StorageBindings[anyTarget]; ok {
			if _, live := s.storage[id]; live {
				_ = s.store.Delete(mediaSecretKey(site.ID)) // done before; only the delete failed
				continue
			}
		}
		x, err := s.addStorageLocked(StorageIdentity{Label: "S3 keys from " + site.Name, Kind: StorageKindS3}, k.AccessKey, k.Secret)
		if err != nil {
			return err
		}
		next := site
		next.StorageBindings = map[string]string{}
		for n, b := range site.StorageBindings {
			next.StorageBindings[n] = b
		}
		next.StorageBindings[anyTarget] = x.ID
		s.sites[site.ID] = next
		if err := saveSites(s.dataDir, s.sites); err != nil {
			s.sites[site.ID] = site
			delete(s.storage, x.ID)
			_ = saveStorage(s.dataDir, s.storage)
			_ = s.store.Delete(storageSecretKey(x.ID))
			return err
		}
		if err := s.store.Delete(mediaSecretKey(site.ID)); err != nil && !errors.Is(err, secrets.ErrNotFound) {
			return fmt.Errorf("api: migrate media keys: %w", err)
		}
	}
	return nil
}
