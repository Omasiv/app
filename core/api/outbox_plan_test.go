package api

import (
	"context"
	"testing"
	"time"

	"github.com/omasiv/app/core/schema"
)

func TestPlanCrosspostCountsWhatIsLeftOut(t *testing.T) {
	_, _, _, s, site := crossSite(t, schema.BlueskyPostExplicit, schema.FediversePostExplicit)
	ctx := context.Background()
	// hello is posted on the fediverse already; crlf skips Bluesky; trip has a draft
	if _, err := s.PostEntryToFediverse(ctx, site.ID, helloRef, FediversePostInput{Text: "x"}); err != nil {
		t.Fatal(err)
	}
	e := open(t, s, site.ID, "posts", crlfRef.Path)
	d := save(t, s, site.ID, EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{
		"crosspost": map[string]any{"bluesky": false},
	}}).Draft
	if _, err := s.Publish(ctx, site.ID, d, PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	e = open(t, s, site.ID, "posts", tripRef.Path)
	save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Edited"}},
	)

	plan, err := s.PlanCrosspost(ctx, site.ID, []EntryRef{helloRef, crlfRef, tripRef}, nil)
	if err != nil {
		t.Fatal(err)
	}
	// hello: bluesky sends, fediverse posted. crlf: bluesky skipped, fediverse sends. trip: 2 drafts.
	if len(plan.Send) != 2 || plan.Posted != 1 || plan.Skipped != 1 || plan.Drafts != 2 {
		t.Fatalf("plan = %+v", plan)
	}
	if plan.Seconds != 1 || plan.Send[0].Text == "" || plan.Send[0].Title == "" {
		t.Fatalf("plan = %+v", plan)
	}
	// what the plan says is exactly what a send queues
	var in []OutboxItem
	for _, p := range plan.Send {
		in = append(in, OutboxItem{Ref: p.Ref, Dest: p.Dest, Title: p.Title})
	}
	st, err := s.EnqueueCrosspost(ctx, site.ID, in)
	if err != nil || st.Total != len(plan.Send) {
		t.Fatalf("queued %d, planned %d: %v", st.Total, len(plan.Send), err)
	}
	// The sender runs in the background and writes its queue into the site's folder: let it finish
	// before the test returns, or it races the temp directory's removal (fails on Linux CI).
	settle(t, s, site.ID)
}

func TestPlanCatchUpFindsWhatADestinationNeverGot(t *testing.T) {
	_, _, _, s, site := crossSite(t, schema.BlueskyPostOff, schema.FediversePostExplicit)
	ctx := context.Background()
	if _, err := s.PostEntryToFediverse(ctx, site.ID, helloRef, FediversePostInput{Text: "x"}); err != nil {
		t.Fatal(err)
	}
	plan, err := s.PlanCatchUp(ctx, site.ID, "fediverse")
	if err != nil {
		t.Fatal(err)
	}
	if plan.Posted != 1 || len(plan.Send) == 0 {
		t.Fatalf("plan = %+v", plan)
	}
	for _, p := range plan.Send {
		if p.Dest != "fediverse" || p.Ref.Path == helloRef.Path {
			t.Fatalf("catch up includes %+v", p)
		}
	}
	if _, err := s.PlanCatchUp(ctx, site.ID, "nope"); err == nil {
		t.Fatal("an unknown destination planned")
	}
}

func TestListCrosspostStatusShowsFailedAndQueued(t *testing.T) {
	_, _, masto, s, site := crossSite(t, schema.BlueskyPostOff, schema.FediversePostExplicit)
	ctx := context.Background()
	masto.RateLimitNext(100) // every post fails
	s.outboxRateWait = 10 * 60 * 1e9
	if _, err := s.EnqueueCrosspost(ctx, site.ID, items("fediverse", helloRef)); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 200; i++ {
		st, _ := s.GetOutbox(site.ID)
		if st.Jobs[0].State == JobRateLimited {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	got, err := s.ListCrosspostStatus(ctx, site.ID, "posts")
	if err != nil {
		t.Fatal(err)
	}
	var dest CrossDest
	for _, d := range got[helloRef.Path] {
		if d.ID == "fediverse" {
			dest = d
		}
	}
	if dest.Queued == "" {
		t.Fatalf("no Outbox word on %+v", got[helloRef.Path])
	}
	if len(got) < 2 {
		t.Fatalf("the list covers only %d entries", len(got))
	}
}

func TestListCrosspostStatusShowsASkipSavedInADraft(t *testing.T) {
	_, _, _, s, site := crossSite(t, schema.BlueskyPostExplicit, schema.FediversePostOff)
	e := open(t, s, site.ID, "posts", helloRef.Path)
	save(t, s, site.ID, EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{
		"crosspost": map[string]any{"bluesky": false},
	}})
	got, err := s.ListCrosspostStatus(context.Background(), site.ID, "posts")
	if err != nil {
		t.Fatal(err)
	}
	var skipped bool
	for _, d := range got[helloRef.Path] {
		if d.ID == "bluesky" {
			skipped = d.Skipped
		}
	}
	if !skipped {
		t.Fatalf("the draft's skip is not shown: %+v", got[helloRef.Path])
	}
}
