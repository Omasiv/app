package api

import (
	"context"
	"time"
)

// The feed watcher: while the window is shown and the sync cadence is not manual, the feeds are
// asked for once per cadence interval, at least feedMinEvery apart. RefreshFeeds itself decides
// which feeds are due, so a check here fetches only what is due. A check of any kind (the page's
// own refresh included) counts, so the watcher does not ask again straight after one.

// feedMinEvery is the shortest gap between two watcher checks, whatever the cadence says.
const feedMinEvery = 10 * time.Minute

// markFeedsChecked records that the feeds were asked for now.
func (s *Service) markFeedsChecked() {
	s.watch.mu.Lock()
	defer s.watch.mu.Unlock()
	s.watch.feedChecked = s.now()
}

// watchFeeds is the feed part of a pass: it checks the feeds when the cadence says it is due.
func (s *Service) watchFeeds() {
	s.watch.mu.Lock()
	gap := s.watch.feedEvery
	if s.watch.feedFloor > gap {
		gap = s.watch.feedFloor
	}
	due := s.watch.feedAuto && s.now().Sub(s.watch.feedChecked) >= gap
	if due {
		s.watch.feedChecks++
	}
	s.watch.mu.Unlock()
	if !due {
		return
	}
	res, err := s.RefreshFeeds(context.Background(), nil)
	if err != nil {
		return // offline or no feeds: the next check tries again
	}
	for _, r := range res {
		if r.Added > 0 || r.Error != "" {
			s.notifyFeeds()
			return
		}
	}
}

// notifyFeeds tells the app that a feed check brought new posts or left a feed in error.
func (s *Service) notifyFeeds() {
	if s.onFeedsChanged != nil {
		s.onFeedsChanged()
	}
}
