package housekeeping

import (
	"testing"
)

// analyzed runs Analyze with the default thresholds over feeds.
func analyzed(feeds []Feed) Report { return Analyze(feeds, DefaultParams(), now) }

func TestNewPlan_unknownSource(t *testing.T) {
	feeds := []Feed{feed("a", "A", "https://a.example/feed")}
	p, err := NewPlan("plan-1", now, []Request{
		{SourceID: "a", Action: ActionRemove, Reason: "old"},
		{SourceID: "ghost", Action: ActionRemove},
	}, feeds, analyzed(feeds))
	if err == nil {
		t.Fatal("want error for unknown source")
	}
	if p.ID != "" || len(p.Entries) != 0 {
		t.Fatalf("want zero plan on error, got %+v", p)
	}
}

func TestNewPlan_attachesEvidence(t *testing.T) {
	f := feed("a", "A", "https://a.example/feed")
	f.Newest = ago(400 * day)
	feeds := []Feed{f}
	rep := analyzed(feeds)

	p, err := NewPlan("plan-1", now, []Request{{SourceID: "a", Action: ActionRemove}}, feeds, rep)
	if err != nil {
		t.Fatal(err)
	}
	if p.Version != 1 || p.ID != "plan-1" || !p.CreatedAt.Equal(now) {
		t.Fatalf("plan header = %+v", p)
	}
	if len(p.Entries) != 1 {
		t.Fatalf("entries = %d", len(p.Entries))
	}
	e := p.Entries[0]
	if e.Title != "A" || e.URL != "https://a.example/feed" {
		t.Fatalf("entry title/url = %q %q", e.Title, e.URL)
	}
	if len(e.Findings) != 1 || e.Findings[0].Kind != KindStale {
		t.Fatalf("findings = %+v, want one stale finding", e.Findings)
	}
}

func TestNewPlan_staleOnlyIsReview(t *testing.T) {
	stale := feed("a", "A", "https://a.example/feed")
	stale.Newest = ago(400 * day)
	failing := feed("b", "B", "https://b.example/feed")
	failing.State.LastError = "HTTP 503"
	failing.State.FailingSince = ago(20 * day)
	failing.State.Failures = 5
	failing.Newest = ago(400 * day)
	feeds := []Feed{stale, failing}
	rep := analyzed(feeds)

	p, err := NewPlan("plan-1", now, []Request{
		{SourceID: "a", Action: ActionRemove},
		{SourceID: "b", Action: ActionRemove},
	}, feeds, rep)
	if err != nil {
		t.Fatal(err)
	}
	if !p.Entries[0].Review {
		t.Error("stale-only entry: Review = false, want true")
	}
	if p.Entries[1].Review {
		t.Error("entry backed by a failing finding: Review = true, want false")
	}
}

func TestNewPlan_replaceAddressNeedsMovedFindingAndAddress(t *testing.T) {
	moved := feed("a", "A", "https://a.example/feed")
	moved.State.MovedTo = "https://a2.example/feed"
	plain := feed("b", "B", "https://b.example/feed")
	feeds := []Feed{moved, plain}
	rep := analyzed(feeds)

	tests := []struct {
		name    string
		req     Request
		wantErr bool
	}{
		{"moved with address", Request{
			SourceID: "a", Action: ActionReplaceAddress,
			NewAddress: "https://a2.example/feed",
		}, false},
		{
			"moved without address",
			Request{SourceID: "a", Action: ActionReplaceAddress},
			true,
		},
		{"no moved finding", Request{
			SourceID: "b", Action: ActionReplaceAddress,
			NewAddress: "https://b2.example/feed",
		}, true},
		{"unknown action", Request{SourceID: "a", Action: Action("merge")}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewPlan("plan-1", now, []Request{tc.req}, feeds, rep)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestNewPlan_duplicateGroupKeepsOne(t *testing.T) {
	a := feed("a", "A", "https://a.example/feed")
	b := feed("b", "A", "https://www.a.example/feed/")
	c := feed("c", "A", "https://a.example/feed?utm_source=x")
	d := feed("d", "Other", "https://d.example/feed")
	feeds := []Feed{a, b, c, d}
	rep := analyzed(feeds)

	tests := []struct {
		name    string
		reqs    []Request
		wantErr bool
	}{
		{"remove one, keep another member", []Request{
			{SourceID: "a", Action: ActionRemove, Keep: "b"},
		}, false},
		{"remove one without keep", []Request{
			{SourceID: "a", Action: ActionRemove},
		}, true},
		{"keep outside the group", []Request{
			{SourceID: "a", Action: ActionRemove, Keep: "d"},
		}, true},
		{"keep is also removed", []Request{
			{SourceID: "a", Action: ActionRemove, Keep: "b"},
			{SourceID: "b", Action: ActionRemove, Keep: "a"},
		}, true},
		{"every member removed", []Request{
			{SourceID: "a", Action: ActionRemove, Keep: "b"},
			{SourceID: "b", Action: ActionRemove, Keep: "c"},
			{SourceID: "c", Action: ActionRemove, Keep: "a"},
		}, true},
		{"two removed, one kept", []Request{
			{SourceID: "a", Action: ActionRemove, Keep: "c"},
			{SourceID: "b", Action: ActionRemove, Keep: "c"},
		}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewPlan("plan-1", now, tc.reqs, feeds, rep)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestNewPlan_noFindingsIsReview(t *testing.T) {
	feeds := []Feed{feed("a", "A", "https://a.example/feed")}
	p, err := NewPlan("plan-1", now, []Request{{SourceID: "a", Action: ActionRemove}},
		feeds, analyzed(feeds))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Entries[0].Findings) != 0 {
		t.Fatalf("findings = %+v, want none", p.Entries[0].Findings)
	}
	if !p.Entries[0].Review {
		t.Error("entry with no findings: Review = false, want true")
	}
}

func TestRevalidate_keeperGoneIsProblem(t *testing.T) {
	a := feed("a", "A", "https://a.example/feed")
	b := feed("b", "A", "https://a.example/feed")
	c := feed("c", "A", "https://a.example/feed")
	feeds := []Feed{a, b, c}
	p, err := NewPlan("plan-1", now, []Request{
		{SourceID: "a", Action: ActionRemove, Keep: "b"},
	}, feeds, analyzed(feeds))
	if err != nil {
		t.Fatal(err)
	}
	// b is unsubscribed; a and c are still duplicates, so only the keeper check fails.
	feeds2 := []Feed{a, c}
	probs := p.Revalidate(feeds2, analyzed(feeds2))
	if len(probs) != 1 || probs[0].SourceID != "a" {
		t.Fatalf("problems = %+v, want one for a", probs)
	}
}

func TestRevalidate_duplicateNeedsKeeperInGroup(t *testing.T) {
	a := feed("a", "A", "https://a.example/feed")
	b := feed("b", "A", "https://a.example/feed")
	c := feed("c", "A", "https://a.example/feed")
	d := feed("d", "D", "https://d.example/feed")
	feeds := []Feed{a, b, c, d}
	rep := analyzed(feeds)
	dupFindings := findingsFor(rep, "a")

	entry := func(id, keep string) Entry {
		return Entry{
			Request:  Request{SourceID: id, Action: ActionRemove, Keep: keep},
			Findings: dupFindings,
		}
	}
	cases := []struct {
		name    string
		entries []Entry
		want    string // source with a problem
	}{
		{"empty keep", []Entry{entry("a", "")}, "a"},
		{"keep outside group", []Entry{entry("a", "d")}, "a"},
		{"keep removed by another entry", []Entry{entry("a", "b"), entry("b", "c")}, "a"},
		{"valid", []Entry{entry("a", "b")}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := Plan{Version: 1, ID: "p", Entries: tc.entries}
			probs := p.Revalidate(feeds, rep)
			if tc.want == "" {
				if len(probs) != 0 {
					t.Fatalf("problems = %+v, want none", probs)
				}
				return
			}
			found := false
			for _, pr := range probs {
				found = found || pr.SourceID == tc.want
			}
			if !found {
				t.Fatalf("problems = %+v, want one for %s", probs, tc.want)
			}
		})
	}
}

func TestRevalidate_recoveredFeedIsProblem(t *testing.T) {
	a := feed("a", "A", "https://a.example/feed")
	b := feed("b", "A", "https://a.example/feed")
	feeds := []Feed{a, b}
	p, err := NewPlan("plan-1", now, []Request{
		{SourceID: "a", Action: ActionRemove, Keep: "b"},
	}, feeds, analyzed(feeds))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("still duplicate", func(t *testing.T) {
		if probs := p.Revalidate(feeds, analyzed(feeds)); len(probs) != 0 {
			t.Fatalf("problems = %+v, want none", probs)
		}
	})

	t.Run("recovered: no longer duplicate", func(t *testing.T) {
		moved := feed("a", "A", "https://other.example/feed")
		feeds2 := []Feed{moved, b}
		probs := p.Revalidate(feeds2, analyzed(feeds2))
		if len(probs) != 1 || probs[0].SourceID != "a" {
			t.Fatalf("problems = %+v, want one for a", probs)
		}
	})

	t.Run("source gone", func(t *testing.T) {
		feeds2 := []Feed{b}
		probs := p.Revalidate(feeds2, analyzed(feeds2))
		if len(probs) != 1 || probs[0].SourceID != "a" {
			t.Fatalf("problems = %+v, want one for a", probs)
		}
	})

	t.Run("stale-only entry needs only the source", func(t *testing.T) {
		s := feed("s", "S", "https://s.example/feed")
		s.Newest = ago(400 * day)
		feeds3 := []Feed{s}
		ps, err := NewPlan("plan-2", now, []Request{{SourceID: "s", Action: ActionRemove}},
			feeds3, analyzed(feeds3))
		if err != nil {
			t.Fatal(err)
		}
		if probs := ps.Revalidate(feeds3, analyzed(feeds3)); len(probs) != 0 {
			t.Fatalf("problems = %+v, want none", probs)
		}
	})
}
