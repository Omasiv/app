// Package housekeeping analyses Reader subscriptions and their fetch state and reports
// findings: failing, moved, duplicate and stale sources. It is pure: the caller passes the
// subscriptions, their state and the current time, and nothing is fetched or written.
package housekeeping

import (
	"sort"
	"strings"
	"time"

	"github.com/webxsid/pressroom/core/reader"
)

// Kind names a check.
type Kind string

const (
	KindFailing   Kind = "failing"
	KindMoved     Kind = "moved"
	KindDuplicate Kind = "duplicate"
	KindStale     Kind = "stale"
)

// Feed is one subscription with what the device knows about it.
type Feed struct {
	Source reader.Source
	State  reader.SourceState
	// Unread is the number of unread posts in the source.
	Unread int
	// Newest is the publication date of the newest post; zero when there are none.
	Newest time.Time
}

// Params are the check thresholds.
type Params struct {
	// FailingAfter is how long a run of failed fetches must last before it is reported.
	FailingAfter time.Duration
	// StaleAfter is how old the newest post must be before a source is reported stale.
	StaleAfter time.Duration
}

// DefaultParams returns 14 days for failing and 12 months (365 days) for stale.
func DefaultParams() Params {
	return Params{FailingAfter: 14 * 24 * time.Hour, StaleAfter: 365 * 24 * time.Hour}
}

// Evidence is the machine-readable reason for a finding. Only the fields for its kind are set.
type Evidence struct {
	FailingSince *time.Time `json:"failingSince,omitempty"`
	Failures     int        `json:"failures,omitempty"`
	Status       int        `json:"status,omitempty"`
	Error        string     `json:"error,omitempty"`
	MovedTo      string     `json:"movedTo,omitempty"`
	NewestPost   *time.Time `json:"newestPost,omitempty"`
	DuplicateOf  []string   `json:"duplicateOf,omitempty"`
	Unread       int        `json:"unread,omitempty"`
	Paused       bool       `json:"paused,omitempty"`
}

// Finding is one check's result for one source.
type Finding struct {
	Kind     Kind     `json:"kind"`
	SourceID string   `json:"sourceID"`
	Title    string   `json:"title"`
	URL      string   `json:"url"`
	Evidence Evidence `json:"evidence"`
}

// Report is the output of Analyze.
type Report struct {
	GeneratedAt time.Time `json:"generatedAt"`
	// OldestFetch is the oldest LastFetch among the sources; zero when none was fetched.
	OldestFetch time.Time `json:"oldestFetch"`
	Findings    []Finding `json:"findings"`
}

// Analyze runs the four checks over the feeds. A source that has never been fetched (no last
// fetch, no newest post, no failure or move recorded) is never reported as failing or stale.
// Findings are ordered by kind, then title, then source ID.
func Analyze(feeds []Feed, p Params, now time.Time) Report {
	r := Report{GeneratedAt: now, Findings: make([]Finding, 0)}
	for _, f := range feeds {
		lf := f.State.LastFetch
		if !lf.IsZero() && (r.OldestFetch.IsZero() || lf.Before(r.OldestFetch)) {
			r.OldestFetch = lf
		}
	}

	for _, f := range feeds {
		if isFailing(f, p, now) {
			since := f.State.FailingSince
			r.add(f, KindFailing, Evidence{
				FailingSince: &since,
				Failures:     f.State.Failures,
				Status:       f.State.ErrorStatus,
				Error:        f.State.LastError,
			})
		}
		if f.State.MovedTo != "" {
			r.add(f, KindMoved, Evidence{MovedTo: f.State.MovedTo})
		}
		// A source with a recorded error is left to the failing check, not reported as stale.
		if !f.Newest.IsZero() && f.State.LastError == "" && now.Sub(f.Newest) > p.StaleAfter {
			newest := f.Newest
			r.add(f, KindStale, Evidence{NewestPost: &newest})
		}
	}

	for _, group := range duplicateGroups(feeds) {
		for _, i := range group {
			var others []string
			for _, j := range group {
				if j != i {
					others = append(others, feeds[j].Source.ID)
				}
			}
			ev := Evidence{DuplicateOf: others, Unread: feeds[i].Unread}
			if !feeds[i].Newest.IsZero() {
				newest := feeds[i].Newest
				ev.NewestPost = &newest
			}
			r.add(feeds[i], KindDuplicate, ev)
		}
	}

	sort.SliceStable(r.Findings, func(i, j int) bool {
		a, b := r.Findings[i], r.Findings[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		if a.Title != b.Title {
			return a.Title < b.Title
		}
		return a.SourceID < b.SourceID
	})
	return r
}

func (r *Report) add(f Feed, k Kind, ev Evidence) {
	ev.Paused = f.Source.Paused
	r.Findings = append(r.Findings, Finding{
		Kind:     k,
		SourceID: f.Source.ID,
		Title:    f.Source.Title,
		URL:      f.Source.URL,
		Evidence: ev,
	})
}

func isFailing(f Feed, p Params, now time.Time) bool {
	return f.State.LastError != "" && !f.State.FailingSince.IsZero() &&
		now.Sub(f.State.FailingSince) >= p.FailingAfter
}

// duplicateGroups returns groups (of two or more feed indexes) whose sources share a normalised
// address, or share a site and a title. Groups are merged transitively.
func duplicateGroups(feeds []Feed) [][]int {
	parent := make([]int, len(feeds))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		if parent[i] != i {
			parent[i] = find(parent[i])
		}
		return parent[i]
	}
	union := func(a, b int) { parent[find(a)] = find(b) }

	byKey := map[string]int{}
	link := func(key string, i int) {
		if j, ok := byKey[key]; ok {
			union(i, j)
		} else {
			byKey[key] = i
		}
	}
	for i, f := range feeds {
		link("addr\x00"+NormalizeAddress(f.Source.URL), i)
		title := strings.ToLower(strings.TrimSpace(f.Source.Title))
		if f.Source.SiteURL != "" && title != "" {
			link("site\x00"+NormalizeAddress(f.Source.SiteURL)+"\x00"+title, i)
		}
	}

	members := map[int][]int{}
	for i := range feeds {
		root := find(i)
		members[root] = append(members[root], i)
	}
	var groups [][]int
	for _, g := range members {
		if len(g) > 1 {
			sort.Ints(g)
			groups = append(groups, g)
		}
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i][0] < groups[j][0] })
	return groups
}
