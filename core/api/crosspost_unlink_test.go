package api

import (
	"context"
	"testing"
)

func TestUnlinkCrosspostRemovesOnlyTheLink(t *testing.T) {
	srv, _, s, site, _ := fediverseOn(t)
	ctx := context.Background()
	prev, _ := s.PreviewFediversePost(ctx, site.ID, helloRef)
	if _, err := s.PostEntryToFediverse(ctx, site.ID, helloRef, FediversePostInput{Text: prev.Text}); err != nil {
		t.Fatal(err)
	}
	pushHeld(t, s, site.ID)
	if err := s.UnlinkCrosspost(ctx, site.ID, helloRef, crossFediverse); err != nil {
		t.Fatal(err)
	}
	pushHeld(t, s, site.ID)
	// Every byte but the link's is as it was before posting.
	if got := onServer(t, srv, "main", helloPath); got != contentFiles[helloPath] {
		t.Fatalf("entry =\n%q\nwant\n%q", got, contentFiles[helloPath])
	}
	c, err := s.GetEntryCrosspost(ctx, site.ID, helloRef)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range c.Destinations {
		if d.ID == crossFediverse && (d.State != "ready" || d.Post != nil) {
			t.Fatalf("fediverse = %+v", d)
		}
	}
	if err := s.UnlinkCrosspost(ctx, site.ID, helloRef, crossFediverse); err == nil {
		t.Fatal("unlinking twice should say there is no link")
	}
}
