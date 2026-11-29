package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/webxsid/pressroom/core/housekeeping"
	"github.com/webxsid/pressroom/core/reader"
)

var testNow = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

func gitCLI(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// fixture builds a data dir whose Reader clone holds two feeds: A is failing and moved, B is
// healthy with one post.
func fixture(t *testing.T) (dataDir string, srcs []reader.Source) {
	t.Helper()
	var buf bytes.Buffer
	err := reader.WriteOPML(&buf, "Subscriptions", []reader.Source{
		{Kind: reader.KindFeed, URL: "https://a.example/feed", Title: "A"},
		{Kind: reader.KindFeed, URL: "https://b.example/feed", Title: "B", Folder: "News"},
	})
	if err != nil {
		t.Fatal(err)
	}
	dataDir = t.TempDir()
	rdir := filepath.Join(dataDir, "reader")
	clone := filepath.Join(rdir, "repo")
	if err := os.MkdirAll(clone, 0o755); err != nil {
		t.Fatal(err)
	}
	gitCLI(t, clone, "init", "-b", "main")
	if err := os.WriteFile(filepath.Join(clone, "subscriptions.opml"), buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCLI(t, clone, "add", ".")
	gitCLI(t, clone, "commit", "-m", "seed")
	// The app reads the fetched tip, which a clone keeps as a remote-tracking ref.
	gitCLI(t, clone, "update-ref", "refs/remotes/origin/main", "HEAD")
	setting, _ := json.Marshal(
		map[string]any{"repoURL": "https://example.invalid/r.git", "branch": "main"},
	)
	if err := os.WriteFile(filepath.Join(rdir, "repo.json"), setting, 0o600); err != nil {
		t.Fatal(err)
	}
	srcs, err = reader.ReadOPML(bytes.NewReader(buf.Bytes()))
	if err != nil || len(srcs) != 2 {
		t.Fatalf("ReadOPML = %v, %v", srcs, err)
	}
	st := reader.NewStore(rdir)
	since := testNow.Add(-30 * 24 * time.Hour)
	if err := st.SetState(srcs[0].ID, reader.SourceState{
		LastFetch: testNow.Add(-time.Hour), LastError: "boom", FailingSince: since, Failures: 9,
		MovedTo: "https://a.example/new-feed",
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.SetState(srcs[1].ID, reader.SourceState{LastFetch: testNow.Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Merge(srcs[1].ID, []reader.Item{
		{ID: "1", SourceID: srcs[1].ID, Title: "p", Published: testNow.Add(-24 * time.Hour)},
	}); err != nil {
		t.Fatal(err)
	}
	return dataDir, srcs
}

func connect(t *testing.T, dataDir string) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	if _, err := newServer(dataDir, func() time.Time { return testNow }).Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).
		Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

func call(t *testing.T, cs *mcp.ClientSession, name string, args any) *mcp.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool %s: %v", name, err)
	}
	return res
}

// decode reads the structured content of a result into v.
func decode(t *testing.T, res *mcp.CallToolResult, v any) {
	t.Helper()
	if res.IsError {
		t.Fatalf("tool error: %+v", res.Content)
	}
	b, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("decode %s: %v", b, err)
	}
}

func TestHealthReport_returnsFindings(t *testing.T) {
	dataDir, srcs := fixture(t)
	cs := connect(t, dataDir)
	var rep housekeeping.Report
	decode(t, call(t, cs, "reader_health_report", map[string]any{}), &rep)
	kinds := map[housekeeping.Kind]string{}
	for _, f := range rep.Findings {
		kinds[f.Kind] = f.SourceID
	}
	if kinds[housekeeping.KindFailing] != srcs[0].ID ||
		kinds[housekeeping.KindMoved] != srcs[0].ID {
		t.Fatalf("findings = %+v", rep.Findings)
	}
	// A wider failing threshold drops the failing finding.
	decode(t, call(t, cs, "reader_health_report", map[string]any{"failingDays": 90}), &rep)
	for _, f := range rep.Findings {
		if f.Kind == housekeeping.KindFailing {
			t.Fatalf("failing finding with failingDays=90: %+v", f)
		}
	}
}

func TestListFeeds(t *testing.T) {
	dataDir, srcs := fixture(t)
	var out listOut
	decode(t, call(t, connect(t, dataDir), "list_reader_feeds", map[string]any{}), &out)
	if len(out.Feeds) != 2 {
		t.Fatalf("feeds = %+v", out.Feeds)
	}
	a, b := out.Feeds[0], out.Feeds[1]
	if a.ID != srcs[0].ID || a.LastError != "boom" || a.LastFetch == nil || a.NewestPost != nil {
		t.Fatalf("a = %+v", a)
	}
	if b.Folder != "News" || b.NewestPost == nil || b.Unread != 1 || b.Kind != "feed" {
		t.Fatalf("b = %+v", b)
	}
}

func movedRequest(srcs []reader.Source) map[string]any {
	return map[string]any{"entries": []map[string]any{{
		"sourceID": srcs[0].ID, "action": "replace_address", "reason": "moved",
		"newAddress": "https://a.example/new-feed",
	}}}
}

func TestCreatePlan_writesInboxFile(t *testing.T) {
	dataDir, srcs := fixture(t)
	var out planOut
	decode(t, call(t, connect(t, dataDir), "create_cleanup_plan", movedRequest(srcs)), &out)
	if out.PlanID == "" || !strings.Contains(out.Summary, "1 replace_address") {
		t.Fatalf("out = %+v", out)
	}
	p, err := housekeeping.ReadPlan(filepath.Join(dataDir, housekeeping.InboxDir), out.PlanID)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Entries) != 1 || p.Entries[0].SourceID != srcs[0].ID || !p.CreatedAt.Equal(testNow) {
		t.Fatalf("plan = %+v", p)
	}
}

func TestCreatePlan_unknownSourceIsToolError(t *testing.T) {
	dataDir, _ := fixture(t)
	res := call(t, connect(t, dataDir), "create_cleanup_plan", map[string]any{
		"entries": []map[string]any{{"sourceID": "nope", "action": "remove", "reason": "x"}},
	})
	if !res.IsError {
		t.Fatalf("want a tool error, got %+v", res)
	}
	if _, err := os.Stat(filepath.Join(dataDir, housekeeping.InboxDir)); !os.IsNotExist(err) {
		t.Fatalf("inbox exists after a rejected plan: %v", err)
	}
}

func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		if strings.HasPrefix(rel, housekeeping.InboxDir+string(filepath.Separator)) {
			return nil
		}
		b, err := os.ReadFile(p)
		out[rel] = fmt.Sprintf("%x", b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestServer_writesOnlyInbox(t *testing.T) {
	dataDir, srcs := fixture(t)
	cs := connect(t, dataDir)
	before := snapshot(t, dataDir)
	for _, c := range []struct {
		name    string
		args    any
		wantErr bool
	}{
		{"reader_health_report", map[string]any{}, false},
		{"list_reader_feeds", map[string]any{}, false},
		{"create_cleanup_plan", movedRequest(srcs), false},
		{"create_cleanup_plan", map[string]any{"entries": []map[string]any{
			{"sourceID": "nope", "action": "remove", "reason": "x"},
		}}, true},
	} {
		res := call(t, cs, c.name, c.args)
		if res.IsError != c.wantErr {
			t.Fatalf("%s IsError = %v, want %v: %+v", c.name, res.IsError, c.wantErr, res.Content)
		}
		if after := snapshot(t, dataDir); !reflect.DeepEqual(before, after) {
			t.Fatalf("%s changed files outside %s", c.name, housekeeping.InboxDir)
		}
	}
}
