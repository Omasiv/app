package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/omasiv/app/core/gitsync"
)

// The queue is what has not reached the host yet (ADR 0032). Saves are not
// stored in it: a draft with saves ahead of its host branch is the record, so
// ListQueue reads it from the clone. The only thing kept separately is a
// publish that was asked for with no connection.

// publishRequest is a publish that waits for a connection.
type publishRequest struct {
	Draft  DraftRef       `json:"draft"` // Rev is the tip the user asked to publish
	Opts   PublishOptions `json:"opts"`
	Title  string         `json:"title"`
	At     time.Time      `json:"at"`
	State  string         `json:"state"` // "waiting", "blocked" (needs the user) or "failed"
	Reason string         `json:"reason,omitempty"`
	// HeldUpto is the newest waiting change when the publish was asked for
	// (gitsync.HeldNone if none): the publish carries only those (ADR 0062).
	HeldUpto string `json:"heldUpto,omitempty"`
}

// QueueItem is one thing not on the host yet.
type QueueItem struct {
	ID     string    `json:"id"`   // "save:<draft>" or "publish:<draft>"
	Kind   string    `json:"kind"` // "save": saves ahead of the host; "publish": a publish waiting for a connection
	Draft  string    `json:"draft"`
	Entry  EntryRef  `json:"entry"`
	Title  string    `json:"title"`
	State  string    `json:"state"`            // "waiting", "blocked" or "failed"
	Reason string    `json:"reason,omitempty"` // blocked and failed: why
	Since  time.Time `json:"since"`
}

// QueueStatus is what is waiting for the host, and how the last sync went.
type QueueStatus struct {
	Items       []QueueItem `json:"items"` // newest first; never null
	Offline     bool        `json:"offline"`
	NeedsSignIn bool        `json:"needsSignIn"`
	Error       string      `json:"error,omitempty"` // the last failed sync, for the user
}

// syncFailure is how the last sync of a site failed.
type syncFailure struct {
	msg             string
	offline, signIn bool
}

func (s *Service) requestsPath(siteID string) (dir, name string) {
	return filepath.Join(s.dataDir, "pending"), siteID + ".json"
}

func (s *Service) readRequests(siteID string) []publishRequest {
	dir, name := s.requestsPath(siteID)
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return nil
	}
	var out []publishRequest
	if json.Unmarshal(b, &out) != nil {
		return nil // a damaged file reads as empty; the drafts themselves are untouched
	}
	return out
}

func (s *Service) writeRequests(siteID string, rs []publishRequest) error {
	dir, name := s.requestsPath(siteID)
	if len(rs) == 0 {
		if err := os.Remove(filepath.Join(dir, name)); err != nil &&
			!errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	b, err := json.Marshal(rs)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return writeFileAtomic(dir, name, b, "the publish requests")
}

// updateRequests reads, changes and writes the site's requests under one lock.
func (s *Service) updateRequests(siteID string, f func([]publishRequest) []publishRequest) error {
	s.queueMu.Lock()
	defer s.queueMu.Unlock()
	return s.writeRequests(siteID, f(s.readRequests(siteID)))
}

func (s *Service) dropRequest(siteID, draft string) {
	_ = s.updateRequests(siteID, func(rs []publishRequest) []publishRequest {
		out := rs[:0:0]
		for _, r := range rs {
			if r.Draft.Name != draft {
				out = append(out, r)
			}
		}
		return out
	})
}

// maxRequests bounds the publish requests kept for one site.
const maxRequests = 200

// queuePublish records a publish to carry out later; one per draft.
func (s *Service) queuePublish(siteID string, d DraftRef, opts PublishOptions) error {
	title := strings.TrimSuffix(filepath.Base(d.Entry.Path), filepath.Ext(d.Entry.Path))
	upto := gitsync.HeldNone
	_ = s.withSiteRepo(
		siteID,
		"queue publish",
		func(repo *gitsync.Repo, _ string, site fs.FS) error {
			upto = heldTip(repo)
			sums, err := draftSummaries(repo, site)
			for _, sum := range sums {
				if err == nil && sum.Draft.Name == d.Name && sum.Title != "" {
					title = sum.Title
				}
			}
			return nil
		},
	)
	return s.updateRequestsErr(siteID, func(rs []publishRequest) ([]publishRequest, error) {
		out := rs[:0:0]
		for _, r := range rs {
			if r.Draft.Name != d.Name {
				out = append(out, r)
			}
		}
		if len(out) >= maxRequests {
			return rs, fmt.Errorf(
				"too many publishes are waiting for a connection (%d)",
				maxRequests,
			)
		}
		return append(
			out,
			publishRequest{
				Draft: d, Opts: opts, Title: title, At: s.now(), State: "waiting", HeldUpto: upto,
			},
		), nil
	})
}

func (s *Service) updateRequestsErr(
	siteID string,
	f func([]publishRequest) ([]publishRequest, error),
) error {
	s.queueMu.Lock()
	defer s.queueMu.Unlock()
	next, err := f(s.readRequests(siteID))
	if err != nil {
		return err
	}
	return s.writeRequests(siteID, next)
}

func (s *Service) setRequestState(siteID, draft, state, reason string) {
	_ = s.updateRequests(siteID, func(rs []publishRequest) []publishRequest {
		for i := range rs {
			if rs[i].Draft.Name == draft {
				rs[i].State, rs[i].Reason = state, reason
			}
		}
		return rs
	})
}

// runPublishRequests carries out the publishes that waited for a connection,
// oldest first. Each runs the draft check first and is blocked, not pushed, if
// that finds anything. It stops at the first network or sign-in failure and
// returns it; requests it could not carry out for another reason stay with
// their reason, for the user.
func (s *Service) runPublishRequests(ctx context.Context, siteID string) ([]string, error) {
	published := []string{}
	s.queueMu.Lock()
	reqs := append([]publishRequest(nil), s.readRequests(siteID)...)
	s.queueMu.Unlock()
	sort.SliceStable(reqs, func(i, j int) bool { return reqs[i].At.Before(reqs[j].At) })
	for _, r := range reqs {
		if r.State != "waiting" {
			continue
		}
		check, err := s.CheckDraft(ctx, siteID, r.Draft)
		if err == nil && len(check.Issues) > 0 {
			n := len(check.Issues)
			s.setRequestState(
				siteID,
				r.Draft.Name,
				"blocked",
				fmt.Sprintf(
					"%d %s to fix before publishing",
					n,
					map[bool]string{true: "thing", false: "things"}[n == 1],
				),
			)
			continue
		}
		if err == nil {
			opts := r.Opts
			opts.heldUpto = r.HeldUpto
			_, err = s.publishAndCross(ctx, siteID, r.Draft, opts)
		}
		var ce *ConflictError
		switch {
		case err == nil:
			s.dropRequest(siteID, r.Draft.Name)
			published = append(published, r.Draft.Name)
		case errors.Is(err, ErrOffline), errors.Is(err, ErrAuth):
			return published, err
		case errors.As(err, &ce) && ce.Kind == ConflictPath:
			s.setRequestState(
				siteID,
				r.Draft.Name,
				"blocked",
				ce.Path+" changed on the publish branch. Open the entry and choose a version.",
			)
		case errors.As(err, &ce):
			s.setRequestState(
				siteID,
				r.Draft.Name,
				"blocked",
				"The draft changed since you asked to publish it. Review it and publish again.",
			)
		default:
			s.setRequestState(siteID, r.Draft.Name, "failed", errorMessage(err))
		}
	}
	return published, nil
}

// errorMessage is err's text without the tags the core adds for the screens.
func errorMessage(err error) string {
	msg := err.Error()
	if i := strings.LastIndex(msg, " ["); i > 0 && strings.HasSuffix(msg, "]") {
		msg = msg[:i]
	}
	return msg
}

// noteSync remembers how the last sync of a site went, for ListQueue.
// SyncFailure says a site's sync has started failing: what the person should know, and whether
// they need to sign in again. Offline is not a failure to report.
type SyncFailure struct {
	SiteID  string `json:"siteID"`
	Message string `json:"message"`
	SignIn  bool   `json:"signIn"`
}

// noteSync records a sync's outcome. It reports true when this failure is news: the site was not
// already failing for a reason worth telling the person about.
func (s *Service) noteSync(siteID string, err error) (news bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err == nil {
		delete(s.syncErrs, siteID)
		return false
	}
	prev, was := s.syncErrs[siteID]
	offline := errors.Is(err, ErrOffline)
	s.syncErrs[siteID] = syncFailure{
		msg:     errorMessage(err),
		offline: offline,
		signIn:  errors.Is(err, ErrAuth),
	}
	return !offline && !(was && !prev.offline)
}

// ListQueue lists what is not on the host yet: drafts with saves ahead of
// their host branch (or blocked), and publishes waiting for a connection. It
// reads this device only; no network.
func (s *Service) ListQueue(siteID string) (QueueStatus, error) {
	out := QueueStatus{Items: []QueueItem{}}
	err := s.withSiteRepo(
		siteID,
		"list queue",
		func(repo *gitsync.Repo, _ string, site fs.FS) error {
			sums, err := draftSummaries(repo, site)
			if err != nil {
				return err
			}
			s.queueMu.Lock()
			reqs := s.readRequests(siteID)
			s.queueMu.Unlock()
			asked := map[string]bool{}
			for _, r := range reqs {
				asked[r.Draft.Name] = true
				out.Items = append(out.Items, QueueItem{
					ID: "publish:" + r.Draft.Name, Kind: "publish", Draft: r.Draft.Name, Entry: r.Draft.Entry,
					Title: r.Title, State: r.State, Reason: r.Reason, Since: r.At,
				})
			}
			if held, err := repo.HeldMain(); err == nil && len(held) > 0 {
				out.Items = append(out.Items, QueueItem{
					ID: "held", Kind: "held", State: "waiting", Since: held[len(held)-1].At,
					Title: fmt.Sprintf("%d %s waiting to push", len(held),
						map[bool]string{true: "change", false: "changes"}[len(held) == 1]),
				})
			}
			for _, d := range sums {
				if !d.Pending || asked[d.Draft.Name] {
					continue // a waiting publish covers the draft's saves
				}
				it := QueueItem{
					ID:    "save:" + d.Draft.Name,
					Kind:  "save",
					Draft: d.Draft.Name,
					Entry: d.Draft.Entry,
					Title: d.Title,
					State: "waiting",
					Since: d.UpdatedAt,
				}
				if d.Blocked != "" {
					it.State, it.Reason = "blocked", d.Blocked
				}
				out.Items = append(out.Items, it)
			}
			return nil
		},
	)
	if err != nil {
		return QueueStatus{}, err
	}
	sort.SliceStable(
		out.Items,
		func(i, j int) bool { return out.Items[i].Since.After(out.Items[j].Since) },
	)
	s.mu.Lock()
	if f, ok := s.syncErrs[siteID]; ok {
		out.Offline, out.NeedsSignIn, out.Error = f.offline, f.signIn, f.msg
	}
	s.mu.Unlock()
	return out, nil
}

// QueueCount is how many things are waiting for the host, for a badge.
func (s *Service) QueueCount(siteID string) (int, error) {
	q, err := s.ListQueue(siteID)
	return len(q.Items), err
}

func splitQueueID(id string) (kind, draft string, ok bool) {
	kind, draft, ok = strings.Cut(id, ":")
	return kind, draft, ok && (kind == "save" || kind == "publish") && draft != ""
}

// DiscardQueued drops a queue item. A waiting publish is forgotten and the
// draft stays. A draft's unsynced saves are thrown away, so it is as the host
// has it (or gone, if the host never had it): ask the user first.
func (s *Service) DiscardQueued(ctx context.Context, siteID, id string) error {
	kind, draft, ok := splitQueueID(id)
	if !ok {
		return fmt.Errorf("%q is not a queue item: %w", id, ErrNotFound)
	}
	q, err := s.ListQueue(siteID)
	if err != nil {
		return err
	}
	found := false
	for _, it := range q.Items {
		found = found || it.ID == id
	}
	if !found {
		return fmt.Errorf("queue item %s: %w", id, ErrNotFound)
	}
	if kind == "publish" {
		s.dropRequest(siteID, draft)
		return nil
	}
	s.dropRequest(siteID, draft)
	return s.withSiteRepo(
		siteID,
		"discard saves",
		func(repo *gitsync.Repo, _ string, _ fs.FS) error {
			if err := repo.ResetDraft(draft); errors.Is(err, gitsync.ErrNotFound) {
				return fmt.Errorf("draft %s: %w", draft, ErrNotFound)
			} else {
				return err
			}
		},
	)
}

// RetryQueued tries the queue again now: a blocked or failed publish is made
// waiting again, then the site syncs.
func (s *Service) RetryQueued(ctx context.Context, siteID, id string) (SyncResult, error) {
	kind, draft, ok := splitQueueID(id)
	if !ok {
		return SyncResult{}, fmt.Errorf("%q is not a queue item: %w", id, ErrNotFound)
	}
	q, err := s.ListQueue(siteID)
	if err != nil {
		return SyncResult{}, err
	}
	found := false
	for _, it := range q.Items {
		found = found || it.ID == id
	}
	if !found {
		return SyncResult{}, fmt.Errorf("queue item %s: %w", id, ErrNotFound)
	}
	if kind == "publish" {
		s.setRequestState(siteID, draft, "waiting", "")
	}
	return s.Sync(ctx, siteID)
}

// ResolveDraft settles a draft whose saves are blocked: "theirs" drops the
// saves on this device so the draft is as the host has it; "mine" keeps them,
// committed on top of the host's version (nothing there is overwritten), and
// the next sync sends them.
func (s *Service) ResolveDraft(ctx context.Context, siteID, name, keep string) error {
	if keep == "mine" && strings.HasPrefix(name, taxonomyDraftPrefix) {
		return fmt.Errorf(
			"taxonomy draft changed elsewhere; discard the local edits and run the term edit again",
		)
	}
	if keep != "mine" && keep != "theirs" {
		return fmt.Errorf("keep %q: choose \"mine\" or \"theirs\"", keep)
	}
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return ErrNotFound
	}
	return s.withSiteRepo(
		siteID,
		"resolve draft",
		func(repo *gitsync.Repo, _ string, _ fs.FS) error {
			infos, err := repo.ListDrafts()
			if err != nil {
				return err
			}
			for _, d := range infos {
				if d.Name != name {
					continue
				}
				if keep == "theirs" {
					return repo.ResetDraft(name)
				}
				_, err := repo.KeepMine(ctx, name, d.Rev, "Keep my version of "+name, author)
				return authErr(err)
			}
			return fmt.Errorf("draft %s: %w", name, ErrNotFound)
		},
	)
}

// dropAllRequests forgets every publish request of a site that was removed.
func (s *Service) dropAllRequests(siteID string) {
	s.queueMu.Lock()
	defer s.queueMu.Unlock()
	dir, name := s.requestsPath(siteID)
	_ = os.Remove(filepath.Join(dir, name))
}

// SetSaveHistory chooses how a site's unsynced saves are kept (ADR 0032):
// "each" sends every save as a commit, "squash" one commit per sync. It
// applies to later saves; saves already synced are never rewritten. The
// choice is kept on this device.
func (s *Service) SetSaveHistory(siteID, mode string) error {
	if mode != SaveHistoryEach && mode != SaveHistorySquash {
		return fmt.Errorf(
			"save history %q: choose %q or %q",
			mode,
			SaveHistoryEach,
			SaveHistorySquash,
		)
	}
	sr, err := s.openRepo(siteID)
	if err != nil {
		return err
	}
	sr.mu.Lock()
	defer sr.mu.Unlock()
	if sr.removed {
		return ErrNotFound
	}
	s.mu.Lock()
	site, ok := s.sites[siteID]
	if !ok {
		s.mu.Unlock()
		return ErrNotFound
	}
	prev := site.SaveHistory
	site.SaveHistory = mode
	s.sites[siteID] = site
	if err := saveSites(s.dataDir, s.sites); err != nil {
		site.SaveHistory = prev
		s.sites[siteID] = site
		s.mu.Unlock()
		return fmt.Errorf("api: save history: %w", err)
	}
	s.mu.Unlock()
	sr.repo.SetSquashSaves(mode == SaveHistorySquash)
	return nil
}
