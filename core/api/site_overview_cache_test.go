package api

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"testing"

	"github.com/webxsid/pressroom/core/secrets"
)

func TestSiteOverviewPersistsHealth(t *testing.T) {
	s, site, _, _ := mediaSite(t, repoMediaYAML, nil)
	report, err := s.CheckHealth(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := New(s.dataDir, secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	overview, err := reopened.SiteOverview(site.ID)
	if err != nil || overview.Health == nil || overview.Health.Issues != len(report.Issues) {
		t.Fatalf("overview = %+v, %v", overview, err)
	}
}

func TestSiteOverviewDraftAndStaleHealth(t *testing.T) {
	s, site, _, _ := mediaSite(t, repoMediaYAML, nil)
	_, err := s.CheckHealth(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	entry := open(t, s, site.ID, "posts", helloPath)
	body := "Updated body."
	draft := save(t, s, site.ID, EntryEdit{Ref: entry.Ref, Base: entry.Base, Body: &body})
	got, err := s.SiteOverview(site.ID)
	if err != nil || got.DraftCount != 1 || got.ConflictCount != 0 {
		t.Fatalf("overview=%+v, %v", got, err)
	}
	if _, err = s.Publish(context.Background(), site.ID, draft.Draft, PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	got, err = s.SiteOverview(site.ID)
	if err != nil || got.DraftCount != 0 || got.Health == nil || got.Health.Rev == got.Rev {
		t.Fatalf("overview=%+v, %v", got, err)
	}
	if err = s.RemoveSite(site.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(s.overviewCachePath(site.ID)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("cache remains: %v", err)
	}
}

func TestSiteOverviewConflict(t *testing.T) {
	_, remote, s, site := contentSite(t)
	editHello(t, s, site.ID, "Mine")
	other := otherDevice(t, remote)
	ctx := context.Background()
	if _, err := other.CommitToMain(ctx, gitChangeOn(t, other, helloPath, "---\ntitle: Theirs\n---\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Sync(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	got, err := s.SiteOverview(site.ID)
	if err != nil || got.DraftCount != 1 || got.ConflictCount != 1 {
		t.Fatalf("overview=%+v, %v", got, err)
	}
}

func TestSiteOverviewDeployHistory(t *testing.T) {
	s, site, revisions := historySite(t, false)
	ctx := context.Background()
	if _, err := s.DeployStatus(ctx, site.ID, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeployStatus(ctx, site.ID, revisions[1]); err != nil {
		t.Fatal(err)
	}
	got, err := s.SiteOverview(site.ID)
	if err != nil || got.Deploy == nil || got.Deploy.Status.Rev != revisions[0] {
		t.Fatalf("overview=%+v, %v", got, err)
	}
}
