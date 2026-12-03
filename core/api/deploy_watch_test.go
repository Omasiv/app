package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/omasiv/app/core/hosts"
)

// A site with a build running is checked while the window is shown, the page is told each time,
// nothing is read while the window is hidden, and a page read right after a check uses the cache.
func TestDeployWatcherChecksABuildRunningOnlyWhileShown(t *testing.T) {
	s, site, shas := historySite(t, false)
	var hits atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"success": true, "result": []any{map[string]any{
			"id": "d1", "environment": "production", "created_on": "2026-11-21T10:00:00Z",
			"deployment_trigger": map[string]any{
				"type":     "github:push",
				"metadata": map[string]any{"commit_hash": shas[0]},
			},
			"latest_stage": map[string]any{"name": "build", "status": "active"},
		}}})
	}))
	t.Cleanup(api.Close)
	s.deployProviders = newDeployProviders(hosts.NewCloudflare(api.URL, nil))
	seedDeployToken(s, "tok", "acc")
	if err := s.LinkDeployHost(site.ID, DeployHostLink{Host: DeployHostCloudflare, AccountID: "acc", Project: "blog"}); err != nil {
		t.Fatal(err)
	}
	s.watch.every = time.Hour // only a show (or a wake) runs a pass in these checks
	var events atomic.Int32
	s.onDeploysChanged = func(id string) {
		if id == site.ID {
			events.Add(1)
		}
	}
	ctx := context.Background()
	// the page's own reads: a build is running, so the watcher now has the site
	if _, err := s.RefreshDeployStatus(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetDeployHistory(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	waitCount := func(c *atomic.Int32, n int32) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for c.Load() < n {
			if time.Now().After(deadline) {
				t.Fatalf("count = %d, want %d", c.Load(), n)
			}
			time.Sleep(5 * time.Millisecond)
		}
	}

	// shown: a check now, and the page is told
	before := hits.Load()
	s.SetWindowVisible(true)
	waitCount(&events, 1)
	if hits.Load() <= before {
		t.Fatalf("no host call on show")
	}

	// hidden: nothing is read
	s.SetWindowVisible(false)
	time.Sleep(100 * time.Millisecond)
	n := hits.Load()
	time.Sleep(100 * time.Millisecond)
	if hits.Load() != n {
		t.Fatalf("host called while hidden: %d -> %d", n, hits.Load())
	}

	// shown again: a second check, and a page read straight after uses the cache
	s.SetWindowVisible(true)
	waitCount(&events, 2)
	n = hits.Load()
	if _, err := s.GetDeployHistory(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	if hits.Load() != n {
		t.Fatalf("a page read right after a check went to the host")
	}
}
