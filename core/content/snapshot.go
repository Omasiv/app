package content

import (
	"context"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
	"github.com/go-git/go-git/v5/plumbing"
)

// Snapshot is the site as the editor sees it: the publish branch as of the last sync (Main, at revision
// Rev), and every draft. Reads and edits take one snapshot, so the conflict checks compare with the same
// state the entry was listed from.
type Snapshot struct {
	Main   fs.FS
	Rev    string
	Drafts []site.View
	// fetch makes files of Main readable (see Ensure); nil for a snapshot built in memory.
	fetch func(paths ...string) error
}

// Current reads the site as this device sees it. It needs no network. ctx also governs the reads a snapshot makes
// later, so it must live as long as the snapshot does.
func Current(ctx context.Context, s *site.Site) (Snapshot, error) {
	rev, main, err := s.Published()
	if err != nil {
		return Snapshot{}, err
	}
	// The config and settings are read on every snapshot, so they are fetched here, not on first use.
	if err := s.Fetch(ctx, rev, schema.ConfigPaths()...); err != nil {
		return Snapshot{}, err
	}
	drafts, err := s.Drafts()
	if err != nil {
		return Snapshot{}, err
	}
	return Snapshot{
		Main: main, Rev: rev.String(), Drafts: drafts,
		fetch: func(paths ...string) error {
			return s.Fetch(ctx, rev, paths...)
		},
	}, nil
}

// Local is Current without the network, for a read that must not start a download: a file that is not on this device fails
// to open with repo.ErrBlobNotLocal.
func Local(s *site.Site) (Snapshot, error) {
	rev, main, err := s.Published()
	if err != nil {
		return Snapshot{}, err
	}
	drafts, err := s.Drafts()
	if err != nil {
		return Snapshot{}, err
	}
	return Snapshot{Main: main, Rev: rev.String(), Drafts: drafts}, nil
}

// Refresh is Current for a caller that writes many times: only what has changed since the snapshot is read.
func (s Snapshot) Refresh(ctx context.Context, st *site.Site) (Snapshot, error) {
	rev, _, err := st.Published()
	if err != nil {
		return Snapshot{}, err
	}
	if rev.String() != s.Rev {
		return Current(ctx, st)
	}
	s.Drafts, err = st.DraftsAfter(s.Drafts)
	return s, err
}

// Ensure makes files of the publish branch readable before they are read. A blob-free clone lists every
// file but holds the contents of only the ones fetched, so a read of an entry fetches it first. Listing does
// not fetch: it reads names, and titles from the entries that are already local.
func (s Snapshot) Ensure(paths ...string) error {
	if s.fetch == nil {
		return nil
	}
	return s.fetch(paths...)
}

// Store is where edits go: a site's drafts, and the files at any revision it holds. *site.Site is one.
type Store interface {
	Save(name string, changes []repo.Change, author repo.Signature) (plumbing.Hash, error)
	Revision(rev string) (fs.FS, error)
}

// Conflict kinds, for the shell to say what to do.
const (
	// ConflictStale: the draft or the entry changed since the editor opened it; reload it.
	ConflictStale = "stale"
	// ConflictPath: the entry changed on the publish branch since it was opened.
	ConflictPath = "path"
	// ConflictHasDraft: a draft already changes the entry; publish or discard it first.
	ConflictHasDraft = "hasDraft"
	// ConflictPending: a draft deletes or moves the entry, so it cannot be edited here.
	ConflictPending = "pending"
)

// ConflictError is an edit that cannot go in as it is. Kind says why; Path is the entry.
type ConflictError struct {
	Kind string
	Path string
	Msg  string
}

func (e *ConflictError) Error() string { return e.Msg }

// Touched reports whether a draft changes p.
func (s Snapshot) Touched(p string) bool {
	_, has := s.owner(p)
	return has
}

// owner returns the draft that changes p, if one does.
func (s Snapshot) owner(p string) (site.View, bool) {
	for _, d := range s.Drafts {
		for _, t := range d.Touched {
			if t == p {
				return d, true
			}
		}
	}
	return site.View{}, false
}

// deletedIn reports whether draft d deletes p: it touches p, and the file is not in the draft.
func deletedIn(d site.View, p string) bool {
	_, err := fs.Stat(d.FS, p)
	return err != nil
}

// uniqueDraftName is name, or name with "-2", "-3"... when a draft already has it.
func uniqueDraftName(name string, drafts []site.View) string {
	taken := map[string]bool{}
	for _, d := range drafts {
		taken[d.Name] = true
	}
	out := name
	for n := 2; taken[out]; n++ {
		out = fmt.Sprintf("%s-%d", name, n)
	}
	return out
}

// draftName is the draft's name for an entry: "<collection>/<slug>", with the names made URL-safe.
func draftName(collection, slug string) string {
	return slugify(collection) + "/" + slug
}

// mdxRefused says whether a file is an MDX file, which the app shows but does not edit.
func mdxRefused(p string) bool { return strings.EqualFold(path.Ext(p), ".mdx") }

// *site.Site is the store edits go to.
var _ Store = (*site.Site)(nil)

// AsPublished is the site as draft name will publish it: Main is the draft's files, and the other drafts stay. Files
// the draft did not change are fetched from the publish branch's revision when read (ADR 0199). ok is false when there
// is no such draft.
func (s Snapshot) AsPublished(name string) (Snapshot, bool) {
	for i, d := range s.Drafts {
		if d.Name != name {
			continue
		}
		others := append(append([]site.View{}, s.Drafts[:i]...), s.Drafts[i+1:]...)
		return Snapshot{Main: d.FS, Rev: s.Rev, Drafts: others, fetch: s.fetch}, true
	}
	return Snapshot{}, false
}
