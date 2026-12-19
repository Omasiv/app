package maps

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/Omasiv/app/core/content"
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
