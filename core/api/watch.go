package api

import (
	"sync"
	"time"
)

// The watchers are the background checks of the deploy hosts and the feeds. They run only while
// the window is visible: the page says when it shows or hides (SetWindowVisible), and when the
// sync cadence changes (SetFeedCadence). The first visible state starts the one goroutine that
// runs them; until then nothing runs, so a session that never shows the window does no background
// work at all.

// defaultWatchEvery is how often the watcher looks at what it watches, at most. Each watcher has
// its own interval inside a tick.
const defaultWatchEvery = 20 * time.Second

// watchState is the watchers' settings, guarded by watchMu.
type watchState struct {
	mu      sync.Mutex
	visible bool
	// feedAuto is false for the manual cadence: no feed check runs on a timer.
	feedAuto  bool
	feedEvery time.Duration
	wake      chan struct{}
	once      sync.Once
	every     time.Duration // the tick interval; a test sets it before the first show
	// tick is what one pass of the watchers does beyond the deploy check; nil = nothing. A test may
	// count passes.
	tick func()
	// deployPending is, per site, which reads showed a build running (deploy_watch.go); history is
	// the last deploy history read per site.
	deployPending map[string]uint8
	history       map[string]cachedHistory
	// feedChecked is when the feeds were last asked for, by anyone; feedChecks counts the checks
	// the feed watcher itself started (feed_watch.go); feedFloor is the shortest gap between them.
	feedChecked time.Time
	feedChecks  int
	feedFloor   time.Duration
}

// SetWindowVisible tells the core whether the window is shown. Showing it runs one check now;
// hiding it stops the watchers' passes until it is shown again.
func (s *Service) SetWindowVisible(visible bool) {
	s.watch.mu.Lock()
	s.watch.visible = visible
	s.watch.mu.Unlock()
	if visible {
		s.watch.once.Do(s.startWatchers)
	}
	s.wakeWatchers()
}

// SetFeedCadence sets how often the feeds are checked while the window is shown: every
// everyMs milliseconds, or never when auto is false (the manual cadence).
func (s *Service) SetFeedCadence(everyMs int64, auto bool) {
	s.watch.mu.Lock()
	s.watch.feedAuto = auto
	s.watch.feedEvery = time.Duration(everyMs) * time.Millisecond
	s.watch.mu.Unlock()
	s.wakeWatchers()
}

// wakeWatchers asks the watcher to look again now, without waiting for its interval.
func (s *Service) wakeWatchers() {
	s.watch.mu.Lock()
	ch := s.watch.wake
	s.watch.mu.Unlock()
	if ch == nil {
		return // not started: nothing is waiting
	}
	select {
	case ch <- struct{}{}:
	default:
	}
}

// startWatchers starts the one goroutine that runs the watchers. It is started once.
func (s *Service) startWatchers() {
	s.watch.mu.Lock()
	s.watch.wake = make(chan struct{}, 1)
	if s.watch.every == 0 {
		s.watch.every = defaultWatchEvery
	}
	if s.watch.feedFloor == 0 {
		s.watch.feedFloor = feedMinEvery
	}
	s.watch.mu.Unlock()
	go s.runWatchers()
}

// runWatchers runs a pass while the window is visible, then waits for the interval or a wake.
// Hidden, it waits for a wake only, so it does no work until the window is shown.
func (s *Service) runWatchers() {
	for {
		s.watch.mu.Lock()
		visible, every, ch := s.watch.visible, s.watch.every, s.watch.wake
		s.watch.mu.Unlock()
		if !visible {
			<-ch
			continue
		}
		// a wake that arrived before this pass is served by it: drop it, or the pass runs twice
		select {
		case <-ch:
		default:
		}
		s.watchPass()
		t := time.NewTimer(every)
		select {
		case <-t.C:
		case <-ch:
			t.Stop()
		}
	}
}

// watchPass is one pass of the watchers: the deploy check for the sites with a build running, then
// whatever the tick hook adds (the feed check, from feed_watch.go, joins here too).
func (s *Service) watchPass() {
	s.watchDeploys()
	s.watchFeeds()
	s.watch.mu.Lock()
	tick := s.watch.tick
	s.watch.mu.Unlock()
	if tick != nil {
		tick()
	}
}
