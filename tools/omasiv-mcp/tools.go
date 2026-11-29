package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"sort"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/webxsid/pressroom/core/housekeeping"
)

const readOnlyNote = "Nothing is changed. "

const (
	healthDesc = readOnlyNote + "Reads the Reader's subscriptions and reports findings: failing " +
		"(fetches keep failing), moved (permanent redirect), duplicate and stale. Uses the last " +
		"fetch results the app stored; it never fetches. Stale evidence alone is not a reason " +
		"to remove a feed: a quiet feed may be fine."
	listDesc = readOnlyNote + "Lists the Reader's subscriptions with folder, last fetch, last " +
		"error, newest post and unread count."
	planDesc = "Nothing is changed in the Reader except writing a cleanup plan file for the " +
		"person to review in the app. Entries are validated against the current feeds and " +
		"report; any invalid entry rejects the whole plan and nothing is written. Actions: " +
		"remove (a duplicate needs keep, the source ID to keep) and replace_address (needs a " +
		"moved finding and newAddress). Stale evidence alone is not a reason to remove a feed."
)

type healthIn struct {
	FailingDays int `json:"failingDays,omitempty" jsonschema:"days a failing run must last (default 14)"`
	StaleDays   int `json:"staleDays,omitempty"   jsonschema:"days since the newest post (default 365)"`
}

type feedInfo struct {
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	URL        string     `json:"url"`
	Kind       string     `json:"kind"`
	Folder     string     `json:"folder,omitempty"`
	Paused     bool       `json:"paused"`
	LastFetch  *time.Time `json:"lastFetch,omitempty"`
	LastError  string     `json:"lastError,omitempty"`
	NewestPost *time.Time `json:"newestPost,omitempty"`
	Unread     int        `json:"unread"`
}

type listIn struct{}

type listOut struct {
	Feeds []feedInfo `json:"feeds"`
}

type entryIn struct {
	SourceID   string `json:"sourceID"`
	Action     string `json:"action"               jsonschema:"remove or replace_address"`
	Reason     string `json:"reason"`
	NewAddress string `json:"newAddress,omitempty"`
	Keep       string `json:"keep,omitempty"       jsonschema:"for a duplicate remove: the source ID to keep"`
}

type planIn struct {
	Entries []entryIn `json:"entries"`
}

type planOut struct {
	PlanID  string `json:"planID"`
	Summary string `json:"summary"`
}

func newServer(dataDir string, now func() time.Time) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: appName, Version: "0.1.0"}, nil)

	mcp.AddTool(s, &mcp.Tool{Name: "reader_health_report", Description: healthDesc},
		func(ctx context.Context, _ *mcp.CallToolRequest, in healthIn,
		) (*mcp.CallToolResult, housekeeping.Report, error) {
			p := housekeeping.DefaultParams()
			if in.FailingDays > 0 {
				p.FailingAfter = time.Duration(in.FailingDays) * 24 * time.Hour
			}
			if in.StaleDays > 0 {
				p.StaleAfter = time.Duration(in.StaleDays) * 24 * time.Hour
			}
			feeds, err := housekeeping.LoadFeeds(dataDir)
			if err != nil {
				return nil, housekeeping.Report{}, err
			}
			return nil, housekeeping.Analyze(feeds, p, now()), nil
		})

	mcp.AddTool(s, &mcp.Tool{Name: "list_reader_feeds", Description: listDesc},
		func(ctx context.Context, _ *mcp.CallToolRequest, _ listIn,
		) (*mcp.CallToolResult, listOut, error) {
			feeds, err := housekeeping.LoadFeeds(dataDir)
			if err != nil {
				return nil, listOut{}, err
			}
			out := listOut{Feeds: make([]feedInfo, 0, len(feeds))}
			for _, f := range feeds {
				out.Feeds = append(out.Feeds, feedInfo{
					ID: f.Source.ID, Title: f.Source.Title, URL: f.Source.URL,
					Kind: string(f.Source.Kind), Folder: f.Source.Folder, Paused: f.Source.Paused,
					LastFetch: timePtr(f.State.LastFetch), LastError: f.State.LastError,
					NewestPost: timePtr(f.Newest), Unread: f.Unread,
				})
			}
			return nil, out, nil
		})

	mcp.AddTool(s, &mcp.Tool{Name: "create_cleanup_plan", Description: planDesc},
		func(ctx context.Context, _ *mcp.CallToolRequest, in planIn,
		) (*mcp.CallToolResult, planOut, error) {
			feeds, err := housekeeping.LoadFeeds(dataDir)
			if err != nil {
				return nil, planOut{}, err
			}
			t := now()
			rep := housekeeping.Analyze(feeds, housekeeping.DefaultParams(), t)
			reqs := make([]housekeeping.Request, 0, len(in.Entries))
			for _, e := range in.Entries {
				reqs = append(reqs, housekeeping.Request{
					SourceID: e.SourceID, Action: housekeeping.Action(e.Action),
					Reason: e.Reason, NewAddress: e.NewAddress, Keep: e.Keep,
				})
			}
			id, err := newPlanID(t)
			if err != nil {
				return nil, planOut{}, err
			}
			plan, err := housekeeping.NewPlan(id, t, reqs, feeds, rep)
			if err != nil {
				return nil, planOut{}, err
			}
			if err := housekeeping.WritePlan(filepath.Join(dataDir, housekeeping.InboxDir), plan); err != nil {
				return nil, planOut{}, err
			}
			return nil, planOut{PlanID: id, Summary: summarize(plan)}, nil
		})
	return s
}

func timePtr(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// newPlanID is a UTC time stamp plus four random bytes, matching ^[a-z0-9-]{1,64}$.
func newPlanID(now time.Time) (string, error) {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("plan id: %w", err)
	}
	return now.UTC().Format("20060102-150405") + "-" + hex.EncodeToString(b[:]), nil
}

func summarize(p housekeeping.Plan) string {
	counts := map[housekeeping.Action]int{}
	review := 0
	for _, e := range p.Entries {
		counts[e.Action]++
		if e.Review {
			review++
		}
	}
	actions := make([]string, 0, len(counts))
	for a := range counts {
		actions = append(actions, string(a))
	}
	sort.Strings(actions)
	s := fmt.Sprintf("Plan %s: %d entries", p.ID, len(p.Entries))
	for _, a := range actions {
		s += fmt.Sprintf(", %d %s", counts[housekeeping.Action(a)], a)
	}
	return s + fmt.Sprintf("; %d marked for review", review)
}
