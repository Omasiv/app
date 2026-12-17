package media

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
)

// ErrMetadataChanged: the asset's metadata changed since it was read. The shell reloads it and tries again.
var ErrMetadataChanged = errors.New("media: the metadata changed since it was opened; reload it")

// Focal is a normalized position in the image, measured from the top left (0 to 1 on each axis).
type Focal struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Metadata holds an asset's defaults for inserting and previewing it. A nil Alt or Focal is not set.
type Metadata struct {
	Alt   *string `json:"alt"`
	Focal *Focal  `json:"focal"`
}

// MetadataEdit replaces an asset's metadata, if it is still Base (the hash ReadMetadata gave).
type MetadataEdit struct {
	ID       string
	Base     string
	Metadata Metadata
}

// Saved says where a metadata change went: its draft, and whether anything changed.
type Saved struct {
	Draft   string `json:"draft"`
	Changed bool   `json:"changed"`
}

// sidecar is the file a metadata record is kept in.
type sidecar struct {
	ID string `json:"id"`
	Metadata
}

// Sidecar names the file that holds an asset's metadata, and the draft a change to it is saved in. The name is a hash of the
// asset's ID, so the path is always valid.
func Sidecar(id string) (file, draft string) {
	sum := sha256.Sum256([]byte(id))
	h := hex.EncodeToString(sum[:])
	return ".omasiv/media/" + h + ".json", "media/" + h
}

// ReadMetadata reads an asset's metadata as the snapshot shows it: the draft's record when a draft holds one, else the
// publish branch's. base is the hash of the record read ("" when there is none), and owner is the draft that holds it.
func ReadMetadata(snap content.Snapshot, id string) (m Metadata, base, owner string, err error) {
	file, _ := Sidecar(id)
	for _, d := range snap.Drafts {
		if !touches(d.Touched, file) {
			continue
		}
		if data, err := fs.ReadFile(d.FS, file); err == nil {
			m, err := parseSidecar(data, id)
			return m, hash(data), d.Name, err
		}
	}
	if err := snap.Ensure(file); err != nil {
		return Metadata{}, "", "", err
	}
	data, err := fs.ReadFile(snap.Main, file)
	if errors.Is(err, fs.ErrNotExist) {
		return Metadata{}, "", "", nil
	}
	if err != nil {
		return Metadata{}, "", "", err
	}
	m, err = parseSidecar(data, id)
	return m, hash(data), "", err
}

// SaveMetadata saves an asset's metadata in a draft named for the asset. It is refused when the record changed since e.Base
// was read. Nothing is written when the record would not change.
func SaveMetadata(snap content.Snapshot, t Target, e MetadataEdit, author repo.Signature) (Saved, error) {
	_, cur, _, err := ReadMetadata(snap, e.ID)
	if err != nil {
		return Saved{}, err
	}
	if e.Base != cur {
		return Saved{}, invalid(ErrMetadataChanged)
	}
	file, draft := Sidecar(e.ID)
	data, err := json.MarshalIndent(sidecar{ID: e.ID, Metadata: e.Metadata}, "", "  ")
	if err != nil {
		return Saved{}, err
	}
	data = append(data, '\n')
	if hash(data) == cur {
		return Saved{Draft: draft}, nil
	}
	if _, err := t.Site.Save(draft, []repo.Change{{Path: file, Content: data}}, author); err != nil {
		return Saved{}, err
	}
	return Saved{Draft: draft, Changed: true}, nil
}

func parseSidecar(data []byte, id string) (Metadata, error) {
	var s sidecar
	if err := json.Unmarshal(data, &s); err != nil {
		return Metadata{}, fmt.Errorf("media: the metadata of %s is not readable: %w", id, err)
	}
	if s.ID != "" && s.ID != id {
		return Metadata{}, fmt.Errorf("media: the metadata file belongs to another asset")
	}
	return s.Metadata, nil
}

func touches(list []string, p string) bool {
	for _, t := range list {
		if t == p {
			return true
		}
	}
	return false
}

// hash is the digest a metadata record is compared by.
func hash(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
