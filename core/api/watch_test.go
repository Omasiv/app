package api

import (
	"sync/atomic"
	"testing"
	"time"
)

// The watchers run only while the window is shown: a show runs a pass at once, a hide stops
// them, and a show again runs one pass at once, without waiting for the interval.
func TestWatchersRunOnlyWhileTheWindowIsShown(t *testing.T) {
	s := newService(t, t.TempDir())
	s.watch.every = time.Hour // only the wake can run a pass in these checks
	var passes atomic.Int32
	s.watch.tick = func() { passes.Add(1) }
	waitPasses := func(n int32) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for passes.Load() != n {
			if time.Now().After(deadline) {
				t.Fatalf("passes = %d, want %d", passes.Load(), n)
			}
			time.Sleep(5 * time.Millisecond)
		}
	}

	// hidden from the start: nothing runs
	time.Sleep(50 * time.Millisecond)
	if n := passes.Load(); n != 0 {
		t.Fatalf("passes before any show = %d", n)
	}

	s.SetWindowVisible(true)
	waitPasses(1) // one pass at once

	s.SetWindowVisible(false)
	time.Sleep(50 * time.Millisecond)
	if n := passes.Load(); n != 1 {
		t.Fatalf("passes while hidden = %d, want 1", n)
	}

	s.SetWindowVisible(true)
	waitPasses(2) // shown again: one pass, without waiting an hour
}
