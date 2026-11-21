package api

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/webxsid/pressroom/core/atproto"
	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// Deleting, moving and copying entries (ADR 0020). Delete and move are
// drafts, published and discarded like edits; they never touch the publish
// branch directly. An entry that is a page bundle ({slug}/index.md) takes
// its whole folder with it.

// MoveEntry is where an entry goes: another slug, collection or both.
type MoveEntry struct {
	Collection string `json:"collection"` // "" = the same collection
	Slug       string `json:"slug"`
}

// entryFiles lists the files that make up the entry at p: just p, or the
// whole folder of a page bundle.
func entryFiles(c schema.Collection, site fs.FS, p string) (dir string, files []string, err error) {
	base := path.Base(p)
	d := path.Dir(p)
	col := strings.TrimSuffix(collectionDir(c), "/")
	if col == "" {
		col = "."
	}
	// A bundle is <collection>/<slug>/index.*: its folder sits right in the
	// collection's, never the collection (or the site) itself.
	if !strings.HasPrefix(base, "index.") || d == col || path.Dir(d) != col {
		return "", []string{p}, nil
	}
	err = fs.WalkDir(site, d, func(f string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !e.IsDir() {
			files = append(files, f)
		}
		return nil
	})
	return d, files, err
}

// claimFree refuses when a draft already changes one of the paths: publish
// or discard that draft first.
func claimFree(drafts []draftView, paths []string) error {
	for _, p := range paths {
		if d, ok := draftFor(drafts, p); ok {
			return &ConflictError{
				Kind: ConflictHasDraft,
				Path: p,
				Msg:  p + " has a draft (" + d.info.Name + "); publish or discard it first",
			}
		}
	}
	return nil
}

// openOnMain checks the entry is on the publish branch as the editor saw it.
func openOnMain(repo *gitsync.Repo, site fs.FS, mainRev, opened, p string) ([]byte, error) {
	src, err := fs.ReadFile(site, p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("entry %s: %w", p, ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	if opened != "" && opened != mainRev {
		if err := samePath(repo, opened, mainRev, p); err != nil {
			return nil, err
		}
	}
	return src, nil
}

func (s *Service) siteAccount(siteID string) (*Account, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	site, ok := s.sites[siteID]
	if !ok {
		return nil, false
	}
	if a, found := s.accounts[site.AccountID]; found {
		return &a, true
	}
	return nil, true
}

// DeleteEntry starts a draft that deletes the entry (and a bundle's folder).
// base is Entry.Base as opened. Publishing the draft deletes the files; if
// the entry has an atproto document, the record is deleted then too.
func (s *Service) DeleteEntry(
	ctx context.Context,
	siteID string,
	ref EntryRef,
	base string,
) (DraftRef, error) {
	acc, ok := s.siteAccount(siteID)
	if !ok {
		return DraftRef{}, ErrNotFound
	}
	var out DraftRef
	err := s.withSiteRepo(
		siteID,
		"delete entry",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			c, err := findCollection(site, ref.Collection)
			if err != nil {
				return err
			}
			p, err := checkEntryPath(c, ref.Path)
			if err != nil {
				return err
			}
			if _, err := openOnMain(repo, site, mainRev, base, p); err != nil {
				return err
			}
			_, files, err := entryFiles(c, site, p)
			if err != nil {
				return err
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			if err := claimFree(drafts, files); err != nil {
				return err
			}
			change := map[string][]byte{}
			for _, f := range files {
				change[f] = nil
			}
			name := uniqueDraftName(draftName(c.Name, entrySlug(p)), drafts)
			rev, err := repo.SaveDraft(
				ctx,
				name,
				gitsync.Change{
					From:    mainRev,
					Files:   change,
					Message: "Delete " + p,
					Author:  commitAuthor(acc, s.now()),
				},
			)
			if errors.Is(err, gitsync.ErrConflict) {
				return conflictErr(err, p)
			}
			if err != nil {
				return authErr(err)
			}
			out = DraftRef{Name: name, Rev: rev, Entry: EntryRef{Collection: c.Name, Path: p}}
			return nil
		},
	)
	return out, err
}

// RenameEntry starts a draft that moves the entry to a new slug and/or
// collection. The file is moved byte for byte (a bundle's whole folder);
// the returned draft's entry is the new path. Publishing it is the move.
func (s *Service) RenameEntry(
	ctx context.Context,
	siteID string,
	ref EntryRef,
	base string,
	to MoveEntry,
) (DraftRef, error) {
	return s.copyEntry(ctx, siteID, ref, base, to, true)
}

// DuplicateEntry starts a draft with a copy of the entry under a new slug,
// in the same collection. The copy drops the links to the original's atproto
// document and posts, so it becomes a document of its own, and posts of its own, when published.
func (s *Service) DuplicateEntry(
	ctx context.Context,
	siteID string,
	ref EntryRef,
	slug string,
) (DraftRef, error) {
	return s.copyEntry(ctx, siteID, ref, "", MoveEntry{Slug: slug}, false)
}

func (s *Service) copyEntry(
	ctx context.Context,
	siteID string,
	ref EntryRef,
	base string,
	to MoveEntry,
	move bool,
) (DraftRef, error) {
	acc, ok := s.siteAccount(siteID)
	if !ok {
		return DraftRef{}, ErrNotFound
	}
	if strings.TrimSpace(to.Slug) == "" {
		return DraftRef{}, errors.New("the new slug is empty")
	}
	if strings.HasPrefix(path.Base(ref.Path), "_index.") {
		return DraftRef{}, errors.New(
			"a section's _index page moves with its section's folder: move that folder outside the app",
		)
	}
	var out DraftRef
	doing := "duplicate entry"
	if move {
		doing = "move entry"
	}
	err := s.withSiteRepo(
		siteID,
		doing,
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			from, err := findCollection(site, ref.Collection)
			if err != nil {
				return err
			}
			into := from
			if to.Collection != "" && to.Collection != from.Name {
				if into, err = findCollection(site, to.Collection); err != nil {
					return err
				}
			}
			p, err := checkEntryPath(from, ref.Path)
			if err != nil {
				return err
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			// A copy may start from the entry's draft; a move only from the publish branch.
			src, srcFS := []byte(nil), site
			if !move {
				if d, ok := draftFor(drafts, p); ok {
					srcFS = d.fs
				}
				if src, err = fs.ReadFile(srcFS, p); err != nil {
					return fmt.Errorf("entry %s: %w", p, ErrNotFound)
				}
			} else if src, err = openOnMain(repo, site, mainRev, base, p); err != nil {
				return err
			}
			if strings.EqualFold(path.Ext(p), ".mdx") && !move {
				return ErrReadOnly
			}
			dir, files, err := entryFiles(from, srcFS, p)
			if err != nil {
				return err
			}
			if move {
				if err := claimFree(drafts, files); err != nil {
					return err
				}
			}
			doc, err := frontmatter.Parse(src)
			if err != nil {
				return err
			}
			var np, name string
			if dir == "" {
				if np, name, err = s.newEntryPath(into, to.Slug, doc.Fields(), site, drafts); err != nil {
					return err
				}
			} else {
				// A page bundle stays a folder: <collection>/<slug>/index.md.
				slug := slugify(to.Slug)
				if np, err = checkEntryPath(into, collectionDir(into)+slug+"/"+path.Base(p)); err != nil {
					return err
				}
				if _, err := fs.Stat(site, path.Dir(np)); err == nil {
					return fmt.Errorf("%w: %s", ErrExists, path.Dir(np))
				}
				if _, ok := draftFor(drafts, np); ok {
					return fmt.Errorf("%w: %s (in a draft)", ErrExists, np)
				}
				name = uniqueDraftName(draftName(into.Name, slug), drafts)
			}
			if np == p {
				return errors.New("the entry is already there")
			}
			change := map[string][]byte{}
			for _, f := range files {
				b, err := fs.ReadFile(srcFS, f)
				if err != nil {
					return err
				}
				target := np
				if dir != "" {
					target = path.Join(path.Dir(np), strings.TrimPrefix(f, dir+"/"))
				}
				if f == p && !move {
					if b, err = withoutLinks(site, b); err != nil {
						return err
					}
				}
				change[target] = b
				if move {
					change[f] = nil
				}
			}
			verb := "Copy "
			if move {
				verb = "Move "
			}
			rev, err := repo.SaveDraft(
				ctx,
				name,
				gitsync.Change{
					From:    mainRev,
					Files:   change,
					Message: verb + p + " to " + np,
					Author:  commitAuthor(acc, s.now()),
				},
			)
			if errors.Is(err, gitsync.ErrConflict) {
				return conflictErr(err, p)
			}
			if err != nil {
				return authErr(err)
			}
			out = DraftRef{Name: name, Rev: rev, Entry: EntryRef{Collection: into.Name, Path: np}}
			return nil
		},
	)
	return out, err
}

// withoutLinks drops the keys that link an entry to what was made from it (its atproto
// document and its Bluesky and fediverse posts) from a copied entry, changing no other line.
// The copy is a new entry: it gets its own document and its own posts.
func withoutLinks(site fs.FS, b []byte) ([]byte, error) {
	sc, err := schema.Load(site)
	if err != nil {
		return b, nil
	}
	var keys []string
	if sc.Atproto != nil && sc.Atproto.Key != "" {
		keys = append(keys, sc.Atproto.Key)
	}
	if sc.Bluesky != nil && sc.Bluesky.Key != "" {
		keys = append(keys, sc.Bluesky.Key)
	}
	if sc.Fediverse != nil && sc.Fediverse.Key != "" {
		keys = append(keys, sc.Fediverse.Key)
	}
	if len(keys) == 0 {
		return b, nil
	}
	doc, err := frontmatter.Parse(b)
	if err != nil {
		return nil, err
	}
	changed := false
	for _, k := range keys {
		if _, ok := doc.Fields()[k]; !ok {
			continue
		}
		if err := doc.Delete(k); err != nil {
			return nil, err
		}
		changed = true
	}
	if !changed {
		return b, nil
	}
	return doc.Bytes(), nil
}

// removedRecords lists the atproto records of entries the draft deletes.
// A record whose URI the draft still has (a moved entry) is kept.
func removedRecords(repo *gitsync.Repo, site fs.FS, d DraftRef) []string {
	sc, err := schema.Load(site)
	if err != nil || sc.Atproto == nil {
		return nil
	}
	infos, err := repo.ListDrafts()
	if err != nil {
		return nil
	}
	var touched []string
	for _, in := range infos {
		if in.Name == d.Name {
			touched = in.Touched
		}
	}
	link := func(b []byte) string {
		doc, err := frontmatter.Parse(b)
		if err != nil {
			return ""
		}
		return readLink(doc.Fields(), sc.Atproto.Key).URI
	}
	removed, kept := []string{}, map[string]bool{}
	for _, p := range touched {
		after, err := repo.ReadFile(d.Rev, p)
		if err == nil {
			if u := link(after); u != "" {
				kept[u] = true
			}
			continue
		}
		if before, err := fs.ReadFile(site, p); err == nil {
			if u := link(before); u != "" {
				removed = append(removed, u)
			}
		}
	}
	var out []string
	for _, u := range removed {
		if !kept[u] {
			out = append(out, u)
		}
	}
	return out
}

// deleteDocument deletes a deleted entry's record. Failure is a pending
// outcome: the entry is already gone from the site.
func (s *Service) deleteDocument(ctx context.Context, uri string) *AtprotoOutcome {
	out := &AtprotoOutcome{URI: uri}
	did, coll, rkey, err := atproto.ParseRecordURI(uri)
	if err != nil || coll != collDocument {
		out.State, out.Detail = AtprotoPending, "the entry's record address is not a document"
		return out
	}
	sess, xc, err := s.atprotoSession(ctx, did)
	if err != nil {
		out.State, out.Detail = AtprotoSignedOut, "the entry was deleted, but its atproto document wasn't: "+err.Error()
		return out
	}
	if err := xc.DeleteRecord(ctx, sess, collDocument, rkey); err != nil {
		out.State, out.Detail = AtprotoPending, "the entry was deleted, but its atproto document wasn't: "+err.Error()
		return out
	}
	out.State = AtprotoDeleted
	return out
}
