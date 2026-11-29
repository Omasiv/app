package api

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// ConflictKind says why a write was refused with ErrConflict.
type ConflictKind string

const (
	// ConflictStale: the draft moved, appeared or vanished since the entry was opened. Reload.
	ConflictStale ConflictKind = "stale"
	// ConflictPath: the publish branch changed the entry's file. Choose a version.
	ConflictPath ConflictKind = "path"
	// ConflictHasDraft: a direct save to an entry that has a draft.
	ConflictHasDraft ConflictKind = "has-draft"
	// ConflictHeld: a change waiting to be pushed (ADR 0062) clashes with the
	// host; settle it in Push changes (ResolveHeld), then try again.
	ConflictHeld ConflictKind = "held"
)

// ConflictError is ErrConflict with its kind. Its message ends with a tag
// "[conflict:<kind>:<path>]" so the kind survives the trip to the interface,
// which only sees error text (ui/bridge conflictOf reads it).
type ConflictError struct {
	Kind ConflictKind
	Path string
	Msg  string
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("%s [conflict:%s:%s]", e.Msg, e.Kind, e.Path)
}

func (e *ConflictError) Unwrap() error { return ErrConflict }

// conflictErr turns a gitsync conflict into ours; other errors pass through authErr.
func conflictErr(err error, p string) error {
	var ce *gitsync.ConflictError
	if !errors.As(err, &ce) {
		return authErr(err)
	}
	switch ce.Kind {
	case gitsync.ConflictHeld:
		return &ConflictError{
			Kind: ConflictHeld,
			Path: ce.Path,
			Msg:  ce.Path + " also changed on the host; settle it in Push changes first",
		}
	case gitsync.ConflictPath:
		return &ConflictError{
			Kind: ConflictPath,
			Path: ce.Path,
			Msg:  ce.Path + " changed on the publish branch",
		}
	default:
		return &ConflictError{
			Kind: ConflictStale,
			Path: p,
			Msg:  strings.TrimPrefix(ce.Msg, "gitsync: ") + "; reload it",
		}
	}
}

// PublishResult is what Publish did.
type PublishResult struct {
	MainRev string   `json:"mainRev"` // the publish branch after publishing
	Entry   EntryRef `json:"entry"`
	// Atproto is what happened to the entry's document record; nil when
	// the entry does not publish to atproto.
	Atproto *AtprotoOutcome `json:"atproto,omitempty"`
	// Crosspost is what happened to each destination the entry goes to
	// automatically (ADR 0056); a failure here never fails the publish.
	Crosspost []CrossOutcome `json:"crosspost,omitempty"`
	// Queued: there was no connection, so nothing was published yet. The
	// request is kept and the next sync carries it out (ADR 0032); MainRev is
	// empty.
	Queued bool `json:"queued,omitempty"`
	// PushedHeld is how many waiting changes (ADR 0062) went out in the same push.
	PushedHeld int `json:"pushedHeld,omitempty"`
}

// DirectResult is what SaveDirect did.
type DirectResult struct {
	MainRev string `json:"mainRev"` // the publish branch after the save: the entry's new base
	Changed bool   `json:"changed"` // false: nothing differed, no commit was made
	// Atproto: the entry's document record was rewritten (it has one).
	Atproto *AtprotoOutcome `json:"atproto,omitempty"`
}

// siteAuthor is who a write on siteID is recorded as.
func (s *Service) siteAuthor(siteID string) (gitsync.Author, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	site, ok := s.sites[siteID]
	var acc *Account
	if a, found := s.accounts[site.AccountID]; found {
		acc = &a
	} else {
		acc = localAuthorAccount(site)
	}
	return commitAuthor(acc, s.now()), ok
}

// Publish squashes the draft onto the publish branch and deletes it. With no
// connection it is not an error: the request is kept and carried out by the
// next Sync, and the result is Queued (ADR 0032). d.Rev is
// the draft tip the user saw: if the draft moved since, it is a stale
// ConflictError; if the publish branch changed a file the draft changes, a
// path ConflictError naming it. Either way nothing changes.
//
// If the site publishes the entry to atproto, its record URI is written into
// the draft first, then the record after the push (ADR 0016); a failed
// record write is a pending outcome, not an error.
func (s *Service) Publish(
	ctx context.Context,
	siteID string,
	d DraftRef,
	opts PublishOptions,
) (PublishResult, error) {
	res, err := s.publishAndCross(ctx, siteID, d, opts)
	switch {
	case err == nil:
		s.dropRequest(siteID, d.Name) // an old request for this draft is settled
		return res, nil
	case errors.Is(err, ErrOffline):
		if qerr := s.queuePublish(siteID, d, opts); qerr != nil {
			return PublishResult{}, qerr
		}
		return PublishResult{Entry: d.Entry, Queued: true}, nil
	}
	return res, err
}

// publishNow is Publish that goes to the network and fails when it cannot.
func (s *Service) publishNow(
	ctx context.Context,
	siteID string,
	d DraftRef,
	opts PublishOptions,
) (PublishResult, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return PublishResult{}, ErrNotFound
	}
	var out PublishResult
	files := 0
	err := s.withSiteRepo(siteID, "publish", func(repo *gitsync.Repo, _ string, site fs.FS) error {
		if drafts, err := repo.ListDrafts(); err == nil {
			for _, draft := range drafts {
				if draft.Name == d.Name {
					files = len(draft.Touched)
					break
				}
			}
		}
		var plan *docPlan
		var err error
		// A local site writes a document only when asked; the entry is left as it is.
		if _, local := s.localSiteOf(siteID); !local || opts.Atproto != nil {
			plan, err = planForDraft(repo, site, d, opts.Atproto, s.now(), &s.tids)
		}
		if err != nil {
			return err
		}
		var override map[string][]byte
		if plan != nil && plan.changed {
			override = map[string][]byte{plan.path: plan.data}
		}
		gone := removedRecords(repo, site, d)
		msg := strings.TrimSpace(opts.Message)
		if msg == "" {
			touched := 1
			if drafts, err := draftViews(repo); err == nil {
				for _, dv := range drafts {
					if dv.info.Name == d.Name {
						touched = len(dv.info.Touched)
					}
				}
			}
			msg = defaultPublishMessage(d.Entry.Path, touched)
		}
		rev, info, err := repo.PublishWithExtra(
			ctx,
			d.Name,
			d.Rev,
			msg,
			author,
			override,
			markerFiles(site),
			opts.heldUpto,
		)
		if err != nil {
			return draftErr(err, d)
		}
		out = PublishResult{MainRev: rev, Entry: d.Entry, PushedHeld: info.PushedHeld}
		if plan.willPut() {
			out.Atproto = s.putDocument(ctx, plan)
		}
		for _, uri := range gone {
			out.Atproto = s.deleteDocument(ctx, uri)
		}
		return nil
	})
	if err == nil {
		s.observeSiteCopyDraft(siteID, d.Name, "published")
		s.recordActivity(siteID, "publish", &d.Entry, d.Name, files)
	}
	return out, err
}

// DiscardDraft deletes the draft, if it is still at d.Rev.
func (s *Service) DiscardDraft(ctx context.Context, siteID string, d DraftRef) error {
	if _, ok := s.siteAuthor(siteID); !ok {
		return ErrNotFound
	}
	files := 0
	err := s.withSiteRepo(
		siteID,
		"discard draft",
		func(repo *gitsync.Repo, _ string, _ fs.FS) error {
			if drafts, err := repo.ListDrafts(); err == nil {
				for _, draft := range drafts {
					if draft.Name == d.Name {
						files = len(draft.Touched)
						break
					}
				}
			}
			return draftErrFor(repo.DiscardDraft(ctx, d.Name, d.Rev), d, false)
		},
	)
	if err == nil {
		s.observeSiteCopyDraft(siteID, d.Name, "deleted")
		s.recordActivity(siteID, "discard", &d.Entry, d.Name, files)
	}
	return err
}

// RestartDraft resolves a path conflict by keeping the draft's version: the
// draft starts again from the current publish branch with its files as they
// are at d.Rev. seenMain is the Base of the published version the user was
// shown (GetPublished); if the file moved again since, it is a path conflict:
// show the versions again. Publish the returned draft to finish.
func (s *Service) RestartDraft(
	ctx context.Context,
	siteID string,
	d DraftRef,
	seenMain string,
) (DraftRef, error) {
	if strings.HasPrefix(d.Name, taxonomyDraftPrefix) {
		return DraftRef{}, fmt.Errorf(
			"taxonomy draft changed on the published branch; discard it and run the term edit again",
		)
	}
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return DraftRef{}, ErrNotFound
	}
	out := d
	err := s.withSiteRepo(
		siteID,
		"restart draft",
		func(repo *gitsync.Repo, _ string, _ fs.FS) error {
			rev, err := repo.RestartDraft(
				ctx,
				d.Name,
				d.Rev,
				seenMain,
				"Keep draft of "+d.Entry.Path,
				author,
			)
			if err != nil {
				return draftErr(err, d)
			}
			out.Rev = rev
			return nil
		},
	)
	return out, err
}

// draftErr maps gitsync errors for a draft action. For Publish and Restart a
// vanished draft (published or discarded elsewhere) is a stale conflict:
// reload. Discard keeps not found.
func draftErr(err error, d DraftRef) error {
	return draftErrFor(err, d, true)
}

func draftErrFor(err error, d DraftRef, vanishedIsStale bool) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, gitsync.ErrNotFound) && vanishedIsStale:
		return &ConflictError{
			Kind: ConflictStale,
			Path: d.Entry.Path,
			Msg:  "draft " + d.Name + " was published or discarded elsewhere; reload it",
		}
	case errors.Is(err, gitsync.ErrNotFound):
		return fmt.Errorf("draft %s: %w", d.Name, ErrNotFound)
	case errors.Is(err, gitsync.ErrConflict):
		return conflictErr(err, d.Entry.Path)
	}
	return authErr(err)
}

// SaveDirect writes an edit straight to the publish branch, with no draft.
// It is refused for new entries (start a draft), read-only entries, and
// entries that any draft changes (has-draft ConflictError). If the file
// changed on the publish branch since e.Base, it is a path ConflictError.
func (s *Service) SaveDirect(
	ctx context.Context,
	siteID string,
	e EntryEdit,
) (DirectResult, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return DirectResult{}, ErrNotFound
	}
	if e.New {
		return DirectResult{}, errors.New("a new entry starts as a draft; save a draft instead")
	}
	if e.Base == "" {
		return DirectResult{}, errors.New(
			"the entry's base revision is required; open the entry first",
		)
	}
	var out DirectResult
	err := s.withSiteRepo(
		siteID,
		"save",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			c, err := findCollection(site, e.Ref.Collection)
			if err != nil {
				return err
			}
			p, err := checkEntryPath(c, e.Ref.Path)
			if err != nil {
				return err
			}
			if strings.EqualFold(path.Ext(p), ".mdx") {
				return ErrReadOnly
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			if d, ok := draftFor(drafts, p); ok {
				return &ConflictError{
					Kind: ConflictHasDraft,
					Path: p,
					Msg:  p + " has a draft (" + d.info.Name + "); publish or discard it first",
				}
			}
			src, err := fs.ReadFile(site, p)
			if errors.Is(err, fs.ErrNotExist) {
				return fmt.Errorf("entry %s: %w", p, ErrNotFound)
			}
			if err != nil {
				return err
			}
			data, err := applyEdit(c, src, e)
			if err != nil {
				return err
			}
			out.MainRev = mainRev
			if bytes.Equal(data, src) {
				out.MainRev = e.Base
				return nil
			}
			// The file came from mainRev; CommitToMain checks it is the same at
			// e.Base (what the user saw) and at the tip it commits on.
			if e.Base != mainRev {
				if err := samePath(repo, e.Base, mainRev, p); err != nil {
					return err
				}
			}
			rev, err := repo.CommitToMain(ctx, gitsync.Change{
				Base: mainRev, Files: map[string][]byte{p: data},
				Message: "Update " + p, Author: author,
			})
			if err != nil {
				if errors.Is(err, gitsync.ErrConflict) {
					return conflictErr(err, p)
				}
				return authErr(err)
			}
			out.MainRev, out.Changed = rev, true
			// An entry with a record keeps it in step; one without stays so
			// (direct saves never add a record: publish a draft or retry).
			if sc, err := schema.Load(site); err == nil {
				if plan, err := planDocument(sc, e.Ref.Collection, p, data, nil, s.now(), &s.tids); err == nil &&
					plan.willPut() &&
					!plan.changed {
					out.Atproto = s.putDocument(ctx, plan)
				}
			}
			return nil
		},
	)
	if err == nil && out.Changed {
		s.recordActivity(siteID, "save", &e.Ref, "", 1)
	}
	return out, err
}

// samePath is a path ConflictError if p differs between revisions a and b.
func samePath(repo *gitsync.Repo, a, b, p string) error {
	conflict := &ConflictError{
		Kind: ConflictPath,
		Path: p,
		Msg:  p + " changed on the publish branch",
	}
	then, err := repo.FS(a)
	if err != nil {
		return conflict
	}
	now, err := repo.FS(b)
	if err != nil {
		return err
	}
	x, errA := fs.ReadFile(then, p)
	y, errB := fs.ReadFile(now, p)
	if errA != nil || errB != nil || !bytes.Equal(x, y) {
		return conflict
	}
	return nil
}

// GetPublished opens an entry from the publish branch only, ignoring drafts
// (the conflict dialog shows it beside the draft). ErrNotFound if the entry
// is not published.
func (s *Service) GetPublished(siteID string, ref EntryRef) (Entry, error) {
	var out Entry
	err := s.withSiteRepo(
		siteID,
		"get published entry",
		func(_ *gitsync.Repo, rev string, site fs.FS) error {
			c, err := findCollection(site, ref.Collection)
			if err != nil {
				return err
			}
			p, err := checkEntryPath(c, ref.Path)
			if err != nil {
				return err
			}
			out, err = readEntry(c, p, site, "main", rev)
			return err
		},
	)
	return out, err
}

// readEntry reads entry p of c from src.
func readEntry(c schema.Collection, p string, src fs.FS, source, base string) (Entry, error) {
	data, err := fs.ReadFile(src, p)
	if errors.Is(err, fs.ErrNotExist) {
		return Entry{}, fmt.Errorf("entry %s: %w", p, ErrNotFound)
	}
	if err != nil {
		return Entry{}, err
	}
	doc, err := frontmatter.Parse(data)
	if err != nil {
		return Entry{}, fmt.Errorf("entry %s: %w", p, err)
	}
	out := Entry{
		Ref: EntryRef{Collection: c.Name, Path: p}, Slug: entrySlug(p),
		Fields: doc.Fields(), Keys: doc.Keys(), Body: string(doc.Body()),
		Format: entryFormat(doc.Format(), c.Format), Source: source, Base: base,
		ReadOnly: doc.Format() == frontmatter.JSON || strings.EqualFold(path.Ext(p), ".mdx"),
	}
	switch {
	case doc.Format() == frontmatter.JSON:
		out.ReadOnlyReason = "JSON front matter"
	case strings.EqualFold(path.Ext(p), ".mdx"):
		out.ReadOnlyReason = "MDX file"
	}
	if out.Keys == nil {
		out.Keys = []string{}
	}
	return out, nil
}
