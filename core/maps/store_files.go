package maps

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path"
	"strings"
)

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

// readMapFiles reads the three files of map id. A missing map.yml is ErrNotFound.
func readMapFiles(ctx context.Context, s Store, id string) (mapFiles, error) {
	var f mapFiles
	dir, err := mapDir(id)
	if err != nil {
		return f, err
	}
	if f.mapYML, err = s.Read(ctx, path.Join(dir, "map.yml")); err != nil {
		return f, err
	}
	if f.mapYML == nil {
		return f, ErrNotFound
	}
	if f.layoutYML, err = s.Read(ctx, path.Join(dir, "layout.yml")); err != nil {
		return f, err
	}
	if f.discoveredYML, err = s.Read(ctx, path.Join(dir, "discovered.yml")); err != nil {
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

// errSites refuses a change that would need a site's entries, which are not read yet (ADR 0141).
var errSites = fmt.Errorf("%w: this map draws from sites, which this version cannot read", ErrInvalid)

// titles is the live title of every note and saved item. An entry keeps its stored title, because no site is read.
func (p parsed) titles(in Inputs) Titles {
	titles := make(Titles, len(in.Notes)+len(in.Saved))
	for _, n := range in.Notes {
		titles[NoteKey(n.ID)] = n.Title
	}
	for _, it := range in.Saved {
		titles[SavedKey(it.ID)] = it.Title
	}
	for _, list := range [][]Node{p.d.Nodes, p.m.Nodes} {
		for _, n := range list {
			if n.Type == Entry {
				titles[n.Key] = n.Title
			}
		}
	}
	return titles
}

// view draws the parsed map. A node whose note or saved item is not in the Library is missing.
func (p parsed) view(in Inputs) View {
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
		Graph:       Merge(p.m, p.d, p.l, p.titles(in)),
		Diagnostics: p.diagnostics,
	}
}

// normalizeScope makes every list non-nil, so the file writes empty lists rather than nulls.
func normalizeScope(s Scope) Scope {
	if s.Sites == nil {
		s.Sites = []SiteScope{}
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

// encodeLayers is the three files of a new map, with discovery built from in.
func encodeLayers(m MapFile, l Layout, scope Scope, in Inputs) (mapFiles, error) {
	mapYML, err := EncodeMap(m)
	if err != nil {
		return mapFiles{}, err
	}
	layoutYML, err := EncodeLayout(l)
	if err != nil {
		return mapFiles{}, err
	}
	discoveredYML, err := EncodeDiscovered(Discover(scope, in))
	if err != nil {
		return mapFiles{}, err
	}
	return mapFiles{mapYML: mapYML, layoutYML: layoutYML, discoveredYML: discoveredYML}, nil
}

// indexBytes is the index.md of a map built from files.
func indexBytes(id string, f mapFiles, in Inputs) ([]byte, error) {
	p, err := parseFiles(id, f)
	if err != nil {
		return nil, err
	}
	return RenderIndex(p.m, p.view(in).Graph), nil
}

// viewOfFiles draws a map from the files it is about to be.
func viewOfFiles(id string, f mapFiles, in Inputs) (View, error) {
	p, err := parseFiles(id, f)
	if err != nil {
		return View{}, err
	}
	return p.view(in), nil
}
