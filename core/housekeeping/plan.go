package housekeeping

import (
	"fmt"
	"regexp"
	"time"
)

// Action is what a plan entry does to its source.
type Action string

const (
	// ActionRemove unsubscribes the source.
	ActionRemove Action = "remove"
	// ActionReplaceAddress moves the subscription to Request.NewAddress.
	ActionReplaceAddress Action = "replace_address"
)

// planVersion is the on-disk version of Plan.
const planVersion = 1

var planIDPattern = regexp.MustCompile(`^[a-z0-9-]{1,64}$`)

// Request is one requested change to a subscribed source.
type Request struct {
	SourceID   string `json:"sourceID"`
	Action     Action `json:"action"`
	Reason     string `json:"reason,omitempty"`
	NewAddress string `json:"newAddress,omitempty"`
	// Keep is the source ID that remains when a duplicate is removed. It must be in the same
	// duplicate group and must not be removed by the same plan.
	Keep string `json:"keep,omitempty"`
}

// Entry is a Request with the evidence the report holds for its source.
type Entry struct {
	Request
	Title    string    `json:"title"`
	URL      string    `json:"url"`
	Findings []Finding `json:"findings"`
	// Review is true when the entry is backed only by a stale finding; the app leaves such
	// entries unchecked by default.
	Review bool `json:"review"`
}

// Plan is a reviewed set of changes, stored in the inbox until it is applied or dismissed.
type Plan struct {
	Version   int       `json:"version"`
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	Entries   []Entry   `json:"entries"`
}

// Problem is a plan entry that no longer holds against the current feeds and report.
type Problem struct {
	SourceID string `json:"sourceID"`
	Reason   string `json:"reason"`
}

// NewPlan builds a plan from requests. Every request must name a subscribed source; the
// whole plan is refused when one does not. Evidence is attached from the report's findings for
// each source. A duplicate removal must name a Keep in the same group that the plan does not
// remove, so a group is never emptied. A replace_address needs a moved finding and a NewAddress.
func NewPlan(id string, now time.Time, reqs []Request, feeds []Feed, rep Report) (Plan, error) {
	if !validPlanID(id) {
		return Plan{}, fmt.Errorf("housekeeping: invalid plan id %q", id)
	}
	byID := make(map[string]Feed, len(feeds))
	for _, f := range feeds {
		byID[f.Source.ID] = f
	}
	removed := make(map[string]bool)
	for _, r := range reqs {
		if r.Action == ActionRemove {
			removed[r.SourceID] = true
		}
	}

	entries := make([]Entry, 0, len(reqs))
	for _, r := range reqs {
		f, ok := byID[r.SourceID]
		if !ok {
			return Plan{}, fmt.Errorf("housekeeping: source %q is not subscribed", r.SourceID)
		}
		findings := findingsFor(rep, r.SourceID)
		switch r.Action {
		case ActionRemove:
			if dup := findKind(findings, KindDuplicate); dup != nil {
				if err := checkKeep(r, dup.Evidence.DuplicateOf, removed); err != nil {
					return Plan{}, err
				}
			}
		case ActionReplaceAddress:
			if findKind(findings, KindMoved) == nil {
				return Plan{}, fmt.Errorf(
					"housekeeping: source %q has no moved finding",
					r.SourceID,
				)
			}
			if r.NewAddress == "" {
				return Plan{}, fmt.Errorf(
					"housekeeping: replace_address for %q needs a new address",
					r.SourceID,
				)
			}
		default:
			return Plan{}, fmt.Errorf(
				"housekeeping: unknown action %q for %q",
				r.Action,
				r.SourceID,
			)
		}
		entries = append(entries, Entry{
			Request:  r,
			Title:    f.Source.Title,
			URL:      f.Source.URL,
			Findings: findings,
			Review:   reviewByDefault(findings),
		})
	}
	return Plan{Version: planVersion, ID: id, CreatedAt: now, Entries: entries}, nil
}

// Revalidate reports entries that no longer hold: the source is gone, a duplicate removal's
// keeper is no longer subscribed, or a finding that backed the entry (other than stale, which
// only needs the source to exist) is no longer in rep.
func (p Plan) Revalidate(feeds []Feed, rep Report) []Problem {
	subscribed := make(map[string]bool, len(feeds))
	for _, f := range feeds {
		subscribed[f.Source.ID] = true
	}
	var probs []Problem
	for _, e := range p.Entries {
		if !subscribed[e.SourceID] {
			probs = append(
				probs,
				Problem{SourceID: e.SourceID, Reason: "source is no longer subscribed"},
			)
			continue
		}
		if e.Action == ActionRemove && e.Keep != "" && !subscribed[e.Keep] {
			probs = append(probs, Problem{
				SourceID: e.SourceID,
				Reason:   fmt.Sprintf("keeper %q is no longer subscribed", e.Keep),
			})
			continue
		}
		current := findingsFor(rep, e.SourceID)
		if e.Action == ActionRemove && findKind(e.Findings, KindDuplicate) != nil {
			if dup := findKind(current, KindDuplicate); dup != nil {
				gone := removedBy(p, e)
				reason := keeperProblem(e, dup.Evidence.DuplicateOf, gone, subscribed)
				if reason != "" {
					probs = append(probs, Problem{SourceID: e.SourceID, Reason: reason})
					continue
				}
			}
		}
		for _, want := range e.Findings {
			if want.Kind == KindStale {
				continue
			}
			if findKind(current, want.Kind) == nil {
				probs = append(probs, Problem{
					SourceID: e.SourceID,
					Reason:   fmt.Sprintf("%s finding no longer holds", want.Kind),
				})
				break
			}
		}
	}
	return probs
}

// removedBy returns the source IDs that entries other than e remove.
func removedBy(p Plan, e Entry) map[string]bool {
	out := make(map[string]bool)
	for _, o := range p.Entries {
		if o.Action == ActionRemove && o.SourceID != e.SourceID {
			out[o.SourceID] = true
		}
	}
	return out
}

// keeperProblem explains why a duplicate removal's keeper is unusable now ("" = fine): it must
// be named, in the source's current duplicate group, still subscribed and not removed by
// another entry of the plan.
func keeperProblem(e Entry, group []string, removed, subscribed map[string]bool) string {
	switch {
	case e.Keep == "":
		return "removing a duplicate needs a source to keep"
	case !containsID(group, e.Keep):
		return fmt.Sprintf("keeper %q is not in the duplicate group", e.Keep)
	case !subscribed[e.Keep]:
		return fmt.Sprintf("keeper %q is no longer subscribed", e.Keep)
	case removed[e.Keep]:
		return fmt.Sprintf("keeper %q is removed by the same plan", e.Keep)
	}
	return ""
}

func containsID(ids []string, id string) bool {
	for _, g := range ids {
		if g == id {
			return true
		}
	}
	return false
}

// checkKeep requires keep to be in the duplicate group and not removed by the plan.
func checkKeep(r Request, group []string, removed map[string]bool) error {
	if r.Keep == "" {
		return fmt.Errorf("housekeeping: removing duplicate %q needs a keep", r.SourceID)
	}
	inGroup := false
	for _, g := range group {
		if g == r.Keep {
			inGroup = true
			break
		}
	}
	if !inGroup {
		return fmt.Errorf("housekeeping: keep %q is not in the duplicate group of %q",
			r.Keep, r.SourceID)
	}
	if removed[r.Keep] {
		return fmt.Errorf("housekeeping: keep %q is removed by the same plan", r.Keep)
	}
	return nil
}

func findingsFor(rep Report, id string) []Finding {
	var out []Finding
	for _, f := range rep.Findings {
		if f.SourceID == id {
			out = append(out, f)
		}
	}
	return out
}

func findKind(fs []Finding, k Kind) *Finding {
	for i := range fs {
		if fs[i].Kind == k {
			return &fs[i]
		}
	}
	return nil
}

// reviewByDefault reports whether an entry starts unchecked: only entries backed by a failing,
// moved or duplicate finding start checked. Stale-only and finding-less entries start unchecked.
func reviewByDefault(fs []Finding) bool {
	for _, f := range fs {
		switch f.Kind {
		case KindFailing, KindMoved, KindDuplicate:
			return false
		}
	}
	return true
}

func validPlanID(id string) bool { return planIDPattern.MatchString(id) }
