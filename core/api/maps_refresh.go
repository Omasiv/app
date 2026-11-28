package api

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"path"
	"reflect"

	"github.com/webxsid/pressroom/core/maps"
)

// readFSOptional reads p from root. ok is false when the file does not exist.
func readFSOptional(root fs.FS, p string) (data []byte, ok bool, err error) {
	data, err = fs.ReadFile(root, p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}

// RefreshMap rebuilds a map's discovered layer from the current sites and
// Library, and regenerates its index.md. It never touches map.yml or layout.yml.
// When the rebuilt files match what is stored, nothing is written and no commit
// is made, so opening a map is cheap. Otherwise the changed files go in one
// local commit, "Refresh map". Warnings from gathering the inputs (a site that
// is gone, say) are returned in Diagnostics. A map this build cannot read is
// ErrMapReadOnly and is not written.
func (s *Service) RefreshMap(id string) (MapView, error) {
	dir, err := mapDir(id)
	if err != nil {
		return MapView{}, err
	}

	// Read the scope first. Inputs are gathered with no Library lock held,
	// because gathering takes the lock itself.
	var scope maps.Scope
	err = s.withLibrary(func(lib *library) error {
		rev, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		f, err := readMapFiles(lib, rev, id)
		if err != nil {
			return err
		}
		p, err := parseMapFiles(id, f)
		if err != nil {
			return err
		}
		scope = p.m.Scope
		return nil
	})
	if err != nil {
		return MapView{}, err
	}
	in, _, scan, warnings, err := s.mapGather(scope)
	if err != nil {
		return MapView{}, err
	}
	discoveredYML, err := maps.EncodeDiscovered(maps.Discover(scope, in))
	if err != nil {
		return MapView{}, err
	}

	var out MapView
	err = s.libraryWrite(
		context.Background(),
		func(site fs.FS, _ func(string) string) (map[string][]byte, string, error) {
			mapYML, ok, err := readFSOptional(site, path.Join(dir, "map.yml"))
			if err != nil {
				return nil, "", err
			}
			if !ok {
				return nil, "", ErrMapNotFound
			}
			layoutYML, _, err := readFSOptional(site, path.Join(dir, "layout.yml"))
			if err != nil {
				return nil, "", err
			}
			storedDiscovered, _, err := readFSOptional(site, path.Join(dir, "discovered.yml"))
			if err != nil {
				return nil, "", err
			}
			p, err := parseMapFiles(
				id,
				mapFiles{mapYML: mapYML, layoutYML: layoutYML, discoveredYML: discoveredYML},
			)
			if err != nil {
				return nil, "", err
			}
			// The map's scope changed since it was opened, so these inputs do not match it.
			if !reflect.DeepEqual(normalizeScope(p.m.Scope), normalizeScope(scope)) {
				return nil, "", ErrMapStale
			}
			titles, err := mapLiveTitles(site, p, scan)
			if err != nil {
				return nil, "", err
			}
			out = p.view(titles)
			index := maps.RenderIndex(p.m, out.Graph)

			files := map[string][]byte{}
			if !bytes.Equal(storedDiscovered, discoveredYML) {
				files[path.Join(dir, "discovered.yml")] = discoveredYML
			}
			storedIndex, _, err := readFSOptional(site, path.Join(dir, "index.md"))
			if err != nil {
				return nil, "", err
			}
			if !bytes.Equal(storedIndex, index) {
				files[path.Join(dir, "index.md")] = index
			}
			if len(files) == 0 {
				return nil, "", nil
			}
			return files, "Refresh map", nil
		},
	)
	if err != nil {
		return MapView{}, err
	}
	out.Diagnostics = append(out.Diagnostics, warnings...)
	return out, nil
}
