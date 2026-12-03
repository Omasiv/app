package api

import (
	"context"
	"sort"
	"time"
)

// The deploy watcher: while the window is shown, a site with a build running is checked again
// every pass (every watchEvery), and the page is told when it has. A site is marked pending when
// any deploy check or history read of it shows a build running, and is no longer watched once a
// check shows none.

// deployHistoryFresh is how old a read of a site's deploy history may be and still be served from
// the watcher's cache: a screen that opens right after a check reads the same host result again.
const deployHistoryFresh = 5 * time.Second

// cachedHistory is one site's last deploy history read.
type cachedHistory struct {
	at time.Time
	h  DeployHistory
}

// The two reads that can show a build running are kept apart, so one cannot clear the other's mark.
const (
	pendingByStatus uint8 = 1 << iota // the commit's deploy checks (RefreshDeployStatus)
	pendingByRuns                     // the host's build history (GetDeployHistory)
)

// setDeployPending records, for one read, whether a site has a build running.
func (s *Service) setDeployPending(siteID string, source uint8, pending bool) {
	s.watch.mu.Lock()
	defer s.watch.mu.Unlock()
	if s.watch.deployPending == nil {
		s.watch.deployPending = map[string]uint8{}
	}
	flags := s.watch.deployPending[siteID] &^ source
	if pending {
		flags |= source
	}
	if flags == 0 {
		delete(s.watch.deployPending, siteID)
	} else {
		s.watch.deployPending[siteID] = flags
	}
}

// cachedDeployHistory returns the site's history read when it is fresh enough to serve.
func (s *Service) cachedDeployHistory(siteID string) (DeployHistory, bool) {
	s.watch.mu.Lock()
	defer s.watch.mu.Unlock()
	c, ok := s.watch.history[siteID]
	if !ok || s.now().Sub(c.at) > deployHistoryFresh {
		return DeployHistory{}, false
	}
	return c.h, true
}

// storeDeployHistory keeps a site's history read for cachedDeployHistory.
func (s *Service) storeDeployHistory(siteID string, h DeployHistory) {
	s.watch.mu.Lock()
	defer s.watch.mu.Unlock()
	if s.watch.history == nil {
		s.watch.history = map[string]cachedHistory{}
	}
	s.watch.history[siteID] = cachedHistory{at: s.now(), h: h}
}

// anyRunPending reports whether a history read shows a build still running.
func anyRunPending(runs []DeployRun) bool {
	for _, r := range runs {
		if r.State == "pending" {
			return true
		}
	}
	return false
}

// watchDeploys is the deploy part of a pass: each site with a build running is checked, and the
// page is told about each one that could be read.
func (s *Service) watchDeploys() {
	s.watch.mu.Lock()
	ids := make([]string, 0, len(s.watch.deployPending))
	for id := range s.watch.deployPending {
		ids = append(ids, id)
	}
	s.watch.mu.Unlock()
	sort.Strings(ids)
	ctx := context.Background()
	for _, id := range ids {
		_, statusErr := s.RefreshDeployStatus(ctx, id)
		_, historyErr := s.GetDeployHistory(ctx, id)
		if statusErr == nil && historyErr == nil {
			s.notifyDeploys(id)
		}
	}
}

// notifyDeploys tells the app that a site's deploy status or history was read again.
func (s *Service) notifyDeploys(siteID string) {
	if s.onDeploysChanged != nil {
		s.onDeploysChanged(siteID)
	}
}
