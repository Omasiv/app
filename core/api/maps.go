package api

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

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/maps"
	"github.com/webxsid/pressroom/core/notes"
)

var (
	ErrMapNotFound = errors.New("map not found")
	ErrMapStale    = errors.New("map changed elsewhere since it was opened")
	ErrMapReadOnly = errors.New("map format is unsupported and read-only")
	ErrMapInvalid  = errors.New("map edit is invalid")
)

// MapSummary is the list entry for one map.
type MapSummary struct {
	ID      string    `json:"id"`
	Title   string    `json:"title"`
	Nodes   int       `json:"nodes"`
	Updated time.Time `json:"updated"`
}

// MapDiagnostic describes one map folder that could not be listed.
type MapDiagnostic struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

// MapList contains valid map summaries and per-folder diagnostics.
type MapList struct {
	Maps        []MapSummary    `json:"maps"`
	Diagnostics []MapDiagnostic `json:"diagnostics"`
}

// MapView is a map as drawn, with the revision its files had when read.
// Diagnostics report damaged layers that were ignored.
type MapView struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Purpose     string     `json:"purpose"`
	Revision    string     `json:"revision"`
	Scope       maps.Scope `json:"scope"`
	Graph       maps.Graph `json:"graph"`
	Diagnostics []string   `json:"diagnostics"`
}

// MapCreate contains the editable fields for a new map.
type MapCreate struct {
	Title   string     `json:"title"`
	Purpose string     `json:"purpose"`
	Scope   maps.Scope `json:"scope"`
}

// mapDir returns the folder of a map, after checking the ID is 32 lowercase hex.
func mapDir(id string) (string, error) {
	if len(id) != 32 {
		return "", ErrMapNotFound
	}
	if _, err := hex.DecodeString(id); err != nil || strings.ToLower(id) != id {
		return "", ErrMapNotFound
	}
	return path.Join("maps", id), nil
}

// mapRevision identifies a map by its map.yml and layout.yml bytes.
func mapRevision(mapYML, layoutYML []byte) string {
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

// readOptional reads p at rev. ok is false when the file does not exist.
func readOptional(lib *library, rev, p string) (data []byte, ok bool, err error) {
	data, err = lib.repo.ReadFile(rev, p)
	if errors.Is(err, gitsync.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}

// readMapFiles reads the three files of map id. A missing map.yml is ErrMapNotFound.
func readMapFiles(lib *library, rev, id string) (mapFiles, error) {
	var f mapFiles
	dir, err := mapDir(id)
	if err != nil {
		return f, err
	}
	mapYML, ok, err := readOptional(lib, rev, path.Join(dir, "map.yml"))
	if err != nil {
		return f, err
	}
	if !ok {
		return f, ErrMapNotFound
	}
	f.mapYML = mapYML
	if f.layoutYML, _, err = readOptional(lib, rev, path.Join(dir, "layout.yml")); err != nil {
		return f, err
	}
	if f.discoveredYML, _, err = readOptional(lib, rev, path.Join(dir, "discovered.yml")); err != nil {
		return f, err
	}
	return f, nil
}

// parseDiscovered reads discovered.yml; an absent file is an empty layer.
func parseDiscovered(src []byte) (maps.Discovered, error) {
	if src == nil {
		return maps.Discovered{Nodes: []maps.Node{}, Edges: []maps.Edge{}}, nil
	}
	d, err := maps.ParseDiscovered(src)
	if err != nil {
		return maps.Discovered{Nodes: []maps.Node{}, Edges: []maps.Edge{}}, err
	}
	return d, nil
}

// mapTitles reads the current title of every Library note and saved item, keyed
// by node key. A note that does not parse is not a note, so it has no title here.
func mapTitles(lib *library, rev string) (maps.Titles, error) {
	titles := maps.Titles{}
	root, err := lib.repo.FS(rev)
	if err != nil {
		return nil, err
	}
	entries, err := fs.ReadDir(root, "notes")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		data, err := lib.repo.ReadFile(rev, path.Join("notes", entry.Name()))
		if err != nil {
			continue
		}
		doc, err := notes.Parse(data)
		if err != nil || doc.ID == notes.ScratchpadID || entry.Name() != doc.ID+".md" {
			continue
		}
		titles[maps.NoteKey(doc.ID)] = doc.Title
	}
	items, err := readItems(root)
	if err != nil {
		return nil, err
	}
	for id, it := range items {
		titles[maps.SavedKey(id)] = it.Title
	}
	return titles, nil
}

// normalizeScope returns s with every slice non-nil, so it encodes and serialises
// as empty lists.
func normalizeScope(s maps.Scope) maps.Scope {
	sites := make([]maps.SiteScope, len(s.Sites))
	for i, site := range s.Sites {
		if site.Collections == nil {
			site.Collections = []string{}
		}
		sites[i] = site
	}
	s.Sites = sites
	if s.Tags == nil {
		s.Tags = []string{}
	}
	if s.Seeds == nil {
		s.Seeds = []string{}
	}
	return s
}

// parsedMap is one map's layers. A damaged discovered or layout layer is
// replaced by an empty one and described in diagnostics.
type parsedMap struct {
	m           maps.MapFile
	d           maps.Discovered
	l           maps.Layout
	revision    string
	diagnostics []string
}

// parseMapFiles reads the layers of map id. An unsupported map.yml is
// ErrMapReadOnly and a map.yml for another ID is ErrMapNotFound.
func parseMapFiles(id string, f mapFiles) (parsedMap, error) {
	m, err := maps.ParseMap(f.mapYML)
	if errors.Is(err, maps.ErrUnsupportedVersion) {
		return parsedMap{}, fmt.Errorf("%w: %v", ErrMapReadOnly, err)
	}
	if err != nil {
		return parsedMap{}, err
	}
	if m.ID != id {
		return parsedMap{}, ErrMapNotFound
	}
	diagnostics := []string{}

	d, err := parseDiscovered(f.discoveredYML)
	if err != nil {
		diagnostics = append(diagnostics, "discovered.yml is unreadable and was ignored; refresh the map")
	}
	l := maps.Layout{Version: maps.SupportedVersion, Positions: map[string]maps.Position{}}
	if f.layoutYML != nil {
		if parsed, err := maps.ParseLayout(f.layoutYML); err != nil {
			diagnostics = append(diagnostics, "layout.yml is unreadable and was ignored; node positions reset")
		} else {
			l = parsed
		}
	}
	return parsedMap{
		m:           m,
		d:           d,
		l:           l,
		revision:    mapRevision(f.mapYML, f.layoutYML),
		diagnostics: diagnostics,
	}, nil
}

// view draws the parsed map with titles as the live titles of its nodes. A node
// whose key is absent from titles is missing.
func (p parsedMap) view(titles maps.Titles) MapView {
	return MapView{
		ID:          p.m.ID,
		Title:       p.m.Title,
		Purpose:     p.m.Purpose,
		Revision:    p.revision,
		Scope:       normalizeScope(p.m.Scope),
		Graph:       maps.Merge(p.m, p.d, p.l, titles),
		Diagnostics: p.diagnostics,
	}
}

// buildMapView merges one map's files into the view a caller draws. Layers that
// are damaged are replaced by empty ones and reported in Diagnostics. Entry
// nodes without a live title keep their stored title (GetMap's cheap path).
func buildMapView(id string, f mapFiles, live maps.Titles) (MapView, error) {
	p, err := parseMapFiles(id, f)
	if err != nil {
		return MapView{}, err
	}
	titles := maps.Titles{}
	for key, title := range live {
		titles[key] = title
	}
	for _, n := range append(append([]maps.Node{}, p.m.Nodes...), p.d.Nodes...) {
		if n.Type == maps.Entry {
			if _, ok := titles[n.Key]; !ok {
				titles[n.Key] = n.Title
			}
		}
	}
	return p.view(titles), nil
}

// ListMaps returns valid maps ordered by updated time descending, then ID.
// Folders that cannot be read are listed as diagnostics.
func (s *Service) ListMaps() (MapList, error) {
	out := MapList{Maps: []MapSummary{}, Diagnostics: []MapDiagnostic{}}
	err := s.withLibrary(func(lib *library) error {
		rev, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		root, err := lib.repo.FS(rev)
		if err != nil {
			return err
		}
		entries, err := fs.ReadDir(root, "maps")
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			name := entry.Name()
			dir := path.Join("maps", name)
			mapPath := path.Join(dir, "map.yml")
			diagnose := func(msg string) {
				out.Diagnostics = append(out.Diagnostics, MapDiagnostic{Path: mapPath, Message: msg})
			}
			if _, err := mapDir(name); err != nil {
				diagnose("folder name is not a map id")
				continue
			}
			data, ok, err := readOptional(lib, rev, mapPath)
			if err != nil {
				diagnose(err.Error())
				continue
			}
			if !ok {
				diagnose("map.yml is missing")
				continue
			}
			m, err := maps.ParseMap(data)
			if errors.Is(err, maps.ErrUnsupportedVersion) {
				diagnose(fmt.Sprintf("%v: %v", ErrMapReadOnly, err))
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
			discovered, ok, err := readOptional(lib, rev, path.Join(dir, "discovered.yml"))
			if err != nil {
				return err
			}
			d, _ := parseDiscovered(nil)
			if ok {
				parsed, err := parseDiscovered(discovered)
				if err != nil {
					out.Diagnostics = append(out.Diagnostics, MapDiagnostic{Path: path.Join(dir, "discovered.yml"), Message: err.Error()})
				}
				d = parsed
			}
			g := maps.Merge(m, d, maps.Layout{}, nil)
			out.Maps = append(out.Maps, MapSummary{ID: m.ID, Title: m.Title, Nodes: len(g.Nodes), Updated: m.Updated})
		}
		sort.Slice(out.Maps, func(i, j int) bool {
			if out.Maps[i].Updated.Equal(out.Maps[j].Updated) {
				return out.Maps[i].ID < out.Maps[j].ID
			}
			return out.Maps[i].Updated.After(out.Maps[j].Updated)
		})
		return nil
	})
	return out, err
}

// GetMap returns one map as drawn. An unsupported map is ErrMapReadOnly.
func (s *Service) GetMap(id string) (MapView, error) {
	var out MapView
	err := s.withLibrary(func(lib *library) error {
		rev, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		f, err := readMapFiles(lib, rev, id)
		if err != nil {
			return err
		}
		titles, err := mapTitles(lib, rev)
		if err != nil {
			return err
		}
		out, err = buildMapView(id, f, titles)
		return err
	})
	return out, err
}

// CreateMap commits a new map folder locally: index.md, map.yml, layout.yml and
// discovered.yml. It then refreshes discovery so the map arrives populated.
func (s *Service) CreateMap(in MapCreate) (MapView, error) {
	if strings.TrimSpace(in.Title) == "" {
		in.Title = "Untitled map"
	}
	in.Scope = normalizeScope(in.Scope)
	for attempts := 0; attempts < 5; attempts++ {
		var idBytes [16]byte
		if _, err := rand.Read(idBytes[:]); err != nil {
			return MapView{}, fmt.Errorf("api: map id: %w", err)
		}
		id := hex.EncodeToString(idBytes[:])
		dir, err := mapDir(id)
		if err != nil {
			return MapView{}, err
		}
		at := s.now().UTC()
		m := maps.MapFile{
			Version: maps.SupportedVersion,
			ID:      id,
			Title:   in.Title,
			Purpose: in.Purpose,
			Created: at,
			Updated: at,
			Scope:   in.Scope,
		}
		mapYML, err := maps.EncodeMap(m)
		if err != nil {
			return MapView{}, err
		}
		layoutYML, err := maps.EncodeLayout(maps.Layout{Version: maps.SupportedVersion, Positions: map[string]maps.Position{}})
		if err != nil {
			return MapView{}, err
		}
		discoveredYML, err := maps.EncodeDiscovered(maps.Discovered{
			Version: maps.SupportedVersion,
			Nodes:   []maps.Node{},
			Edges:   []maps.Edge{},
		})
		if err != nil {
			return MapView{}, err
		}
		index := maps.RenderIndex(m, maps.Graph{})
		err = s.libraryWrite(context.Background(), func(site fs.FS, _ func(string) string) (map[string][]byte, string, error) {
			if _, err := fs.Stat(site, dir); err == nil {
				return nil, "", ErrConflict
			} else if !errors.Is(err, fs.ErrNotExist) {
				return nil, "", err
			}
			return map[string][]byte{
				path.Join(dir, "index.md"):       index,
				path.Join(dir, "map.yml"):        mapYML,
				path.Join(dir, "layout.yml"):     layoutYML,
				path.Join(dir, "discovered.yml"): discoveredYML,
			}, "Create map", nil
		})
		if errors.Is(err, ErrConflict) {
			continue
		}
		if err != nil {
			return MapView{}, err
		}
		view, err := s.RefreshMap(id)
		if err != nil {
			// The map exists; a refresh that cannot run is reported, not fatal.
			view, err = s.GetMap(id)
			if err != nil {
				return MapView{}, err
			}
			view.Diagnostics = append(view.Diagnostics, fmt.Sprintf("refresh failed: %v", err))
		}
		return view, nil
	}
	return MapView{}, errors.New("api: could not allocate a unique map id")
}

// DeleteMap removes every file of a map in one local commit. It works on maps
// this build cannot read, because it needs only their raw bytes. Notes are not touched.
func (s *Service) DeleteMap(id, expectedRevision string) error {
	return s.withLibrary(func(lib *library) error {
		dir, err := mapDir(id)
		if err != nil {
			return err
		}
		rev, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		f, err := readMapFiles(lib, rev, id)
		if err != nil {
			return err
		}
		if mapRevision(f.mapYML, f.layoutYML) != expectedRevision {
			return ErrMapStale
		}
		root, err := lib.repo.FS(rev)
		if err != nil {
			return err
		}
		files := map[string][]byte{}
		err = fs.WalkDir(root, dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() {
				files[p] = nil
			}
			return nil
		})
		if err != nil {
			return err
		}
		_, err = lib.repo.CommitToMain(context.Background(), gitsync.Change{Base: rev, Files: files, Message: "Delete map", Author: s.libraryAuthor(lib)})
		if err != nil {
			return fmt.Errorf("api: delete map: %w", err)
		}
		return nil
	})
}
