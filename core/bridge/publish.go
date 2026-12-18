package bridge

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/site"
	"github.com/Omasiv/app/core/wire"
	"github.com/go-git/go-git/v6/plumbing"
)

// Publish and sync push (ADR 0045). They take the username and token that the origin needs. A path that changed on
// both sides needs a choice: resolveJSON gives it as a JSON object from path to "mine" or "theirs". Sync takes one
// such object per draft, keyed by draft name.

// parseSide reads a side name from the wire.
func parseSide(s string) (site.Side, error) {
	switch s {
	case wire.SideMine:
		return site.Mine, nil
	case wire.SideTheirs:
		return site.Theirs, nil
	}
	return 0, repo.ErrInvalid
}

// decodeResolve reads the side for each path; "" is no choices.
func decodeResolve(s string) (map[string]site.Side, error) {
	if s == "" {
		return nil, nil
	}
	var raw map[string]string
	if err := json.Unmarshal([]byte(s), &raw); err != nil {
		return nil, repo.ErrInvalid
	}
	out := make(map[string]site.Side, len(raw))
	for p, side := range raw {
		sd, err := parseSide(side)
		if err != nil {
			return nil, err
		}
		out[p] = sd
	}
	return out, nil
}

// decodeSyncResolve reads the choices for each draft: a draft name to its path choices.
func decodeSyncResolve(s string) (map[string]map[string]site.Side, error) {
	if s == "" {
		return nil, nil
	}
	var nested map[string]map[string]string
	if err := json.Unmarshal([]byte(s), &nested); err != nil {
		return nil, repo.ErrInvalid
	}
	out := make(map[string]map[string]site.Side, len(nested))
	for draft, paths := range nested {
		m := make(map[string]site.Side, len(paths))
		for p, side := range paths {
			sd, err := parseSide(side)
			if err != nil {
				return nil, err
			}
			m[p] = sd
		}
		out[draft] = m
	}
	return out, nil
}

// Publish squashes a draft onto the publish branch and deletes the draft, in one push. expectTip, when set, is the
// draft tip the caller read: a draft that has moved since is draftMoved, and nothing is published. On success Value
// is the new publish commit. A path that needs a choice is a conflict, with both versions in DetailJSON.
func Publish(dir, branch, prefix, username, token, draft, message, expectTip, resolveJSON, name, email string) *Reply {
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
	hash, err := content.Publish(context.Background(), st.s, st.snap, st.sch, draft, opts)
	if err != nil {
		var re *content.RulesError
		if errors.As(err, &re) {
			return rulesReply(re)
		}
		return failureReply(err)
	}
	return &Reply{Value: hash.String()}
}

// rulesReply refuses a publish whose draft breaks field rules, with each entry and its issues as the detail (ADR 0081).
func rulesReply(re *content.RulesError) *Reply {
	detail := wire.RulesFailed{Draft: re.Draft, Entries: []wire.RulesEntry{}}
	for _, e := range re.Entries {
		row := wire.RulesEntry{Collection: e.Ref.Collection, Path: e.Ref.Path, Title: e.Title, Issues: []wire.ValidationIssue{}}
		for _, is := range e.Issues {
			row.Issues = append(row.Issues, wire.ValidationIssue{Field: is.Field, Rule: is.Rule, Message: is.Message})
		}
		detail.Entries = append(detail.Entries, row)
	}
	return &Reply{Code: wire.CodeRulesFailed, Message: re.Error(), Draft: re.Draft, DetailJSON: encode(detail)}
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
