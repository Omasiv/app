package api

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/webxsid/pressroom/core/housekeeping"
	"github.com/webxsid/pressroom/core/reader"
)

// Cleanup plans (M7): a plan is a reviewed set of changes to subscriptions, written by the
// MCP server (or another tool) into the inbox. The app lists plans, shows them with a fresh
// check of every entry, and applies only what the person ticks.

// CleanupPlanSummary is one plan in the inbox.
type CleanupPlanSummary struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	Entries   int       `json:"entries"`
}

// CleanupEvidence is why an entry is in a plan, from the finding that backs it.
type CleanupEvidence struct {
	Kind         string    `json:"kind"` // failing, moved, duplicate or stale
	FailingSince time.Time `json:"failingSince"`
	Failures     int       `json:"failures"`
	Status       int       `json:"status"`
	Error        string    `json:"error"`
	MovedTo      string    `json:"movedTo"`
	NewestPost   time.Time `json:"newestPost"`
	DuplicateOf  []string  `json:"duplicateOf"`
}

// CleanupEntry is one requested change. Problem is non-empty when it no longer holds; such an
// entry is shown but cannot be applied.
type CleanupEntry struct {
	SourceID   string            `json:"sourceID"`
	Title      string            `json:"title"`
	URL        string            `json:"url"`
	Action     string            `json:"action"` // remove or replace_address
	Reason     string            `json:"reason"`
	NewAddress string            `json:"newAddress"`
	Keep       string            `json:"keep"`
	Evidence   []CleanupEvidence `json:"evidence"`
	// Review is true when the entry is backed only by a stale finding: leave it unchecked.
	Review  bool   `json:"review"`
	Problem string `json:"problem"`
}

// CleanupPlanView is a plan with every entry checked against the current subscriptions.
type CleanupPlanView struct {
	ID        string         `json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	Entries   []CleanupEntry `json:"entries"`
}

// CleanupSkip is an entry that was not applied, and why.
type CleanupSkip struct {
	SourceID string `json:"sourceID"`
	Title    string `json:"title"`
	Reason   string `json:"reason"`
}

// CleanupResult is what ApplyCleanupPlan did.
type CleanupResult struct {
	Removed  int           `json:"removed"`
	Replaced int           `json:"replaced"`
	Skipped  []CleanupSkip `json:"skipped"`
}

func (s *Service) cleanupInbox() string {
	return filepath.Join(s.dataDir, housekeeping.InboxDir)
}

// cleanupFeeds builds the live feeds from this Service's subscriptions (so held edits count)
// and the device's store.
func (s *Service) cleanupFeeds() ([]housekeeping.Feed, error) {
	srcs, err := s.subscriptions()
	if err != nil {
		return nil, err
	}
	return housekeeping.FeedsFrom(s.feedStore(), srcs)
}

// cleanupProblems revalidates p against the live feeds. The result maps source ID to reason
// (the first problem for a source wins).
func (s *Service) cleanupProblems(
	p housekeeping.Plan,
) (map[string]string, []housekeeping.Feed, error) {
	feeds, err := s.cleanupFeeds()
	if err != nil {
		return nil, nil, err
	}
	now := s.now()
	rep := housekeeping.Analyze(feeds, housekeeping.DefaultParams(), now)
	probs := map[string]string{}
	for _, pr := range p.Revalidate(feeds, rep) {
		if _, ok := probs[pr.SourceID]; !ok {
			probs[pr.SourceID] = pr.Reason
		}
	}
	// A replace_address only holds while the feed still points where the plan says.
	moved := map[string]string{}
	for _, f := range feeds {
		moved[f.Source.ID] = f.State.MovedTo
	}
	for _, e := range p.Entries {
		if e.Action != housekeeping.ActionReplaceAddress {
			continue
		}
		if _, ok := probs[e.SourceID]; ok {
			continue
		}
		if moved[e.SourceID] != e.NewAddress {
			probs[e.SourceID] = "the feed's new address changed"
			continue
		}
		// Following an address that is already a subscription would overwrite that
		// subscription's title and folder.
		want := housekeeping.NormalizeAddress(e.NewAddress)
		for _, f := range feeds {
			if f.Source.ID != e.SourceID && housekeeping.NormalizeAddress(f.Source.URL) == want {
				probs[e.SourceID] = "already subscribed as " + f.Source.Title
				break
			}
		}
	}
	return probs, feeds, nil
}

// ListCleanupPlans lists the plans in the inbox, oldest first. Unreadable files are skipped.
func (s *Service) ListCleanupPlans() ([]CleanupPlanSummary, error) {
	plans, err := housekeeping.ListPlans(s.cleanupInbox())
	if err != nil {
		return nil, err
	}
	out := make([]CleanupPlanSummary, 0, len(plans))
	for _, p := range plans {
		out = append(
			out,
			CleanupPlanSummary{ID: p.ID, CreatedAt: p.CreatedAt, Entries: len(p.Entries)},
		)
	}
	return out, nil
}

// GetCleanupPlan returns a plan with each entry revalidated against the current feeds.
func (s *Service) GetCleanupPlan(id string) (CleanupPlanView, error) {
	p, err := housekeeping.ReadPlan(s.cleanupInbox(), id)
	if errors.Is(err, os.ErrNotExist) {
		return CleanupPlanView{}, ErrNotFound
	}
	if err != nil {
		return CleanupPlanView{}, err
	}
	probs, _, err := s.cleanupProblems(p)
	if err != nil {
		return CleanupPlanView{}, err
	}
	v := CleanupPlanView{
		ID:        p.ID,
		CreatedAt: p.CreatedAt,
		Entries:   make([]CleanupEntry, 0, len(p.Entries)),
	}
	for _, e := range p.Entries {
		ev := make([]CleanupEvidence, 0, len(e.Findings))
		for _, f := range e.Findings {
			ev = append(ev, cleanupEvidence(f))
		}
		v.Entries = append(v.Entries, CleanupEntry{
			SourceID: e.SourceID, Title: e.Title, URL: e.URL, Action: string(e.Action),
			Reason: e.Reason, NewAddress: e.NewAddress, Keep: e.Keep, Evidence: ev,
			Review: e.Review, Problem: probs[e.SourceID],
		})
	}
	return v, nil
}

func cleanupEvidence(f housekeeping.Finding) CleanupEvidence {
	e := f.Evidence
	out := CleanupEvidence{
		Kind: string(f.Kind), Failures: e.Failures, Status: e.Status, Error: e.Error,
		MovedTo: e.MovedTo, DuplicateOf: append([]string{}, e.DuplicateOf...),
	}
	if e.FailingSince != nil {
		out.FailingSince = *e.FailingSince
	}
	if e.NewestPost != nil {
		out.NewestPost = *e.NewestPost
	}
	return out
}

// ApplyCleanupPlan applies the entries whose source IDs are named, after revalidating the plan
// itself (the file is never trusted). Entries that no longer hold are skipped with a reason.
// The plan is deleted once every entry was applied or skipped as no longer valid; entries left
// unchecked keep it in the inbox.
func (s *Service) ApplyCleanupPlan(
	ctx context.Context,
	id string,
	sourceIDs []string,
) (CleanupResult, error) {
	res := CleanupResult{Skipped: []CleanupSkip{}}
	dir := s.cleanupInbox()
	p, err := housekeeping.ReadPlan(dir, id)
	if errors.Is(err, os.ErrNotExist) {
		return res, ErrNotFound
	}
	if err != nil {
		return res, err
	}
	probs, feeds, err := s.cleanupProblems(p)
	if err != nil {
		return res, err
	}
	byID := make(map[string]housekeeping.Feed, len(feeds))
	for _, f := range feeds {
		byID[f.Source.ID] = f
	}
	want := make(map[string]bool, len(sourceIDs))
	for _, sid := range sourceIDs {
		want[sid] = true
	}

	applied := map[string]bool{} // source IDs dealt with by this call
	gone := map[string]bool{}    // source IDs no longer subscribed after this call's changes
	handled := 0
	for _, e := range p.Entries {
		skip := func(reason string) {
			res.Skipped = append(
				res.Skipped,
				CleanupSkip{SourceID: e.SourceID, Title: e.Title, Reason: reason},
			)
		}
		if reason, bad := probs[e.SourceID]; bad {
			handled++
			if want[e.SourceID] {
				skip(reason)
			}
			continue
		}
		if !want[e.SourceID] {
			continue
		}
		if applied[e.SourceID] {
			handled++
			skip("this source already has an entry in the plan")
			continue
		}
		if e.Action == housekeeping.ActionRemove && e.Keep != "" && gone[e.Keep] {
			skip("the source to keep was removed in this plan")
			continue
		}
		// Re-read the live subscriptions and state right before acting, so a change since the
		// check above (a feed recovered, an address taken) is caught. The slot lock is not held
		// across the network calls of an apply.
		if s.cleanupApplyHook != nil {
			s.cleanupApplyHook(e.SourceID)
		}
		freshProbs, freshFeeds, ferr := s.cleanupProblems(p)
		if ferr != nil {
			skip(ferr.Error())
			continue
		}
		if reason, bad := freshProbs[e.SourceID]; bad {
			handled++
			skip(reason)
			continue
		}
		byID = make(map[string]housekeeping.Feed, len(freshFeeds))
		for _, f := range freshFeeds {
			byID[f.Source.ID] = f
		}
		switch e.Action {
		case housekeeping.ActionRemove:
			if err := s.Unsubscribe(ctx, e.SourceID); err != nil {
				skip(err.Error())
				continue
			}
			res.Removed++
		case housekeeping.ActionReplaceAddress:
			if reason := s.replaceAddress(ctx, byID[e.SourceID].Source, e.NewAddress); reason != "" {
				skip(reason)
				continue
			}
			res.Replaced++
		default:
			skip(fmt.Sprintf("unknown action %q", e.Action))
			continue
		}
		applied[e.SourceID], gone[e.SourceID] = true, true
		handled++
	}
	if handled == len(p.Entries) {
		if err := housekeeping.DeletePlan(dir, id); err != nil && !errors.Is(err, os.ErrNotExist) {
			return res, err
		}
	}
	return res, nil
}

// replaceAddress follows newAddress with the old source's kind, title, folder and options, then
// unsubscribes the old source. It returns "" on success or the reason it stopped; the old
// source stays untouched unless it succeeds.
func (s *Service) replaceAddress(ctx context.Context, old reader.Source, newAddress string) string {
	fs, err := s.Subscribe(ctx, SubscribeInput{
		Kind: string(old.Kind), URL: newAddress, Title: old.Title, Folder: old.Folder,
	})
	if err != nil {
		return "could not follow the new address: " + err.Error()
	}
	if fs.ID == old.ID {
		return "the new address is the same subscription"
	}
	// Subscribe lets the feed's own name win; the old title is what the person chose.
	if err := s.UpdateSubscription(ctx, fs.ID, old.Title, old.Folder); err != nil {
		return "followed the new address but could not keep the title: " + err.Error()
	}
	opts := FeedOptions{
		Paused: old.Paused, Readable: old.Readable, EveryMinutes: int(old.Every / time.Minute),
	}
	if err := s.SetFeedOptions(ctx, fs.ID, opts); err != nil {
		return "followed the new address but could not keep its settings: " + err.Error()
	}
	if err := s.Unsubscribe(ctx, old.ID); err != nil {
		return "followed the new address but could not remove the old one: " + err.Error()
	}
	return ""
}

// DiscardCleanupPlan deletes a plan without applying it.
func (s *Service) DiscardCleanupPlan(id string) error {
	err := housekeeping.DeletePlan(s.cleanupInbox(), id)
	if errors.Is(err, os.ErrNotExist) {
		return ErrNotFound
	}
	return err
}
