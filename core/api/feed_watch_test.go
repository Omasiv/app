package api

import (
	"testing"
	"time"
)

// The feed watcher checks the feeds on the cadence while the window is shown, never again within
// the floor of the last check, and never under the manual cadence.
func TestFeedWatcherChecksOnTheCadenceOnlyWhileShown(t *testing.T) {
	s, _ := subscribed(t)
	s.watch.every = time.Hour // only a show (or a wake) runs a pass in these checks
	checks := func() int {
		s.watch.mu.Lock()
		defer s.watch.mu.Unlock()
		return s.watch.feedChecks
	}
	waitChecks := func(n int) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for checks() < n {
			if time.Now().After(deadline) {
				t.Fatalf("feed checks = %d, want %d", checks(), n)
			}
			time.Sleep(5 * time.Millisecond)
		}
		time.Sleep(50 * time.Millisecond) // let the pass finish
	}
	s.SetFeedCadence(60_000, true) // every minute: the 10-minute floor applies

	// hidden: no check
	time.Sleep(50 * time.Millisecond)
	if n := checks(); n != 0 {
		t.Fatalf("checks while hidden = %d", n)
	}

	// shown: one check
	s.SetWindowVisible(true)
	waitChecks(1)

	// shown again straight after: the floor has not passed
	s.SetWindowVisible(false)
	s.SetWindowVisible(true)
	time.Sleep(100 * time.Millisecond)
	if n := checks(); n != 1 {
		t.Fatalf("checks inside the floor = %d, want 1", n)
	}

	// the manual cadence: no timer checks, however long it has been
	s.SetFeedCadence(0, false)
	s.watch.mu.Lock()
	s.watch.feedChecked = time.Time{}
	s.watch.mu.Unlock()
	s.SetWindowVisible(false)
	s.SetWindowVisible(true)
	time.Sleep(100 * time.Millisecond)
	if n := checks(); n != 1 {
		t.Fatalf("checks under the manual cadence = %d, want 1", n)
	}
}
