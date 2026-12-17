package maps

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/site"
	"github.com/go-git/go-git/v6/plumbing"
)

// The errors a caller can test for. The bridge maps each to a reply code.
var (
	ErrNotFound = errors.New("maps: not found")
	ErrReadOnly = errors.New("maps: unsupported map version; read-only")
	ErrStale    = errors.New("maps: changed elsewhere since it was opened")
	ErrExists   = errors.New("maps: a map with this id already exists")
)

// Target is the site a map is written to.
type Target struct {
	Site *site.Site
}

// Summary is a map in the list: its title, its node count and when it was last updated.
type Summary struct {
	ID      string
	Title   string
	Nodes   int
	Updated time.Time
}

// Diagnostic is a map folder the list could not read.
type Diagnostic struct {
	Path    string
	Message string
}

// Listing is the maps that can be read, newest first, and the folders that could not be.
type Listing struct {
	Maps        []Summary
	Diagnostics []Diagnostic
}

// View is one map as its file holds it. Revision identifies the bytes it was read from.
type View struct {
	ID          string
	Title       string
	Purpose     string
	Revision    string
	Created     time.Time
	Updated     time.Time
	Scope       Scope
	Nodes       []Node
	Edges       []Edge
	Exclusions  []string
	Dismissed   []string
	Annotations map[string]string
}

// NewMap is the editable part of a new map.
type NewMap struct {
	Title   string
	Purpose string
	Scope   Scope
}

// mapDir returns the folder of a map, after checking the id is 32 lowercase hex.
func mapDir(id string) (string, error) {
	if len(id) != 32 || strings.ToLower(id) != id {
		return "", ErrNotFound
	}
	if _, err := hex.DecodeString(id); err != nil {
		return "", ErrNotFound
	}
	return path.Join("maps", id), nil
}

// revisionOf identifies a map by its map.yml bytes.
func revisionOf(mapYML []byte) string {
	sum := sha256.Sum256(mapYML)
	return hex.EncodeToString(sum[:])
}

// readMapYML reads maps/<id>/map.yml from the snapshot. A missing file is ErrNotFound.
func readMapYML(snap content.Snapshot, id string) ([]byte, error) {
	dir, err := mapDir(id)
	if err != nil {
		return nil, err
	}
	p := path.Join(dir, "map.yml")
	if err := snap.Ensure(p); err != nil {
		return nil, err
	}
	data, err := fs.ReadFile(snap.Main, p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNotFound
	}
	return data, err
}

// normalizeScope makes every list non-nil, so the file writes empty lists rather than nulls.
func normalizeScope(s Scope) Scope {
	if s.Collections == nil {
		s.Collections = []string{}
	}
	if s.Tags == nil {
		s.Tags = []string{}
	}
	if s.Seeds == nil {
		s.Seeds = []string{}
	}
	return s
}

// viewOf draws a parsed map file. The revision is the hash of the bytes it was parsed from.
func viewOf(m MapFile, revision string) View {
	return View{
		ID:          m.ID,
		Title:       m.Title,
		Purpose:     m.Purpose,
		Revision:    revision,
		Created:     m.Created,
		Updated:     m.Updated,
		Scope:       normalizeScope(m.Scope),
		Nodes:       nonNilNodes(m.Nodes),
		Edges:       nonNilEdges(m.Edges),
		Exclusions:  nonNilStrings(m.Exclusions),
		Dismissed:   nonNilStrings(m.Dismissed),
		Annotations: nonNilAnnotations(m.Annotations),
	}
}

func nonNilNodes(v []Node) []Node {
	if v == nil {
		return []Node{}
	}
	return v
}

func nonNilEdges(v []Edge) []Edge {
	if v == nil {
		return []Edge{}
	}
	return v
}

func nonNilStrings(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

func nonNilAnnotations(v map[string]string) map[string]string {
	if v == nil {
		return map[string]string{}
	}
	return v
}

// List returns the readable maps, newest first (then by id), and a diagnostic for each folder it cannot read. A folder
// that is not a map id, has no map.yml, has an unsupported version, or whose map.yml names another id is a diagnostic.
func List(ctx context.Context, snap content.Snapshot) (Listing, error) {
	out := Listing{Maps: []Summary{}, Diagnostics: []Diagnostic{}}
	entries, err := fs.ReadDir(snap.Main, "maps")
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		mapPath := path.Join("maps", name, "map.yml")
		diagnose := func(msg string) {
			out.Diagnostics = append(out.Diagnostics, Diagnostic{Path: mapPath, Message: msg})
		}
		if _, err := mapDir(name); err != nil {
			diagnose("folder name is not a map id")
			continue
		}
		data, err := readMapYML(snap, name)
		if errors.Is(err, ErrNotFound) {
			diagnose("map.yml is missing")
			continue
		}
		if err != nil {
			return out, err
		}
		m, err := ParseMap(data)
		if errors.Is(err, ErrUnsupportedVersion) {
			diagnose(fmt.Sprintf("%v: %v", ErrReadOnly, err))
			continue
		}
		if err != nil {
			diagnose(err.Error())
			continue
		}
		if m.ID != name {
			diagnose("map id does not match its folder name")
			continue
		}
		out.Maps = append(out.Maps, Summary{ID: m.ID, Title: m.Title, Nodes: len(m.Nodes), Updated: m.Updated})
	}
	sort.Slice(out.Maps, func(i, j int) bool {
		if out.Maps[i].Updated.Equal(out.Maps[j].Updated) {
			return out.Maps[i].ID < out.Maps[j].ID
		}
		return out.Maps[i].Updated.After(out.Maps[j].Updated)
	})
	return out, nil
}

// Get returns one map as its file holds it. A map this build cannot read is ErrReadOnly.
func Get(ctx context.Context, snap content.Snapshot, id string) (View, error) {
	data, err := readMapYML(snap, id)
	if err != nil {
		return View{}, err
	}
	m, err := ParseMap(data)
	if errors.Is(err, ErrUnsupportedVersion) {
		return View{}, fmt.Errorf("%w: %v", ErrReadOnly, err)
	}
	if err != nil {
		return View{}, err
	}
	if m.ID != id {
		return View{}, ErrNotFound
	}
	return viewOf(m, revisionOf(data)), nil
}

// Create writes a new map as maps/<id>/map.yml in one publish-branch commit. The base is snap, so a branch that moved
// since it was read is refused. The id is random, and an id already in use is ErrExists.
func Create(ctx context.Context, t Target, snap content.Snapshot, in NewMap, author repo.Signature, now time.Time) (View, error) {
	if strings.TrimSpace(in.Title) == "" {
		in.Title = "Untitled map"
	}
	var idBytes [16]byte
	if _, err := rand.Read(idBytes[:]); err != nil {
		return View{}, fmt.Errorf("maps: id: %w", err)
	}
	id := hex.EncodeToString(idBytes[:])
	dir, err := mapDir(id)
	if err != nil {
		return View{}, err
	}
	if _, err := fs.Stat(snap.Main, dir); err == nil {
		return View{}, ErrExists
	} else if !errors.Is(err, fs.ErrNotExist) {
		return View{}, err
	}
	at := now.UTC()
	m := MapFile{
		Version: SupportedVersion,
		ID:      id,
		Title:   in.Title,
		Purpose: in.Purpose,
		Created: at,
		Updated: at,
		Scope:   normalizeScope(in.Scope),
	}
	data, err := EncodeMap(m)
	if err != nil {
		return View{}, err
	}
	changes := []repo.Change{{Path: path.Join(dir, "map.yml"), Content: data}}
	if _, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev), changes, "Create map "+in.Title, author); err != nil {
		return View{}, err
	}
	return viewOf(m, revisionOf(data)), nil
}

// Delete removes every file of a map in one publish-branch commit. expectedRevision must be the revision the caller
// read; a different one is ErrStale and nothing is removed. Only the raw bytes are needed, so a map this build cannot
// read can still be deleted. Entries are not touched.
func Delete(ctx context.Context, t Target, snap content.Snapshot, id, expectedRevision string, author repo.Signature) error {
	dir, err := mapDir(id)
	if err != nil {
		return err
	}
	data, err := readMapYML(snap, id)
	if err != nil {
		return err
	}
	if revisionOf(data) != expectedRevision {
		return ErrStale
	}
	var changes []repo.Change
	err = fs.WalkDir(snap.Main, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			changes = append(changes, repo.Change{Path: p, Delete: true})
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(changes) == 0 {
		return ErrNotFound
	}
	_, err = t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev), changes, "Delete map "+id, author)
	return err
}
