package maps

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"path"
	"reflect"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
	"github.com/go-git/go-git/v5/plumbing"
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
