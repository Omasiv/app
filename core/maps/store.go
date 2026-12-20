package maps

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/Omasiv/app/core/repo"
)

// List returns the readable maps, newest first (then by id), with the node count each draws, and a diagnostic for each
// folder it cannot read. A folder that is not a map id, has no map.yml, has an unsupported version, or whose map.yml names
// another id is a diagnostic.
func List(ctx context.Context, s Store) (Listing, error) {
	out := Listing{Maps: []Summary{}, Diagnostics: []Diagnostic{}}
	root, err := s.Root()
	if err != nil {
		return out, err
	}
	entries, err := fs.ReadDir(root, "maps")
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
		f, err := readMapFiles(ctx, s, name)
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
func Get(ctx context.Context, s Store, id string) (View, error) {
	f, err := readMapFiles(ctx, s, id)
	if err != nil {
		return View{}, err
	}
	p, err := parseFiles(id, f)
	if err != nil {
		return View{}, err
	}
	in, err := s.Library(ctx)
	if err != nil {
		return View{}, err
	}
	return p.view(in), nil
}

// Create writes a new map in one commit: map.yml, an empty layout.yml, and the first discovered.yml built
// from the Library as it is now. The id is random, and an id already in use is ErrExists.
func Create(ctx context.Context, s Store, next NewMap, now time.Time) (View, error) {
	if strings.TrimSpace(next.Title) == "" {
		next.Title = "Untitled map"
	}
	scope := normalizeScope(next.Scope)
	var idBytes [16]byte
	if _, err := rand.Read(idBytes[:]); err != nil {
		return View{}, fmt.Errorf("maps: id: %w", err)
	}
	id := hex.EncodeToString(idBytes[:])
	dir, err := mapDir(id)
	if err != nil {
		return View{}, err
	}
	if old, err := s.Read(ctx, path.Join(dir, "map.yml")); err != nil {
		return View{}, err
	} else if old != nil {
		return View{}, ErrExists
	}
	in, skipped, err := inputs(ctx, s, scope)
	if err != nil {
		return View{}, err
	}
	if len(skipped) > 0 {
		return View{}, skippedError{skipped}
	}
	at := now.UTC()
	m := MapFile{
		Version: SupportedVersion,
		ID:      id,
		Title:   next.Title,
		Purpose: next.Purpose,
		Created: at,
		Updated: at,
		Scope:   scope,
	}
	f, err := encodeLayers(m, Layout{Version: SupportedVersion, Positions: map[string]Position{}}, scope, in)
	if err != nil {
		return View{}, err
	}
	idx, err := indexBytes(id, f, in)
	if err != nil {
		return View{}, err
	}
	changes := []repo.Change{
		{Path: path.Join(dir, "map.yml"), Content: f.mapYML},
		{Path: path.Join(dir, "layout.yml"), Content: f.layoutYML},
		{Path: path.Join(dir, "discovered.yml"), Content: f.discoveredYML},
		{Path: path.Join(dir, "index.md"), Content: idx},
	}
	if err := s.Commit(changes, "Create map "+next.Title); err != nil {
		return View{}, err
	}
	return viewOfFiles(id, f, in)
}

// Delete removes every file of a map in one commit. expectedRevision must be the revision the caller
// read; a different one is ErrStale and nothing is removed. Only the raw bytes are needed, so a map this build cannot
// read can still be deleted. Notes and saved items are not touched.
func Delete(ctx context.Context, s Store, id, expectedRevision string) error {
	dir, err := mapDir(id)
	if err != nil {
		return err
	}
	f, err := readMapFiles(ctx, s, id)
	if err != nil {
		return err
	}
	if revisionOf(f.mapYML, f.layoutYML) != expectedRevision {
		return ErrStale
	}
	var changes []repo.Change
	root, err := s.Root()
	if err != nil {
		return err
	}
	err = fs.WalkDir(root, dir, func(p string, d fs.DirEntry, err error) error {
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
	return s.Commit(changes, "Delete map "+id)
}
