package maps

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"path"
	"reflect"
	"time"

	"github.com/Omasiv/app/core/repo"
)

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

// SaveLayout saves the canvas of map id (layout.yml only) in one commit. Positions merge: each incoming
// position replaces the stored one for its key, and stored positions the caller does not send are kept, so a node out of
// scope or cut by the cap keeps its place. The view is replaced. A layout that would not change makes no commit.
func SaveLayout(ctx context.Context, s Store, id, expectedRevision string, l CanvasLayout) (View, error) {
	if err := finite(l); err != nil {
		return View{}, err
	}
	f, err := readMapFiles(ctx, s, id)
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
	in, err := s.Library(ctx)
	if err != nil {
		return View{}, err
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
		return viewOfFiles(id, f, in)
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
	if err := s.Commit(changes, "Save map layout"); err != nil {
		return View{}, err
	}
	f.layoutYML = layoutYML
	return viewOfFiles(id, f, in)
}

// Refresh rebuilds the discovered layer of map id from the Library and the map's sites as they are now, and commits it only
// when it changed. A refresh that finds nothing new makes no commit. While one of the sites cannot be read, the map stays as it
// is and a diagnostic says why (ADR 0143).
func Refresh(ctx context.Context, s Store, id string) (View, error) {
	dir, err := mapDir(id)
	if err != nil {
		return View{}, err
	}
	f, err := readMapFiles(ctx, s, id)
	if err != nil {
		return View{}, err
	}
	p, err := parseFiles(id, f)
	if err != nil {
		return View{}, err
	}
	in, skipped, err := inputs(ctx, s, p.m.Scope)
	if err != nil {
		return View{}, err
	}
	if len(skipped) > 0 {
		for _, why := range skipped {
			p.diagnostics = append(p.diagnostics, why+", so this map shows what was found before.")
		}
		return p.view(in), nil
	}
	data, err := EncodeDiscovered(Discover(p.m.Scope, in))
	if err != nil {
		return View{}, err
	}
	next := f
	next.discoveredYML = data
	idx, err := indexBytes(id, next, in)
	if err != nil {
		return View{}, err
	}
	stored, err := s.Read(ctx, path.Join(dir, "index.md"))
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
		if err := s.Commit(changes, "Refresh map"); err != nil {
			return View{}, err
		}
	}
	return viewOfFiles(id, next, in)
}

// UpdateScope replaces the scope of map id and rebuilds its discovery, in one commit. expectedRevision
// must be the revision the caller read. A scope that would not change, with discovery that would not change, makes no
// commit.
func UpdateScope(ctx context.Context, s Store, id, expectedRevision string, scope Scope, now time.Time) (View, error) {
	dir, err := mapDir(id)
	if err != nil {
		return View{}, err
	}
	f, err := readMapFiles(ctx, s, id)
	if err != nil {
		return View{}, err
	}
	if revisionOf(f.mapYML, f.layoutYML) != expectedRevision {
		return View{}, ErrStale
	}
	if _, err := parseFiles(id, f); err != nil {
		return View{}, err
	}
	scope = normalizeScope(scope)
	mapYML, err := PatchMap(f.mapYML, MapEdit{Scope: &scope}, now)
	if err != nil {
		return View{}, err
	}
	in, skipped, err := inputs(ctx, s, scope)
	if err != nil {
		return View{}, err
	}
	if len(skipped) > 0 {
		return View{}, skippedError{skipped}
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
	idx, err := indexBytes(id, next, in)
	if err != nil {
		return View{}, err
	}
	stored, err := s.Read(ctx, path.Join(dir, "index.md"))
	if err != nil {
		return View{}, err
	}
	if !bytes.Equal(idx, stored) {
		changes = append(changes, repo.Change{Path: path.Join(dir, "index.md"), Content: idx})
	}
	if len(changes) > 0 {
		if err := s.Commit(changes, "Update map scope"); err != nil {
			return View{}, err
		}
	}
	return viewOfFiles(id, next, in)
}
