package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/publish"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/site"
	"github.com/Omasiv/app/core/wire"
	"github.com/go-git/go-git/v5/plumbing"
)

// Publish and sync push (ADR 0045). They take the username and token that the origin needs. A path that changed on
// both sides needs a choice: resolveJSON gives it as a JSON object from path to a wire.VersionChoice. Sync takes one
// such object per draft, keyed by draft name.

// choices reads the sides of a draft's paths from the wire.
func choices(raw map[string]wire.VersionChoice) (map[string]site.Choice, error) {
	out := make(map[string]site.Choice, len(raw))
	for p, c := range raw {
		var side site.Side
		switch c.Side {
		case wire.SideMine:
			side = site.Mine
		case wire.SideTheirs:
			side = site.Theirs
		default:
			return nil, repo.ErrInvalid
		}
		if c.Token == "" {
			return nil, repo.ErrInvalid
		}
		out[p] = site.Choice{Side: side, Token: c.Token}
	}
	return out, nil
}

// decodeResolve reads the choice for each path; "" is no choices.
func decodeResolve(s string) (map[string]site.Choice, error) {
	if s == "" {
		return nil, nil
	}
	var raw map[string]wire.VersionChoice
	if err := json.Unmarshal([]byte(s), &raw); err != nil {
		return nil, repo.ErrInvalid
	}
	return choices(raw)
}

// decodeSyncResolve reads the choices for each draft: a draft name to its path choices.
func decodeSyncResolve(s string) (map[string]map[string]site.Choice, error) {
	if s == "" {
		return nil, nil
	}
	var nested map[string]map[string]wire.VersionChoice
	if err := json.Unmarshal([]byte(s), &nested); err != nil {
		return nil, repo.ErrInvalid
	}
	out := make(map[string]map[string]site.Choice, len(nested))
	for draft, paths := range nested {
		m, err := choices(paths)
		if err != nil {
			return nil, err
		}
		out[draft] = m
	}
	return out, nil
}

// Publish squashes a draft onto the publish branch and deletes the draft, in one push. expectTip, when set, is the
// draft tip the caller read: a draft that has moved since is draftMoved, and nothing is published. On success Value
// is the new publish commit. A path that needs a choice is a conflict, with both versions in DetailJSON.
//
// A site that publishes to Standard.site (ADR 0207) gets each published entry's link written into the publish commit,
// then its document record put with the account in metadataJSON and credentialsJSON (the Bluesky sign-in; an empty
// pair is signed out, and the records wait for a retry). DetailJSON is then a wire.PublishRecords: each record's
// outcome, and the account's tokens as they are now. The publish itself never fails for a record.
func Publish(dir, branch, prefix, username, token, metadataJSON, credentialsJSON, draft, message, expectTip, resolveJSON, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	resolve, err := decodeResolve(resolveJSON)
	if err != nil {
		return failureReply(err)
	}
	opts := site.PublishOptions{Message: message, Author: signature(name, email), Resolve: resolve}
	if expectTip != "" {
		if len(expectTip) != 40 {
			return failureReply(repo.ErrInvalid)
		}
		opts.ExpectTip = plumbing.NewHash(expectTip)
	}
	extra, err := buildMarkerExtra(st, draft)
	if err != nil {
		return failureReply(err)
	}
	opts.Extra = extra
	var plan *publish.Plan
	if st.sch.Atproto != nil {
		p, err := publish.Prepare(st.snap, draft, time.Now(), &recordTIDs)
		if err != nil {
			return failureReply(err)
		}
		// The plan is made from the draft as read; a draft that moves after is refused rather than published
		// without the links the plan wrote.
		if opts.ExpectTip.IsZero() {
			opts.ExpectTip = p.Tip
		}
		p.LeavePublished(resolve)
		opts.Override = p.Overrides
		plan = &p
	}
	hash, err := content.Publish(context.Background(), st.s, st.snap, st.sch, draft, opts)
	if err != nil {
		var re *content.RulesError
		if errors.As(err, &re) {
			return rulesReply(re)
		}
		return failureReply(err)
	}
	reply := &Reply{Value: hash.String()}
	if plan != nil && len(plan.Puts)+len(plan.Deletes) > 0 {
		// A sign-in that can't be read is signed out: the entries are published, and their records wait.
		sess, _ := restoreAccount(metadataJSON, credentialsJSON)
		outcomes := publish.Records(context.Background(), publish.Target{Site: st.s, Client: newATProto(), Session: sess}, *plan)
		meta, creds := accountStrings(sess)
		reply.DetailJSON = encode(wire.PublishRecords{Outcomes: recordOutcomes(outcomes), Metadata: meta, Credentials: creds})
	}
	return reply
}

// recordTIDs makes document record keys.
var recordTIDs atproto.TIDClock

func recordOutcomes(in []publish.Outcome) []wire.RecordOutcome {
	out := []wire.RecordOutcome{}
	for _, o := range in {
		out = append(out, recordOutcome(o))
	}
	return out
}

func recordOutcome(o publish.Outcome) wire.RecordOutcome {
	return wire.RecordOutcome{Collection: o.Entry.Collection, Path: o.Entry.Path, URI: o.URI, State: o.State, Detail: o.Detail}
}

// rulesReply refuses a publish whose draft breaks field rules, with each entry and its issues as the detail (ADR 0081).
func rulesReply(re *content.RulesError) *Reply {
	detail := wire.RulesFailed{Draft: re.Draft, Entries: rulesRows(re.Entries)}
	return &Reply{Code: wire.CodeRulesFailed, Message: re.Error(), Draft: re.Draft, DetailJSON: encode(detail)}
}

func rulesRows(entries []content.EntryIssues) []wire.RulesEntry {
	out := []wire.RulesEntry{}
	for _, e := range entries {
		row := wire.RulesEntry{Collection: e.Ref.Collection, Path: e.Ref.Path, Title: e.Title, Issues: []wire.ValidationIssue{}}
		for _, is := range e.Issues {
			row.Issues = append(row.Issues, wire.ValidationIssue{Field: is.Field, Rule: is.Rule, Message: is.Message})
		}
		out = append(out, row)
	}
	return out
}

// Sync sends every local draft to origin in one push, replaying drafts that origin has moved past. resolveJSON is
// an object from draft name to its path choices.
func Sync(dir, branch, prefix, username, token, resolveJSON, name, email string) *Reply {
	s, err := openRead(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	resolve, err := decodeSyncResolve(resolveJSON)
	if err != nil {
		return failureReply(err)
	}
	return failureReply(s.Sync(context.Background(), site.SyncOptions{Author: signature(name, email), Resolve: resolve}))
}

// PublishBatch publishes several drafts in one push (ADR 0212), each as its own commit, in the order of draftsJSON (a
// list of wire.PublishBatchDraft). It is all or nothing: a draft that breaks a field rule (rulesFailed), moved since
// its expectTip (draftMoved) or changes a path the publish branch or an earlier draft changed (a conflict naming the
// draft in Draft; publish that one alone to choose) refuses the batch, and nothing is pushed. The build marker goes in
// the last commit, since the batch is one deploy. Value is the last commit; DetailJSON is a wire.PublishRecords for
// the Standard.site records of every draft, as Publish gives.
func PublishBatch(dir, branch, prefix, username, token, metadataJSON, credentialsJSON, draftsJSON, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	var drafts []wire.PublishBatchDraft
	if err := json.Unmarshal([]byte(draftsJSON), &drafts); err != nil || len(drafts) == 0 {
		return failureReply(repo.ErrInvalid)
	}
	names := make([]string, len(drafts))
	opts := make([]site.PublishOptions, len(drafts))
	var plans []publish.Plan
	for i, d := range drafts {
		names[i] = d.Draft
		o := site.PublishOptions{Message: d.Message, Author: signature(name, email)}
		if d.ExpectTip != "" {
			if len(d.ExpectTip) != 40 {
				return failureReply(repo.ErrInvalid)
			}
			o.ExpectTip = plumbing.NewHash(d.ExpectTip)
		}
		if st.sch.Atproto != nil {
			p, err := publish.Prepare(st.snap, d.Draft, time.Now(), &recordTIDs)
			if err != nil {
				return failureReply(err)
			}
			if o.ExpectTip.IsZero() {
				o.ExpectTip = p.Tip
			}
			o.Override = p.Overrides
			plans = append(plans, p)
		}
		opts[i] = o
	}
	last := len(drafts) - 1
	extra, err := buildMarkerExtra(st, names[last])
	if err != nil {
		return failureReply(err)
	}
	opts[last].Extra = extra
	hashes, err := content.PublishBatch(context.Background(), st.s, st.snap, st.sch, names, opts)
	if err != nil {
		var re *content.RulesError
		if errors.As(err, &re) {
			return rulesReply(re)
		}
		return failureReply(err)
	}
	reply := &Reply{Value: hashes[len(hashes)-1].String()}
	var records int
	for _, p := range plans {
		records += len(p.Puts) + len(p.Deletes)
	}
	if records > 0 {
		sess, _ := restoreAccount(metadataJSON, credentialsJSON)
		target := publish.Target{Site: st.s, Client: newATProto(), Session: sess}
		var outcomes []publish.Outcome
		for _, p := range plans {
			outcomes = append(outcomes, publish.Records(context.Background(), target, p)...)
		}
		meta, creds := accountStrings(sess)
		reply.DetailJSON = encode(wire.PublishRecords{Outcomes: recordOutcomes(outcomes), Metadata: meta, Credentials: creds})
	}
	return reply
}
