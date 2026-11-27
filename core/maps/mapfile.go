package maps

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/webxsid/pressroom/core/datafile"
	"github.com/webxsid/pressroom/core/frontmatter"
	"gopkg.in/yaml.v3"
)

// mapFileName names the map file for datafile, which picks YAML from it.
const mapFileName = "map.yml"

// maxFileBytes caps the size of any map file this package parses.
const maxFileBytes = 4 << 20

var (
	ErrInvalidMap         = errors.New("maps: invalid map file")
	ErrUnsupportedVersion = errors.New("maps: unsupported map version")
)

// UnsupportedVersionError reports a map.yml version this client cannot edit.
type UnsupportedVersionError struct{ Version int }

func (e *UnsupportedVersionError) Error() string {
	return fmt.Sprintf("maps: unsupported map version %d", e.Version)
}
func (e *UnsupportedVersionError) Is(target error) bool { return target == ErrUnsupportedVersion }

// MapFile is a parsed map.yml: the author's layer of a mind map. Edges are
// manual only. Exclusions are edge IDs hidden from the map. Dismissed are
// edge IDs of vanished-annotated edges the author dismissed. Annotations are
// keyed by edge ID.
type MapFile struct {
	Version     int
	ID, Title   string
	Purpose     string
	Created     time.Time
	Updated     time.Time
	Scope       Scope
	Nodes       []Node
	Edges       []Edge
	Exclusions  []string
	Dismissed   []string
	Annotations map[string]string
}

// wire is the YAML shape of map.yml. Keys are camelCase.
type wire struct {
	Version     int               `yaml:"version"`
	ID          string            `yaml:"id"`
	Title       string            `yaml:"title"`
	Purpose     string            `yaml:"purpose"`
	Created     time.Time         `yaml:"created"`
	Updated     time.Time         `yaml:"updated"`
	Scope       Scope             `yaml:"scope"`
	Nodes       []Node            `yaml:"nodes"`
	Edges       []Edge            `yaml:"edges"`
	Exclusions  []string          `yaml:"exclusions"`
	Dismissed   []string          `yaml:"dismissed"`
	Annotations map[string]string `yaml:"annotations"`
}

// ParseMap validates a map.yml. The version is checked before the rest of the
// file is decoded, so a newer format reports ErrUnsupportedVersion rather than
// a shape error. updated is optional on read: a hand-written file may not have
// it yet, and the first patch adds it.
func ParseMap(src []byte) (MapFile, error) {
	var out MapFile
	if len(src) > maxFileBytes {
		return out, fmt.Errorf("%w: file is larger than %d bytes", ErrInvalidMap, maxFileBytes)
	}
	var head struct {
		Version *int `yaml:"version"`
	}
	if err := yaml.Unmarshal(src, &head); err != nil {
		return out, fmt.Errorf("%w: %v", ErrInvalidMap, err)
	}
	if head.Version == nil {
		return out, fmt.Errorf("%w: missing version", ErrInvalidMap)
	}
	if *head.Version != SupportedVersion {
		return out, &UnsupportedVersionError{Version: *head.Version}
	}
	var w wire
	if err := yaml.Unmarshal(src, &w); err != nil {
		return out, fmt.Errorf("%w: %v", ErrInvalidMap, err)
	}
	if w.ID == "" {
		return out, fmt.Errorf("%w: id is required", ErrInvalidMap)
	}
	if err := checkUTC(w.Created); err != nil {
		return out, fmt.Errorf("%w: created %v", ErrInvalidMap, err)
	}
	if !w.Updated.IsZero() {
		if err := checkUTC(w.Updated); err != nil {
			return out, fmt.Errorf("%w: updated %v", ErrInvalidMap, err)
		}
	}
	return MapFile{
		Version:     w.Version,
		ID:          w.ID,
		Title:       w.Title,
		Purpose:     w.Purpose,
		Created:     w.Created,
		Updated:     w.Updated,
		Scope:       w.Scope,
		Nodes:       w.Nodes,
		Edges:       w.Edges,
		Exclusions:  w.Exclusions,
		Dismissed:   w.Dismissed,
		Annotations: w.Annotations,
	}, nil
}

// checkUTC requires a timestamp that is set and written in UTC.
func checkUTC(t time.Time) error {
	if t.IsZero() {
		return errors.New("is required")
	}
	if _, offset := t.Zone(); offset != 0 {
		return errors.New("must be a UTC RFC3339 timestamp")
	}
	return nil
}

// EncodeMap creates a new map.yml at the current version. Created and Updated
// are written in UTC.
func EncodeMap(m MapFile) ([]byte, error) {
	if m.ID == "" {
		return nil, fmt.Errorf("%w: id is required", ErrInvalidMap)
	}
	if m.Created.IsZero() || m.Updated.IsZero() {
		return nil, fmt.Errorf("%w: timestamps are required", ErrInvalidMap)
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	err := enc.Encode(wire{
		Version:     SupportedVersion,
		ID:          m.ID,
		Title:       m.Title,
		Purpose:     m.Purpose,
		Created:     m.Created.UTC(),
		Updated:     m.Updated.UTC(),
		Scope:       m.Scope,
		Nodes:       m.Nodes,
		Edges:       m.Edges,
		Exclusions:  m.Exclusions,
		Dismissed:   m.Dismissed,
		Annotations: m.Annotations,
	})
	if err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// MapEdit holds the fields a caller may change. A nil field is left alone.
type MapEdit struct {
	Title, Purpose *string
	Scope          *Scope
	Nodes          *[]Node
	Edges          *[]Edge
	Exclusions     *[]string
	Dismissed      *[]string
	Annotations    *map[string]string
}

// PatchMap applies e to src. Only keys whose value changes are written, and
// only their lines change, so comments and unknown keys survive. When nothing
// changes, src is returned as a copy, unmodified. When something changes,
// updated is set to at.
func PatchMap(src []byte, e MapEdit, at time.Time) ([]byte, error) {
	current, err := ParseMap(src)
	if err != nil {
		return nil, err
	}
	f, err := datafile.Open(mapFileName, src, "")
	if err != nil {
		return nil, err
	}
	if why := f.ReadOnly(); why != "" {
		return nil, fmt.Errorf("%w: %s", datafile.ErrReadOnly, why)
	}

	type update struct {
		key   string
		value any
	}
	var updates []update
	add := func(key string, next, have any) error {
		nv, err := plainValue(next)
		if err != nil {
			return err
		}
		hv, err := plainValue(have)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(nv, hv) {
			updates = append(updates, update{key, nv})
		}
		return nil
	}
	if e.Title != nil {
		if err := add("title", *e.Title, current.Title); err != nil {
			return nil, err
		}
	}
	if e.Purpose != nil {
		if err := add("purpose", *e.Purpose, current.Purpose); err != nil {
			return nil, err
		}
	}
	if e.Scope != nil {
		if err := add("scope", *e.Scope, current.Scope); err != nil {
			return nil, err
		}
	}
	if e.Nodes != nil {
		if err := add("nodes", *e.Nodes, current.Nodes); err != nil {
			return nil, err
		}
	}
	if e.Edges != nil {
		if err := add("edges", *e.Edges, current.Edges); err != nil {
			return nil, err
		}
	}
	if e.Exclusions != nil {
		if err := add("exclusions", *e.Exclusions, current.Exclusions); err != nil {
			return nil, err
		}
	}
	if e.Dismissed != nil {
		if err := add("dismissed", *e.Dismissed, current.Dismissed); err != nil {
			return nil, err
		}
	}
	if e.Annotations != nil {
		if err := add("annotations", *e.Annotations, current.Annotations); err != nil {
			return nil, err
		}
	}
	if len(updates) == 0 {
		return append([]byte(nil), src...), nil
	}
	if at.IsZero() {
		return nil, fmt.Errorf("%w: update time is required", ErrInvalidMap)
	}
	for _, u := range updates {
		if err := f.Set(u.key, u.value); err != nil {
			return nil, fmt.Errorf("maps: %w", err)
		}
	}
	if err := f.Set("updated", frontmatter.Plain(at.UTC().Format(time.RFC3339))); err != nil {
		return nil, fmt.Errorf("maps: %w", err)
	}
	return f.Bytes(), nil
}

// plainValue turns a Go value into the generic form datafile writes and
// compares: the YAML it would encode as, decoded again. Omitted fields stay
// omitted and empty lists come back as empty lists, so nil and empty compare
// equal.
func plainValue(v any) (any, error) {
	b, err := yaml.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidMap, err)
	}
	var out any
	if err := yaml.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidMap, err)
	}
	return out, nil
}
