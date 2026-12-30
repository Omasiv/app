package content

import (
	"errors"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/Omasiv/app/core/site"
)

// AsPublished is the site as draft name will publish it: the paths the draft changes are the draft's, and every other file is
// the publish branch's as of the last sync, also one that came after the draft was begun. The other drafts stay. A path that
// changed on both sides is the draft's (ADR 0199). ok is false when there is no such draft.
func (s Snapshot) AsPublished(name string) (Snapshot, bool) {
	for i, d := range s.Drafts {
		if d.Name != name {
			continue
		}
		others := append(append([]site.View{}, s.Drafts[:i]...), s.Drafts[i+1:]...)
		return Snapshot{Main: newDraftOverMain(s.Main, d), Rev: s.Rev, Drafts: others, fetch: s.fetch}, true
	}
	return Snapshot{}, false
}

// draftOverMain is the publish branch's files with a draft's changes on top.
type draftOverMain struct {
	main, draft fs.FS
	// touched are the paths the draft changes; parents are the folders they are in.
	touched, parents map[string]bool
}

func newDraftOverMain(main fs.FS, d site.View) draftOverMain {
	f := draftOverMain{main: main, draft: d.FS, touched: map[string]bool{}, parents: map[string]bool{}}
	for _, p := range d.Touched {
		f.touched[p] = true
		for dir := path.Dir(p); !f.parents[dir]; dir = path.Dir(dir) {
			f.parents[dir] = true
			if dir == "." {
				break
			}
		}
	}
	return f
}

// read calls fn with the side that has name: the draft for a path it changes, and for a folder that only the draft has.
func read[T any](f draftOverMain, name string, fn func(fs.FS, string) (T, error)) (T, error) {
	if f.touched[name] {
		return fn(f.draft, name)
	}
	out, err := fn(f.main, name)
	if errors.Is(err, fs.ErrNotExist) && f.parents[name] {
		return fn(f.draft, name)
	}
	return out, err
}

func (f draftOverMain) Open(name string) (fs.File, error) { return read(f, name, fs.FS.Open) }

func (f draftOverMain) Stat(name string) (fs.FileInfo, error) { return read(f, name, fs.Stat) }

func (f draftOverMain) ReadDir(name string) ([]fs.DirEntry, error) {
	main, err := fs.ReadDir(f.main, name)
	if !f.parents[name] {
		return main, err
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	have := map[string]bool{}
	var out []fs.DirEntry
	for _, e := range main {
		if !f.touched[path.Join(name, e.Name())] {
			have[e.Name()] = true
			out = append(out, e)
		}
	}
	// A draft that only deletes can leave a folder that it does not have itself.
	draft, derr := fs.ReadDir(f.draft, name)
	if derr != nil && (err != nil || !errors.Is(derr, fs.ErrNotExist)) {
		return nil, derr
	}
	for _, e := range draft {
		p := path.Join(name, e.Name())
		if !have[e.Name()] && (f.touched[p] || f.parents[p]) {
			out = append(out, e)
		}
	}
	slices.SortFunc(out, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	return out, nil
}
