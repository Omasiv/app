package maps

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"path"
	"reflect"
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
	ErrInvalid  = errors.New("maps: invalid value")
)

// Target is the site a map is written to.
type Target struct {
	Site *site.Site
}

// Summary is a map in the list: its title, its drawn node count and when it was last updated.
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

// View is one map as drawn. Revision identifies the bytes it was read from, and is the base an edit names. Diagnostics
// name damaged layers that were ignored.
type View struct {
	ID          string
	Title       string
	Purpose     string
	Revision    string
	Created     time.Time
	Updated     time.Time
	Scope       Scope
	Exclusions  []string
	Dismissed   []string
	Annotations map[string]string
	Graph       Graph
	Diagnostics []string
}

// NewMap is the editable part of a new map.
type NewMap struct {
	Title   string
	Purpose string
	Scope   Scope
}

// CanvasLayout is the canvas state a caller saves: the positions to set (keys it does not send keep theirs) and the view.
type CanvasLayout struct {
	Positions map[string]Position
	View      CanvasView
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

// revisionOf identifies a map by its map.yml and layout.yml bytes.
func revisionOf(mapYML, layoutYML []byte) string {
	h := sha256.New()
	h.Write(mapYML)
	h.Write([]byte{0})
	h.Write(layoutYML)
	return hex.EncodeToString(h.Sum(nil))
}

// mapFiles are the raw bytes of one map folder. A nil slice is an absent file.
type mapFiles struct {
	mapYML, layoutYML, discoveredYML []byte
}

// readOptional reads p from the snapshot. nil means the file does not exist.
func readOptional(snap content.Snapshot, p string) ([]byte, error) {
	if err := snap.Ensure(p); err != nil {
		return nil, err
	}
	data, err := fs.ReadFile(snap.Main, p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return data, err
}

// readMapFiles reads the three files of map id. A missing map.yml is ErrNotFound.
func readMapFiles(snap content.Snapshot, id string) (mapFiles, error) {
	var f mapFiles
	dir, err := mapDir(id)
	if err != nil {
		return f, err
	}
	if f.mapYML, err = readOptional(snap, path.Join(dir, "map.yml")); err != nil {
		return f, err
	}
	if f.mapYML == nil {
		return f, ErrNotFound
	}
	if f.layoutYML, err = readOptional(snap, path.Join(dir, "layout.yml")); err != nil {
		return f, err
	}
	if f.discoveredYML, err = readOptional(snap, path.Join(dir, "discovered.yml")); err != nil {
		return f, err
	}
	return f, nil
}

// parsed is one map's layers. A damaged discovered or layout layer is replaced by an empty one and described in
// diagnostics.
type parsed struct {
	m           MapFile
	l           Layout
	d           Discovered
	revision    string
	diagnostics []string
}

// parseFiles reads the layers of map id. An unsupported map.yml is ErrReadOnly; a map.yml for another id is
// ErrNotFound.
func parseFiles(id string, f mapFiles) (parsed, error) {
	m, err := ParseMap(f.mapYML)
	if errors.Is(err, ErrUnsupportedVersion) {
		return parsed{}, fmt.Errorf("%w: %v", ErrReadOnly, err)
	}
	if err != nil {
		return parsed{}, err
	}
	if m.ID != id {
		return parsed{}, ErrNotFound
	}
	out := parsed{m: m, revision: revisionOf(f.mapYML, f.layoutYML), diagnostics: []string{}}
	out.l = Layout{Version: SupportedVersion, Positions: map[string]Position{}}
	if f.layoutYML != nil {
		if l, err := ParseLayout(f.layoutYML); err != nil {
			out.diagnostics = append(out.diagnostics, "layout.yml is unreadable and was ignored; node positions reset")
		} else {
			out.l = l
		}
	}
	out.d = Discovered{Nodes: []Node{}, Edges: []Edge{}}
	if f.discoveredYML != nil {
		if d, err := ParseDiscovered(f.discoveredYML); err != nil {
			out.diagnostics = append(out.diagnostics, "discovered.yml is unreadable and was ignored; refresh the map")
		} else {
			out.d = d
		}
	}
	return out, nil
}

// view draws the parsed map with titles as the live titles of its nodes. A node whose key is absent from titles is
// missing.
func (p parsed) view(titles Titles) View {
	return View{
		ID:          p.m.ID,
		Title:       p.m.Title,
		Purpose:     p.m.Purpose,
		Revision:    p.revision,
		Created:     p.m.Created,
		Updated:     p.m.Updated,
		Scope:       normalizeScope(p.m.Scope),
		Exclusions:  nonNilStrings(p.m.Exclusions),
		Dismissed:   nonNilStrings(p.m.Dismissed),
		Annotations: nonNilAnnotations(p.m.Annotations),
		Graph:       Merge(p.m, p.d, p.l, titles),
		Diagnostics: p.diagnostics,
	}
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

// List returns the readable maps, newest first (then by id), with the node count each draws, and a diagnostic for each
// folder it cannot read. A folder that is not a map id, has no map.yml, has an unsupported version, or whose map.yml names
// another id is a diagnostic.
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
		f, err := readMapFiles(snap, name)
		if errors.Is(err, ErrNotFound) {
			diagnose("map.yml is missing")
			continue
		}
		if err != nil {
			return out, err
		}
		p, err := parseFiles(name, f)
		if errors.Is(err, ErrNotFound) {
			diagnose("map id does not match its folder name")
			continue
		}
		if err != nil {
			diagnose(err.Error())
			continue
		}
		out.Maps = append(out.Maps, Summary{
			ID:      p.m.ID,
			Title:   p.m.Title,
			Nodes:   len(Merge(p.m, p.d, p.l, nil).Nodes),
			Updated: p.m.Updated,
		})
	}
	sort.Slice(out.Maps, func(i, j int) bool {
		if out.Maps[i].Updated.Equal(out.Maps[j].Updated) {
			return out.Maps[i].ID < out.Maps[j].ID
		}
		return out.Maps[i].Updated.After(out.Maps[j].Updated)
	})
	return out, nil
}

// Get returns one map as drawn, with the live titles of its nodes. A map this build cannot read is ErrReadOnly.
func Get(ctx context.Context, snap content.Snapshot, id string) (View, error) {
	f, err := readMapFiles(snap, id)
	if err != nil {
		return View{}, err
	}
	p, err := parseFiles(id, f)
	if err != nil {
		return View{}, err
	}
	titles, err := titlesOf(snap)
	if err != nil {
		return View{}, err
	}
	return p.view(titles), nil
}

// Create writes a new map in one publish-branch commit: map.yml, an empty layout.yml, and the first discovered.yml built
// from the site as it is now. The base is snap, so a branch that moved since it was read is refused. The id is random,
// and an id already in use is ErrExists.
func Create(ctx context.Context, t Target, snap content.Snapshot, in NewMap, author repo.Signature, now time.Time) (View, error) {
	if strings.TrimSpace(in.Title) == "" {
		in.Title = "Untitled map"
	}
	scope := normalizeScope(in.Scope)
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
		Scope:   scope,
	}
	f, err := encodeLayers(m, Layout{Version: SupportedVersion, Positions: map[string]Position{}}, scope, snap)
	if err != nil {
		return View{}, err
	}
	idx, err := indexBytes(id, f, snap)
	if err != nil {
		return View{}, err
	}
	changes := []repo.Change{
		{Path: path.Join(dir, "map.yml"), Content: f.mapYML},
		{Path: path.Join(dir, "layout.yml"), Content: f.layoutYML},
		{Path: path.Join(dir, "discovered.yml"), Content: f.discoveredYML},
		{Path: path.Join(dir, "index.md"), Content: idx},
	}
	if _, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev), changes, "Create map "+in.Title, author); err != nil {
		return View{}, err
	}
	return viewOfFiles(id, f, snap)
}

// Delete removes every file of a map in one publish-branch commit. expectedRevision must be the revision the caller
// read; a different one is ErrStale and nothing is removed. Only the raw bytes are needed, so a map this build cannot
// read can still be deleted. Entries are not touched.
func Delete(ctx context.Context, t Target, snap content.Snapshot, id, expectedRevision string, author repo.Signature) error {
	dir, err := mapDir(id)
	if err != nil {
		return err
	}
	f, err := readMapFiles(snap, id)
	if err != nil {
		return err
	}
	if revisionOf(f.mapYML, f.layoutYML) != expectedRevision {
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

// finite reports whether every number in a layout is a finite number, which a saved canvas must be.
func finite(l CanvasLayout) error {
	check := func(v float64) error {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("%w: canvas values must be finite numbers", ErrInvalid)
		}
		return nil
	}
	for _, p := range l.Positions {
		if err := check(p.X); err != nil {
			return err
		}
		if err := check(p.Y); err != nil {
			return err
		}
	}
	for _, v := range []float64{l.View.X, l.View.Y, l.View.Zoom} {
		if err := check(v); err != nil {
			return err
		}
	}
	return nil
}

// SaveLayout saves the canvas of map id (layout.yml only) in one publish-branch commit. Positions merge: each incoming
// position replaces the stored one for its key, and stored positions the caller does not send are kept, so a node out of
// scope or cut by the cap keeps its place. The view is replaced. A layout that would not change makes no commit.
func SaveLayout(ctx context.Context, t Target, snap content.Snapshot, id, expectedRevision string, l CanvasLayout, author repo.Signature) (View, error) {
	if err := finite(l); err != nil {
		return View{}, err
	}
	f, err := readMapFiles(snap, id)
	if err != nil {
		return View{}, err
	}
	p, err := parseFiles(id, f)
	if err != nil {
		return View{}, err
	}
	if p.revision != expectedRevision {
		return View{}, ErrStale
	}
	merged := make(map[string]Position, len(p.l.Positions)+len(l.Positions))
	for k, pos := range p.l.Positions {
		merged[k] = pos
	}
	for k, pos := range l.Positions {
		merged[k] = pos
	}
	next := Layout{Version: SupportedVersion, Positions: merged, View: l.View}
	if reflect.DeepEqual(next, p.l) {
		return viewOfFiles(id, f, snap)
	}
	layoutYML, err := EncodeLayout(next)
	if err != nil {
		return View{}, err
	}
	dir, err := mapDir(id)
	if err != nil {
		return View{}, err
	}
	changes := []repo.Change{{Path: path.Join(dir, "layout.yml"), Content: layoutYML}}
	if _, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev), changes, "Save map layout", author); err != nil {
		return View{}, err
	}
	f.layoutYML = layoutYML
	return viewOfFiles(id, f, snap)
}

// Refresh rebuilds the discovered layer of map id from the site as it is now, and commits it only when it changed. A
// refresh that finds nothing new makes no commit.
func Refresh(ctx context.Context, t Target, snap content.Snapshot, id string, author repo.Signature) (View, error) {
	dir, err := mapDir(id)
	if err != nil {
		return View{}, err
	}
	f, err := readMapFiles(snap, id)
	if err != nil {
		return View{}, err
	}
	p, err := parseFiles(id, f)
	if err != nil {
		return View{}, err
	}
	in, _, err := gather(snap, p.m.Scope)
	if err != nil {
		return View{}, err
	}
	data, err := EncodeDiscovered(Discover(p.m.Scope, in))
	if err != nil {
		return View{}, err
	}
	next := f
	next.discoveredYML = data
	idx, err := indexBytes(id, next, snap)
	if err != nil {
		return View{}, err
	}
	stored, err := readOptional(snap, path.Join(dir, "index.md"))
	if err != nil {
		return View{}, err
	}
	var changes []repo.Change
	if !bytes.Equal(data, f.discoveredYML) {
		changes = append(changes, repo.Change{Path: path.Join(dir, "discovered.yml"), Content: data})
	}
	if !bytes.Equal(idx, stored) {
		changes = append(changes, repo.Change{Path: path.Join(dir, "index.md"), Content: idx})
	}
	if len(changes) > 0 {
		if _, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev), changes, "Refresh map", author); err != nil {
			return View{}, err
		}
	}
	return viewOfFiles(id, next, snap)
}

// UpdateScope replaces the scope of map id and rebuilds its discovery, in one publish-branch commit. expectedRevision
// must be the revision the caller read. A scope that would not change, with discovery that would not change, makes no
// commit.
func UpdateScope(ctx context.Context, t Target, snap content.Snapshot, id, expectedRevision string, scope Scope, author repo.Signature, now time.Time) (View, error) {
	dir, err := mapDir(id)
	if err != nil {
		return View{}, err
	}
	f, err := readMapFiles(snap, id)
	if err != nil {
		return View{}, err
	}
	if revisionOf(f.mapYML, f.layoutYML) != expectedRevision {
		return View{}, ErrStale
	}
	scope = normalizeScope(scope)
	mapYML, err := PatchMap(f.mapYML, MapEdit{Scope: &scope}, now)
	if err != nil {
		return View{}, err
	}
	in, _, err := gather(snap, scope)
	if err != nil {
		return View{}, err
	}
	data, err := EncodeDiscovered(Discover(scope, in))
	if err != nil {
		return View{}, err
	}
	var changes []repo.Change
	if !bytes.Equal(mapYML, f.mapYML) {
		changes = append(changes, repo.Change{Path: path.Join(dir, "map.yml"), Content: mapYML})
	}
	if !bytes.Equal(data, f.discoveredYML) {
		changes = append(changes, repo.Change{Path: path.Join(dir, "discovered.yml"), Content: data})
	}
	next := f
	next.mapYML, next.discoveredYML = mapYML, data
	idx, err := indexBytes(id, next, snap)
	if err != nil {
		return View{}, err
	}
	stored, err := readOptional(snap, path.Join(dir, "index.md"))
	if err != nil {
		return View{}, err
	}
	if !bytes.Equal(idx, stored) {
		changes = append(changes, repo.Change{Path: path.Join(dir, "index.md"), Content: idx})
	}
	if len(changes) > 0 {
		if _, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev), changes, "Update map scope", author); err != nil {
			return View{}, err
		}
	}
	return viewOfFiles(id, next, snap)
}

// encodeLayers is the three files of a new map, with discovery built from the site as snap shows it.
func encodeLayers(m MapFile, l Layout, scope Scope, snap content.Snapshot) (mapFiles, error) {
	mapYML, err := EncodeMap(m)
	if err != nil {
		return mapFiles{}, err
	}
	layoutYML, err := EncodeLayout(l)
	if err != nil {
		return mapFiles{}, err
	}
	in, _, err := gather(snap, scope)
	if err != nil {
		return mapFiles{}, err
	}
	discoveredYML, err := EncodeDiscovered(Discover(scope, in))
	if err != nil {
		return mapFiles{}, err
	}
	return mapFiles{mapYML: mapYML, layoutYML: layoutYML, discoveredYML: discoveredYML}, nil
}

// indexBytes is the index.md of a map built from files, with the titles the snapshot shows.
func indexBytes(id string, f mapFiles, snap content.Snapshot) ([]byte, error) {
	p, err := parseFiles(id, f)
	if err != nil {
		return nil, err
	}
	titles, err := titlesOf(snap)
	if err != nil {
		return nil, err
	}
	return RenderIndex(p.m, p.view(titles).Graph), nil
}

// viewOfFiles draws a map from the files it is about to be, with the titles the snapshot shows.
func viewOfFiles(id string, f mapFiles, snap content.Snapshot) (View, error) {
	p, err := parseFiles(id, f)
	if err != nil {
		return View{}, err
	}
	titles, err := titlesOf(snap)
	if err != nil {
		return View{}, err
	}
	return p.view(titles), nil
}
