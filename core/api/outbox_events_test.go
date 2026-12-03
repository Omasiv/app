package api

import (
	"context"
	"testing"

	"github.com/omasiv/app/core/schema"
)

// The app is told when a site's Outbox changes: a job is queued, a send changes its state, and
// the run starts and ends. A read announces nothing.
func TestOutboxChangesAreAnnounced(t *testing.T) {
	_, _, _, s, site := crossSite(t, schema.BlueskyPostOff, schema.FediversePostExplicit)
	ctx := context.Background()
	var announced []string
	s.onOutboxChanged = func(id string) { announced = append(announced, id) }

	if _, err := s.EnqueueCrosspost(ctx, site.ID, items("fediverse", helloRef)); err != nil {
		t.Fatal(err)
	}
	st := settle(t, s, site.ID)
	if got := byState(st); got[JobPosted] != 1 {
		t.Fatalf("states = %v", got)
	}
	// queued, started, sent, and ended: at least four changes
	if len(announced) < 4 {
		t.Fatalf("announced %v, want at least four changes", announced)
	}
	for _, id := range announced {
		if id != site.ID {
			t.Fatalf("announced site %q, want %q", id, site.ID)
		}
	}

	n := len(announced)
	if _, err := s.GetOutbox(site.ID); err != nil {
		t.Fatal(err)
	}
	if len(announced) != n {
		t.Fatalf("a read announced a change: %v", announced)
	}
}
