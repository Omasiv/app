package site

import (
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/go-git/go-git/v5/plumbing"
)

// View is one draft as this device sees it: its tip, the publish commit it started from, the paths it
// changes, when it was last saved, and its files. The files are read from the object database; a file
// the partial clone left out fails to open until it is fetched.
type View struct {
	Name    string
	Tip     plumbing.Hash
	Base    plumbing.Hash
	Touched []string // sorted, unique, slash-separated
	When    time.Time
	FS      fs.FS
}

// Draft returns draft name as this device sees it. ok is false when there is no such draft.
func (s *Site) Draft(name string) (v View, ok bool, err error) {
	if err := checkName(name); err != nil {
		return View{}, false, err
	}
	tip, err := s.draftTip(name)
	if errors.Is(err, ErrNoDraft) {
		return View{}, false, nil
	}
	if err != nil {
		return View{}, false, err
	}
	msg, err := s.r.Message(tip.String())
	if err != nil {
		return View{}, false, err
	}
	meta, err := parseDraftMessage(msg)
	if err != nil {
		return View{}, false, fmt.Errorf("site: draft %s: %w", name, err)
	}
	when, err := s.r.CommitTime(tip.String())
	if err != nil {
		return View{}, false, err
	}
	files, err := s.r.FS(tip.String())
	if err != nil {
		return View{}, false, err
	}
	return View{
		Name: name, Tip: tip, Base: meta.Base, Touched: meta.Touched, When: when, FS: files,
	}, true, nil
}

// Drafts returns every draft this device sees, local or on origin, sorted by name.
func (s *Site) Drafts() ([]View, error) { return s.DraftsAfter(nil) }

// DraftsAfter is Drafts for a caller that read them before: a draft whose tip has not moved is not read again.
func (s *Site) DraftsAfter(before []View) ([]View, error) {
	known := make(map[string]View, len(before))
	for _, v := range before {
		known[v.Name] = v
	}
	infos, err := s.ListDrafts()
	if err != nil {
		return nil, err
	}
	out := make([]View, 0, len(infos))
	for _, d := range infos {
		if v, ok := known[d.Name]; ok && v.Tip == d.tip {
			out = append(out, v)
			continue
		}
		v, ok, err := s.Draft(d.Name)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, v)
		}
	}
	return out, nil
}

// Published returns the publish branch as of the last sync: its revision and its files. It needs no
// network.
func (s *Site) Published() (plumbing.Hash, fs.FS, error) {
	host, has, err := s.trackingTip(s.publishTrackingRef())
	if err != nil {
		return plumbing.ZeroHash, nil, err
	}
	if !has {
		return plumbing.ZeroHash, nil, ErrNoPublishBranch
	}
	files, err := s.r.FS(host.String())
	if err != nil {
		return plumbing.ZeroHash, nil, err
	}
	return host, files, nil
}

// Revision returns the files at rev, a revision this device holds.
func (s *Site) Revision(rev string) (fs.FS, error) { return s.r.FS(rev) }
