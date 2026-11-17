package api

import (
	"context"
	"errors"
	"os"
	"testing"
)

func TestRemoveSite(t *testing.T) {
	_, url, s, site := contentSite(t)
	if _, err := s.ListEntries(site.ID, "posts"); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveSite(site.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.siteDir(site.ID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("clone left: %v", err)
	}
	if l, _ := s.ListSites(); len(l) != 0 {
		t.Fatalf("sites = %+v", l)
	}
	if _, err := s.ListEntries(site.ID, "posts"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("after removal: %v", err)
	}
	if err := s.RemoveSite(site.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("twice: %v", err)
	}
	// It survives a restart, and the repository can be added again.
	s2, err := New(s.dataDir, s.store, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if l, _ := s2.ListSites(); len(l) != 0 {
		t.Fatalf("after restart: %+v", l)
	}
	if _, err := s2.AddSite(context.Background(), url, "main", "", ""); err != nil {
		t.Fatalf("add again: %v", err)
	}
}

func TestRemovedSiteRepoIsNotUsed(t *testing.T) {
	_, _, s, site := contentSite(t)
	sr, err := s.openRepo(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveSite(site.ID); err != nil {
		t.Fatal(err)
	}
	if !sr.removed {
		t.Fatal("the held clone isn't marked removed")
	}
	if _, err := os.Stat(s.siteDir(site.ID)); !os.IsNotExist(err) {
		t.Fatalf("clone still there: %v", err)
	}
}
