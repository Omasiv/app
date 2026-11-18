package api

import (
	"testing"
	"time"
)

func TestOldDrafts(t *testing.T) {
	now := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	ago := func(d int) time.Time { return now.Add(-time.Duration(d) * 24 * time.Hour) }
	mk := func(name string, at time.Time, coll string) DraftSummary {
		return DraftSummary{Draft: DraftRef{Name: name, Rev: "r", Entry: EntryRef{Collection: coll, Path: name + ".md"}}, Title: "T " + name, Collection: coll, UpdatedAt: at}
	}
	ds := []DraftSummary{
		mk("d29", ago(29), "posts"), mk("d30", ago(30), "posts"), mk("d31", ago(31), "posts"),
		mk("d90", ago(90), "posts"), mk("zero", time.Time{}, "posts"), mk("loose", ago(40), ""),
	}
	got := oldDrafts(ds, now)
	if len(got) != 3 {
		t.Fatalf("got %d issues: %+v", len(got), got)
	}
	// oldest first: d90, loose (40), d31
	order := []string{"d90", "loose", "d31"}
	details := []string{"Last saved 90 days ago", "Last saved 40 days ago", "Last saved 31 days ago"}
	for i, g := range got {
		if g.Check != "draft" || g.Draft == nil || g.Draft.Name != order[i] || g.Detail != details[i] || g.Title != "T "+order[i] {
			t.Errorf("issue %d = %+v", i, g)
		}
	}
	if got[0].Ref == nil || got[0].Ref.Collection != "posts" {
		t.Errorf("collection draft ref = %+v", got[0].Ref)
	}
	if got[1].Ref != nil {
		t.Errorf("loose draft ref = %+v, want nil", got[1].Ref)
	}
	if e := oldDrafts(nil, now); e == nil || len(e) != 0 {
		t.Errorf("empty = %#v, want non-nil empty", e)
	}
}
