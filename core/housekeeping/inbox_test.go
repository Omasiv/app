package housekeeping

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testPlan(t *testing.T, id string) Plan {
	t.Helper()
	feeds := []Feed{feed("a", "A", "https://a.example/feed")}
	p, err := NewPlan(id, now, []Request{{SourceID: "a", Action: ActionRemove, Reason: "x"}},
		feeds, analyzed(feeds))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestWriteReadPlan_roundTrip(t *testing.T) {
	dir := t.TempDir()
	p := testPlan(t, "plan-1")
	if err := WritePlan(dir, p); err != nil {
		t.Fatal(err)
	}
	got, err := ReadPlan(dir, "plan-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != 1 {
		t.Errorf("version = %d, want 1", got.Version)
	}
	if got.ID != p.ID || !got.CreatedAt.Equal(p.CreatedAt) || len(got.Entries) != 1 ||
		got.Entries[0].SourceID != "a" || got.Entries[0].Reason != "x" {
		t.Fatalf("round trip mismatch: %+v", got)
	}

	raw, err := os.ReadFile(filepath.Join(dir, "plan-1.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"version": 1`) {
		t.Fatalf("file has no version field: %s", raw)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("dir has %d entries, want only the plan file (temp files renamed)", len(entries))
	}
	info, err := os.Stat(filepath.Join(dir, "plan-1.json"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("file mode = %v, want 0600", info.Mode().Perm())
	}
}

func TestListPlans_skipsCorrupt(t *testing.T) {
	dir := t.TempDir()
	if err := WritePlan(dir, testPlan(t, "good")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "broken.json"), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	plans, err := ListPlans(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 1 || plans[0].ID != "good" {
		t.Fatalf("plans = %+v, want only good", plans)
	}
}

func TestReadPlan_rejectsPathLikeIDs(t *testing.T) {
	dir := t.TempDir()
	for _, id := range []string{"../escape", "a/b", "..", "", "UPPER", strings.Repeat("a", 65)} {
		if _, err := ReadPlan(dir, id); err == nil {
			t.Errorf("ReadPlan(%q): want error", id)
		}
		if err := WritePlan(dir, Plan{ID: id}); err == nil {
			t.Errorf("WritePlan(%q): want error", id)
		}
		if err := DeletePlan(dir, id); err == nil {
			t.Errorf("DeletePlan(%q): want error", id)
		}
	}
}
