package api

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"path"
	"reflect"

	"github.com/webxsid/pressroom/core/maps"
)

// MapOp is one author edit to a map. Op names the change (addNode, removeNode,
// updateNode, addEdge, removeEdge, excludeEdge, restoreEdge, annotateEdge,
// dismissEdge or relinkNode). Each op reads only the fields it needs: Node for
// the node ops, Edge for the edge ops, Key for removeNode and updateNode, Key and
// NewKey for relinkNode, and Text for annotateEdge.
type MapOp struct {
	Op     string     `json:"op"`
	Node   *maps.Node `json:"node,omitempty"`
	Edge   *maps.Edge `json:"edge,omitempty"`
	Key    string     `json:"key,omitempty"`
	NewKey string     `json:"newKey,omitempty"`
	Text   string     `json:"text,omitempty"`
}

// readMapFilesFS reads the three files of map id from a Library tree. A missing
// map.yml is ErrMapNotFound.
func readMapFilesFS(root fs.FS, id string) (mapFiles, error) {
	var f mapFiles
	dir, err := mapDir(id)
	if err != nil {
		return f, err
	}
	mapYML, ok, err := readFSOptional(root, path.Join(dir, "map.yml"))
	if err != nil {
		return f, err
	}
	if !ok {
		return f, ErrMapNotFound
	}
	f.mapYML = mapYML
	if f.layoutYML, _, err = readFSOptional(root, path.Join(dir, "layout.yml")); err != nil {
		return f, err
	}
	if f.discoveredYML, _, err = readFSOptional(root, path.Join(dir, "discovered.yml")); err != nil {
		return f, err
	}
	return f, nil
}

// EditMap applies ops in order to map id and commits the result locally as
// "Edit map". expectedRevision must match the map as it is now, or the edit is
// ErrMapStale. An invalid op aborts the whole edit with ErrMapInvalid and writes
// nothing. An edit that changes nothing makes no commit. An unsupported map is
// ErrMapReadOnly.
func (s *Service) EditMap(id, expectedRevision string, ops []MapOp) (MapView, error) {
	var out MapView
	err := s.libraryWrite(
		context.Background(),
		func(site fs.FS, _ func(string) string) (map[string][]byte, string, error) {
			f, err := readMapFilesFS(site, id)
			if err != nil {
				return nil, "", err
			}
			p, err := parseMapFiles(id, f)
			if err != nil {
				return nil, "", err
			}
			if p.revision != expectedRevision {
				return nil, "", ErrMapStale
			}
			st := mapEdit{m: p.m, l: p.l}
			st.m.Nodes = append([]maps.Node(nil), p.m.Nodes...)
			st.m.Edges = append([]maps.Edge(nil), p.m.Edges...)
			st.m.Exclusions = append([]string(nil), p.m.Exclusions...)
			st.m.Dismissed = append([]string(nil), p.m.Dismissed...)
			st.m.Annotations = make(map[string]string, len(p.m.Annotations))
			for k, v := range p.m.Annotations {
				st.m.Annotations[k] = v
			}
			st.l.Positions = make(map[string]maps.Position, len(p.l.Positions))
			for k, v := range p.l.Positions {
				st.l.Positions[k] = v
			}

			for i, op := range ops {
				if err := st.apply(op); err != nil {
					return nil, "", fmt.Errorf("op %d (%s): %w", i, op.Op, err)
				}
			}

			mapYML, err := maps.PatchMap(f.mapYML, maps.MapEdit{
				Nodes:       &st.m.Nodes,
				Edges:       &st.m.Edges,
				Exclusions:  &st.m.Exclusions,
				Dismissed:   &st.m.Dismissed,
				Annotations: &st.m.Annotations,
			}, s.now())
			if err != nil {
				return nil, "", err
			}
			files := map[string][]byte{}
			next := f
			if !bytes.Equal(mapYML, f.mapYML) {
				files[path.Join("maps", id, "map.yml")] = mapYML
				next.mapYML = mapYML
			}
			if !reflect.DeepEqual(st.l, p.l) {
				layoutYML, err := maps.EncodeLayout(st.l)
				if err != nil {
					return nil, "", err
				}
				files[path.Join("maps", id, "layout.yml")] = layoutYML
				next.layoutYML = layoutYML
			}
			// The view is drawn from exactly the files about to be committed.
			if out, err = buildMapView(site, id, next, nil); err != nil {
				return nil, "", err
			}
			if len(files) == 0 {
				return nil, "", nil
			}
			return files, "Edit map", nil
		},
	)
	if err != nil {
		return MapView{}, err
	}
	return out, nil
}

// SaveMapLayout writes the canvas layout of map id (layout.yml only) as a local
// commit "Save map layout". Positions and the view must be finite numbers.
// Positions merge: each incoming position replaces the stored one for its key,
// and stored positions whose keys the incoming layout does not mention are kept
// (a node out of scope or cut by the cap keeps its place). The view is replaced.
// map.yml is not touched. A merged layout equal to the stored one makes no commit.
func (s *Service) SaveMapLayout(id, expectedRevision string, l maps.Layout) (MapView, error) {
	if err := finite(l); err != nil {
		return MapView{}, err
	}
	if l.Positions == nil {
		l.Positions = map[string]maps.Position{}
	}
	var out MapView
	err := s.libraryWrite(
		context.Background(),
		func(site fs.FS, _ func(string) string) (map[string][]byte, string, error) {
			f, err := readMapFilesFS(site, id)
			if err != nil {
				return nil, "", err
			}
			p, err := parseMapFiles(id, f)
			if err != nil {
				return nil, "", err
			}
			if p.revision != expectedRevision {
				return nil, "", ErrMapStale
			}
			// Merge over the stored positions: keys the caller does not send keep their place.
			merged := make(map[string]maps.Position, len(p.l.Positions)+len(l.Positions))
			for k, pos := range p.l.Positions {
				merged[k] = pos
			}
			for k, pos := range l.Positions {
				merged[k] = pos
			}
			next := maps.Layout{Version: maps.SupportedVersion, Positions: merged, View: l.View}
			stored := p.l
			if stored.Positions == nil {
				stored.Positions = map[string]maps.Position{}
			}
			if reflect.DeepEqual(next, stored) {
				out, err = buildMapView(site, id, f, nil)
				return nil, "", err
			}
			layoutYML, err := maps.EncodeLayout(next)
			if err != nil {
				return nil, "", err
			}
			// The view is drawn from exactly the files about to be committed.
			committed := f
			committed.layoutYML = layoutYML
			if out, err = buildMapView(site, id, committed, nil); err != nil {
				return nil, "", err
			}
			return map[string][]byte{
				path.Join("maps", id, "layout.yml"): layoutYML,
			}, "Save map layout", nil
		},
	)
	if err != nil {
		return MapView{}, err
	}
	return out, nil
}

// UpdateMapScope replaces the scope of map id in map.yml ("Update map scope"),
// then refreshes its discovery, which is its own commit ("Refresh map").
func (s *Service) UpdateMapScope(id, expectedRevision string, sc maps.Scope) (MapView, error) {
	sc = normalizeScope(sc)
	err := s.libraryWrite(
		context.Background(),
		func(site fs.FS, _ func(string) string) (map[string][]byte, string, error) {
			f, err := readMapFilesFS(site, id)
			if err != nil {
				return nil, "", err
			}
			p, err := parseMapFiles(id, f)
			if err != nil {
				return nil, "", err
			}
			if p.revision != expectedRevision {
				return nil, "", ErrMapStale
			}
			mapYML, err := maps.PatchMap(f.mapYML, maps.MapEdit{Scope: &sc}, s.now())
			if err != nil {
				return nil, "", err
			}
			if bytes.Equal(mapYML, f.mapYML) {
				return nil, "", nil
			}
			return map[string][]byte{
				path.Join("maps", id, "map.yml"): mapYML,
			}, "Update map scope", nil
		},
	)
	if err != nil {
		return MapView{}, err
	}
	return s.RefreshMap(id)
}
