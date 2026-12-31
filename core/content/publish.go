package content

import (
	"context"
	"fmt"

	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
	"github.com/Omasiv/app/core/validate"
	"github.com/go-git/go-git/v5/plumbing"
)

// RulesError is a publish refused because the draft's entries break field rules (ADR 0081). Nothing is published.
type RulesError struct {
	Draft   string
	Entries []EntryIssues
}

// EntryIssues are the rule issues of one entry the draft changes.
type EntryIssues struct {
	Ref    Ref
	Title  string
	Issues []validate.Issue
}

func (e *RulesError) Error() string {
	return fmt.Sprintf("content: draft %s breaks the field rules of %d entries", e.Draft, len(e.Entries))
}

// Publish checks the entries draft changes against the schema's rules, and publishes it only when none breaks one (ADR 0081).
// Each entry is checked as it would be after the publish: with this draft applied and no other, and a path the caller
// resolves to the publish branch's side is not checked, because that side is not published from the draft. A failed check
// returns a *RulesError and nothing is pushed. A draft that does not exist is left to s.Publish to report.
func Publish(
	ctx context.Context,
	s *site.Site,
	snap Snapshot,
	sch schema.Schema,
	draft string,
	opts site.PublishOptions,
) (plumbing.Hash, error) {
	for _, v := range snap.Drafts {
		if v.Name != draft {
			continue
		}
		entries, err := checkDraft(snap, sch, v, opts.Resolve)
		if err != nil {
			return plumbing.ZeroHash, err
		}
		if len(entries) > 0 {
			return plumbing.ZeroHash, &RulesError{Draft: draft, Entries: entries}
		}
		break
	}
	return s.Publish(ctx, draft, opts)
}

// checkDraft returns the rule issues of the entries draft v changes, read as the draft would publish them.
func checkDraft(snap Snapshot, sch schema.Schema, v site.View, resolve map[string]site.Choice) ([]EntryIssues, error) {
	one := snap
	one.Drafts = []site.View{v}
	var out []EntryIssues
	for _, p := range v.Touched {
		if resolve[p].Side == site.Theirs {
			continue
		}
		for _, c := range sch.Collections {
			if _, err := CheckPath(c, p); err != nil {
				continue // not an entry of this collection
			}
			e, err := Open(one, c, p)
			if err != nil {
				return nil, fmt.Errorf("content: publish check of %s: %w", p, err)
			}
			if e.Pending == "delete" {
				continue // the draft removes the entry, so there is nothing to check
			}
			issues, err := ValidateEntry(one, c, p, CheckedFields(c, e))
			if err != nil {
				return nil, fmt.Errorf("content: publish check of %s: %w", p, err)
			}
			if len(issues) > 0 {
				out = append(out, EntryIssues{Ref: e.Ref, Title: TitleOf(e.Fields, e.Slug), Issues: issues})
			}
		}
	}
	return out, nil
}

// PublishBatch is Publish for several drafts in one push (ADR 0212): every draft is checked against the field rules
// first, and the first one that breaks a rule refuses the whole batch with its *RulesError. opts are per draft, in the
// order of drafts.
func PublishBatch(
	ctx context.Context,
	s *site.Site,
	snap Snapshot,
	sch schema.Schema,
	drafts []string,
	opts []site.PublishOptions,
) ([]plumbing.Hash, error) {
	for i, name := range drafts {
		for _, v := range snap.Drafts {
			if v.Name != name {
				continue
			}
			var resolve map[string]site.Choice
			if i < len(opts) {
				resolve = opts[i].Resolve
			}
			entries, err := checkDraft(snap, sch, v, resolve)
			if err != nil {
				return nil, err
			}
			if len(entries) > 0 {
				return nil, &RulesError{Draft: name, Entries: entries}
			}
			break
		}
	}
	return s.PublishBatch(ctx, drafts, opts)
}
