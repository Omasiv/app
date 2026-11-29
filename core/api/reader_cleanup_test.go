package api

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/housekeeping"
	"github.com/webxsid/pressroom/core/reader"
)

// cleanupFixture subscribes to a feed and returns its source ID.
func cleanupSub(t *testing.T, s *Service, url, title, folder string) string {
	t.Helper()
	fs, err := s.Subscribe(
		context.Background(),
		SubscribeInput{Kind: "feed", URL: url, Title: title, Folder: folder},
	)
	if err != nil {
		t.Fatal(err)
	}
	return fs.ID
}

func cleanupState(t *testing.T, s *Service, id string, edit func(*reader.SourceState)) {
	t.Helper()
	st, err := s.feedStore().State(id)
	if err != nil {
		t.Fatal(err)
	}
	edit(&st)
	if err := s.feedStore().SetState(id, st); err != nil {
		t.Fatal(err)
	}
}

func makeFailing(t *testing.T, s *Service, id string) {
	cleanupState(t, s, id, func(st *reader.SourceState) {
		st.LastError, st.ErrorStatus, st.Failures = "gone", 404, 9
		st.FailingSince = s.now().Add(-30 * 24 * time.Hour)
	})
}

func writeCleanupPlan(t *testing.T, s *Service, id string, reqs ...housekeeping.Request) {
	t.Helper()
	feeds, err := s.cleanupFeeds()
	if err != nil {
		t.Fatal(err)
	}
	rep := housekeeping.Analyze(feeds, housekeeping.DefaultParams(), s.now())
	p, err := housekeeping.NewPlan(id, s.now(), reqs, feeds, rep)
	if err != nil {
		t.Fatal(err)
	}
	if err := housekeeping.WritePlan(s.cleanupInbox(), p); err != nil {
		t.Fatal(err)
	}
}

func rm(id string) housekeeping.Request {
	return housekeeping.Request{SourceID: id, Action: housekeeping.ActionRemove}
}

func subIDs(t *testing.T, s *Service) map[string]FeedSource {
	t.Helper()
	list, err := s.ListFeedSources()
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]FeedSource{}
	for _, f := range list {
		m[f.ID] = f
	}
	return m
}

func planExists(s *Service, id string) bool {
	_, err := os.Stat(filepath.Join(s.cleanupInbox(), id+".json"))
	return err == nil
}

func TestListPlans_skipsCorrupt(t *testing.T) {
	s, web := feedService(t)
	id := cleanupSub(t, s, web+"/feed.xml", "A", "")
	makeFailing(t, s, id)
	writeCleanupPlan(t, s, "good", rm(id))
	if err := os.WriteFile(filepath.Join(s.cleanupInbox(), "bad.json"), []byte("{nope"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := s.ListCleanupPlans()
	if err != nil || len(got) != 1 || got[0].ID != "good" || got[0].Entries != 1 {
		t.Fatalf("ListCleanupPlans = %+v, %v", got, err)
	}
}

func TestApplyCleanupPlan_revalidates(t *testing.T) {
	s, web := feedService(t)
	ctx := context.Background()
	id := cleanupSub(t, s, web+"/feed.xml", "Healthy", "")
	// A hand-edited plan that names a healthy feed as failing.
	p := housekeeping.Plan{
		Version: 1, ID: "forged", CreatedAt: s.now(),
		Entries: []housekeeping.Entry{{
			Request:  rm(id),
			Title:    "Healthy",
			Findings: []housekeeping.Finding{{Kind: housekeeping.KindFailing, SourceID: id}},
		}},
	}
	if err := housekeeping.WritePlan(s.cleanupInbox(), p); err != nil {
		t.Fatal(err)
	}
	v, err := s.GetCleanupPlan("forged")
	if err != nil || len(v.Entries) != 1 || v.Entries[0].Problem == "" {
		t.Fatalf("GetCleanupPlan = %+v, %v", v, err)
	}
	res, err := s.ApplyCleanupPlan(ctx, "forged", []string{id})
	if err != nil || res.Removed != 0 || len(res.Skipped) != 1 {
		t.Fatalf("Apply = %+v, %v", res, err)
	}
	if _, ok := subIDs(t, s)[id]; !ok {
		t.Fatal("a healthy feed was removed")
	}
	if planExists(s, "forged") {
		t.Fatal("a plan with only problem entries should be consumed")
	}
}

func TestApplyCleanupPlan_skipsStale(t *testing.T) {
	s, web := feedService(t)
	id := cleanupSub(t, s, web+"/feed.xml", "A", "")
	makeFailing(t, s, id)
	writeCleanupPlan(t, s, "p1", rm(id))
	cleanupState(t, s, id, func(st *reader.SourceState) { // it recovered
		st.LastError, st.ErrorStatus, st.Failures, st.FailingSince = "", 0, 0, time.Time{}
	})
	res, err := s.ApplyCleanupPlan(context.Background(), "p1", []string{id})
	if err != nil || res.Removed != 0 || len(res.Skipped) != 1 || res.Skipped[0].Reason == "" {
		t.Fatalf("Apply = %+v, %v", res, err)
	}
	if _, ok := subIDs(t, s)[id]; !ok {
		t.Fatal("recovered feed removed")
	}
}

func TestApplyCleanupPlan_removesAndForgets(t *testing.T) {
	s, web := feedService(t)
	id := cleanupSub(t, s, web+"/feed.xml", "A", "")
	makeFailing(t, s, id)
	writeCleanupPlan(t, s, "p1", rm(id))
	res, err := s.ApplyCleanupPlan(context.Background(), "p1", []string{id})
	if err != nil || res.Removed != 1 || len(res.Skipped) != 0 {
		t.Fatalf("Apply = %+v, %v", res, err)
	}
	if len(subIDs(t, s)) != 0 {
		t.Fatal("still subscribed")
	}
	if items, _ := s.feedStore().Items(id); len(items) != 0 {
		t.Fatalf("items kept: %d", len(items))
	}
}

func TestApplyCleanupPlan_replaceAddress(t *testing.T) {
	s, web := feedService(t)
	ctx := context.Background()
	old := cleanupSub(t, s, web+"/feed.xml", "", "Friends")
	if err := s.UpdateSubscription(ctx, old, "My Title", "Friends"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetFeedOptions(ctx, old, FeedOptions{Paused: true, Readable: true, EveryMinutes: 90}); err != nil {
		t.Fatal(err)
	}
	newAddr := web + "/feed.xml?moved=1"
	cleanupState(t, s, old, func(st *reader.SourceState) { st.MovedTo = newAddr })
	writeCleanupPlan(t, s, "p1", housekeeping.Request{
		SourceID: old, Action: housekeeping.ActionReplaceAddress, NewAddress: newAddr,
	})
	res, err := s.ApplyCleanupPlan(ctx, "p1", []string{old})
	if err != nil || res.Replaced != 1 || len(res.Skipped) != 0 {
		t.Fatalf("Apply = %+v, %v", res, err)
	}
	subs := subIDs(t, s)
	if _, ok := subs[old]; ok || len(subs) != 1 {
		t.Fatalf("old source remains: %+v", subs)
	}
	for _, f := range subs {
		if f.URL != newAddr || f.Title != "My Title" || f.Folder != "Friends" ||
			f.Options != (FeedOptions{Paused: true, Readable: true, EveryMinutes: 90}) {
			t.Fatalf("new source = %+v", f)
		}
	}
}

func TestApplyCleanupPlan_replaceAddressMovedAgain(t *testing.T) {
	s, web := feedService(t)
	ctx := context.Background()
	old := cleanupSub(t, s, web+"/feed.xml", "T", "")
	cleanupState(t, s, old, func(st *reader.SourceState) { st.MovedTo = web + "/feed.xml?a=1" })
	writeCleanupPlan(t, s, "p1", housekeeping.Request{
		SourceID: old, Action: housekeeping.ActionReplaceAddress, NewAddress: web + "/feed.xml?a=1",
	})
	cleanupState(t, s, old, func(st *reader.SourceState) { st.MovedTo = web + "/feed.xml?b=2" })
	res, err := s.ApplyCleanupPlan(ctx, "p1", []string{old})
	if err != nil || res.Replaced != 0 || len(res.Skipped) != 1 {
		t.Fatalf("Apply = %+v, %v", res, err)
	}
	if _, ok := subIDs(t, s)[old]; !ok || len(subIDs(t, s)) != 1 {
		t.Fatal("subscriptions changed")
	}
}

func TestApplyCleanupPlan_replaceAddressFailureKeepsOld(t *testing.T) {
	s, web := feedService(t)
	old := cleanupSub(t, s, web+"/feed.xml", "T", "")
	bad := web + "/page" // not a feed
	cleanupState(t, s, old, func(st *reader.SourceState) { st.MovedTo = bad })
	writeCleanupPlan(t, s, "p1", housekeeping.Request{
		SourceID: old, Action: housekeeping.ActionReplaceAddress, NewAddress: bad,
	})
	res, err := s.ApplyCleanupPlan(context.Background(), "p1", []string{old})
	if err != nil || res.Replaced != 0 || len(res.Skipped) != 1 {
		t.Fatalf("Apply = %+v, %v", res, err)
	}
	if _, ok := subIDs(t, s)[old]; !ok || len(subIDs(t, s)) != 1 {
		t.Fatal("old source should be untouched")
	}
	if !planExists(s, "p1") {
		t.Fatal("a failed entry should keep the plan")
	}
}

func TestApplyCleanupPlan_onlyCheckedIDs(t *testing.T) {
	s, web := feedService(t)
	a := cleanupSub(t, s, web+"/feed.xml", "A", "")
	b := cleanupSub(t, s, web+"/feed.xml?b=1", "B", "")
	c := cleanupSub(t, s, web+"/feed.xml?c=1", "C", "")
	keep := func(id string) housekeeping.Request {
		return housekeeping.Request{SourceID: id, Action: housekeeping.ActionRemove, Keep: c}
	}
	writeCleanupPlan(t, s, "p1", keep(a), keep(b))
	res, err := s.ApplyCleanupPlan(context.Background(), "p1", []string{a})
	if err != nil || res.Removed != 1 {
		t.Fatalf("Apply = %+v, %v", res, err)
	}
	subs := subIDs(t, s)
	if _, ok := subs[b]; !ok || len(subs) != 2 {
		t.Fatalf("subs = %+v", subs)
	}
	if !planExists(s, "p1") {
		t.Fatal("an unchecked entry should keep the plan")
	}
}

func TestApplyCleanupPlan_duplicateSourceIDHandledOnce(t *testing.T) {
	s, web := feedService(t)
	a := cleanupSub(t, s, web+"/feed.xml", "A", "")
	makeFailing(t, s, a)
	writeCleanupPlan(t, s, "p1", rm(a), rm(a))
	res, err := s.ApplyCleanupPlan(context.Background(), "p1", []string{a})
	if err != nil || res.Removed != 1 || len(res.Skipped) != 1 {
		t.Fatalf("Apply = %+v, %v", res, err)
	}
}

func TestApplyCleanupPlan_handEditedDuplicateGroupKeepsOne(t *testing.T) {
	s, web := feedService(t)
	a := cleanupSub(t, s, web+"/feed.xml", "A", "")
	b := cleanupSub(t, s, web+"/feed.xml?b=1", "B", "")
	feeds, err := s.cleanupFeeds()
	if err != nil {
		t.Fatal(err)
	}
	dup := housekeeping.Analyze(feeds, housekeeping.DefaultParams(), s.now()).Findings
	var fa, fb []housekeeping.Finding
	for _, f := range dup {
		if f.Kind != housekeeping.KindDuplicate {
			continue
		}
		if f.SourceID == a {
			fa = append(fa, f)
		} else if f.SourceID == b {
			fb = append(fb, f)
		}
	}
	if len(fa) == 0 || len(fb) == 0 {
		t.Fatalf("fixture is not a duplicate pair: %+v", dup)
	}
	p := housekeeping.Plan{
		Version:   1,
		ID:        "forged",
		CreatedAt: s.now(),
		Entries: []housekeeping.Entry{
			{Request: rm(a), Title: "A", Findings: fa},
			{Request: rm(b), Title: "B", Findings: fb},
		},
	}
	if err := housekeeping.WritePlan(s.cleanupInbox(), p); err != nil {
		t.Fatal(err)
	}
	res, err := s.ApplyCleanupPlan(context.Background(), "forged", []string{a, b})
	if err != nil || res.Removed != 0 || len(res.Skipped) != 2 {
		t.Fatalf("Apply = %+v, %v", res, err)
	}
	if len(subIDs(t, s)) != 2 {
		t.Fatal("a hand-edited duplicate pair emptied the group")
	}
}

func TestApplyCleanupPlan_consumesPlanWhenAllHandled(t *testing.T) {
	s, web := feedService(t)
	a := cleanupSub(t, s, web+"/feed.xml", "A", "")
	makeFailing(t, s, a)
	writeCleanupPlan(t, s, "p1", rm(a))
	if _, err := s.ApplyCleanupPlan(context.Background(), "p1", []string{a}); err != nil {
		t.Fatal(err)
	}
	if planExists(s, "p1") {
		t.Fatal("plan should be consumed")
	}
	if _, err := s.GetCleanupPlan("p1"); err == nil {
		t.Fatal("GetCleanupPlan on a consumed plan should fail")
	}
}

func TestDiscardCleanupPlan(t *testing.T) {
	s, web := feedService(t)
	a := cleanupSub(t, s, web+"/feed.xml", "A", "")
	makeFailing(t, s, a)
	writeCleanupPlan(t, s, "p1", rm(a))
	if err := s.DiscardCleanupPlan("p1"); err != nil {
		t.Fatal(err)
	}
	if planExists(s, "p1") || len(subIDs(t, s)) != 1 {
		t.Fatal("discard should delete only the plan")
	}
	if err := s.DiscardCleanupPlan("p1"); err == nil {
		t.Fatal("discarding twice should fail")
	}
}

func TestApplyCleanupPlan_skipsFeedThatRecoversBeforeItsApply(t *testing.T) {
	s, web := feedService(t)
	b := cleanupSub(t, s, web+"/feed.xml", "B", "")
	makeFailing(t, s, b)
	writeCleanupPlan(t, s, "p1", rm(b))
	// B recovers after the plan was checked, just before its own apply.
	hooked := false
	s.cleanupApplyHook = func(id string) {
		hooked = id == b
		cleanupState(t, s, b, func(st *reader.SourceState) {
			st.LastError, st.ErrorStatus, st.Failures, st.FailingSince = "", 0, 0, time.Time{}
		})
	}
	res, err := s.ApplyCleanupPlan(context.Background(), "p1", []string{b})
	if err != nil || res.Removed != 0 || len(res.Skipped) != 1 || res.Skipped[0].SourceID != b {
		t.Fatalf("Apply = %+v, %v", res, err)
	}
	if !hooked {
		t.Fatal("the hook did not run")
	}
	if _, ok := subIDs(t, s)[b]; !ok {
		t.Fatal("B recovered and must stay")
	}
}

func TestCleanupPlan_replaceAddressOntoExistingSubscription(t *testing.T) {
	s, web := feedService(t)
	ctx := context.Background()
	old := cleanupSub(t, s, web+"/feed.xml", "Old", "")
	newAddr := web + "/feed.xml?moved=1"
	other := cleanupSub(t, s, newAddr, "Other", "Keepers")
	cleanupState(t, s, old, func(st *reader.SourceState) { st.MovedTo = newAddr })
	writeCleanupPlan(t, s, "p1", housekeeping.Request{
		SourceID: old, Action: housekeeping.ActionReplaceAddress, NewAddress: newAddr,
	})
	v, err := s.GetCleanupPlan("p1")
	if err != nil || len(v.Entries) != 1 ||
		!strings.Contains(v.Entries[0].Problem, "already subscribed as") {
		t.Fatalf("Get = %+v, %v", v, err)
	}
	res, err := s.ApplyCleanupPlan(ctx, "p1", []string{old})
	if err != nil || res.Replaced != 0 || len(res.Skipped) != 1 {
		t.Fatalf("Apply = %+v, %v", res, err)
	}
	subs := subIDs(t, s)
	if _, ok := subs[old]; !ok || subs[other].Folder != "Keepers" || len(subs) != 2 {
		t.Fatalf("subscriptions changed: %+v", subs)
	}
}
