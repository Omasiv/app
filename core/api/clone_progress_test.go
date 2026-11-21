package api

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/secrets"
)

func TestCloneProgressLifecycle(t *testing.T) {
	_, remote := seed(t)
	s := newServiceWith(t, t.TempDir(), secrets.NewMemory())
	var events []CloneProgress
	site, err := s.AddSiteWithProgress(
		context.Background(),
		AddSiteRequest{OperationID: "request-1", RepoURL: remote, Branch: "main"},
		func(event CloneProgress) { events = append(events, event) },
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) < 4 || events[0].Phase != "validating" ||
		events[len(events)-1].Phase != "completed" ||
		events[len(events)-1].SiteID != site.ID {
		t.Fatalf("events = %+v", events)
	}
	for _, event := range events {
		if event.OperationID != "request-1" {
			t.Fatalf("wrong operation: %+v", event)
		}
	}
	events = nil
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = s.AddSiteWithProgress(
		ctx,
		AddSiteRequest{OperationID: "cancel", RepoURL: remote, Branch: "main"},
		func(event CloneProgress) { events = append(events, event) },
	)
	if err == nil || events[len(events)-1].Phase != "cancelled" {
		t.Fatalf("events=%+v, %v", events, err)
	}
}

func TestCloneProgressCancelRegistration(t *testing.T) {
	_, remote := seed(t)
	s := newServiceWith(t, t.TempDir(), secrets.NewMemory())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var terminal string
	_, err := s.AddSiteWithProgress(
		ctx,
		AddSiteRequest{OperationID: "cancel-register", RepoURL: remote, Branch: "main"},
		func(event CloneProgress) {
			terminal = event.Phase
			if event.Phase == "registering" {
				cancel()
			}
		},
	)
	if err == nil || terminal != "cancelled" {
		t.Fatalf("terminal=%s, err=%v", terminal, err)
	}
	sites, err := s.ListSites()
	if err != nil || len(sites) != 0 {
		t.Fatalf("sites=%+v, %v", sites, err)
	}
}

func TestCloneProgressIndependentOperations(t *testing.T) {
	_, remote := seed(t)
	s := newServiceWith(t, t.TempDir(), secrets.NewMemory())
	results := make(chan []CloneProgress, 2)
	for _, id := range []string{"first", "second"} {
		go func(id string) {
			var events []CloneProgress
			_, _ = s.AddSiteWithProgress(
				context.Background(),
				AddSiteRequest{OperationID: id, RepoURL: remote, Branch: "main"},
				func(event CloneProgress) { events = append(events, event) },
			)
			results <- events
		}(id)
	}
	completed, failed := 0, 0
	for range 2 {
		events := <-results
		if len(events) == 0 {
			t.Fatal("no progress")
		}
		for _, event := range events {
			if event.OperationID != events[0].OperationID {
				t.Fatal("mixed requests")
			}
		}
		switch events[len(events)-1].Phase {
		case "completed":
			completed++
		case "failed":
			failed++
		default:
			t.Fatalf("events=%+v", events)
		}
	}
	if completed != 1 || failed != 1 {
		t.Fatalf("completed=%d failed=%d", completed, failed)
	}
}

func TestAddSiteNameOverridesTheRepositoryName(t *testing.T) {
	_, remote := seed(t)
	s := newServiceWith(t, t.TempDir(), secrets.NewMemory())
	site, err := s.AddSiteWithProgress(
		context.Background(),
		AddSiteRequest{RepoURL: remote, Branch: "main", Name: "  Garden Notes "},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if site.Name != "Garden Notes" {
		t.Fatalf("name = %q", site.Name)
	}
}

func TestAddFailuresAreTagged(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"not installed", &notInstalledError{repo: "a/b", installURL: "https://github.com/apps/x/installations/new", err: ErrAuth}, " [add:not-installed:https://github.com/apps/x/installations/new]"},
		{"auth", fmt.Errorf("clone: %w", ErrAuth), " [add:auth]"},
		{"folder", fmt.Errorf("add site: %w: %w", ErrNotFound, errFolderMissing), " [add:folder]"},
	} {
		got := tagAddFailure(tc.err).Error()
		if !strings.HasSuffix(got, tc.want) {
			t.Errorf("%s: %q does not end with %q", tc.name, got, tc.want)
		}
	}
	if err := fmt.Errorf("odd"); tagAddFailure(err) != err {
		t.Error("an unknown failure is left alone")
	}
	if tagAddFailure(context.Canceled) != context.Canceled {
		t.Error("a cancel is left alone")
	}
	if tagAddFailure(nil) != nil {
		t.Error("nil stays nil")
	}
}
