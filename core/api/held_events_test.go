package api

import (
	"context"
	"testing"
)

// The app is told which site's held changes may have moved when the core writes them, pushes
// them, or fetches a change from the host: each of those announces the site once, and a read
// announces nothing.
func TestHeldChangesAreAnnounced(t *testing.T) {
	_, url, s, site := contentSite(t)
	ctx := context.Background()
	var announced []string
	s.onHeldChanged = func(id string) { announced = append(announced, id) }

	e := open(t, s, site.ID, "posts", helloPath)
	if _, err := s.SaveDirect(
		ctx,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Direct"}},
	); err != nil {
		t.Fatal(err)
	}
	if len(announced) == 0 || announced[len(announced)-1] != site.ID {
		t.Fatalf("after a direct save: announced %v", announced)
	}

	n := len(announced)
	if _, err := s.ListHeld(site.ID); err != nil {
		t.Fatal(err)
	}
	if len(announced) != n {
		t.Fatalf("a read announced a change: %v", announced)
	}

	pushHeld(t, s, site.ID)
	if len(announced) <= n || announced[len(announced)-1] != site.ID {
		t.Fatalf("after a push: announced %v", announced)
	}

	n = len(announced)
	other := otherDevice(t, url)
	if _, err := other.CommitToMain(ctx, gitChangeOn(t, other, helloPath, "---\ntitle: Theirs\n---\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Sync(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	if len(announced) <= n || announced[len(announced)-1] != site.ID {
		t.Fatalf("after a sync that fetched: announced %v", announced)
	}
}
