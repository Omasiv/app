package housekeeping

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// InboxDir is the directory, under the Reader's data, that holds plan files.
const InboxDir = "cleanup-plans"

// WritePlan stores p as dir/<id>.json. The file is written to a temp file and renamed into
// place, so a reader never sees a partial plan.
func WritePlan(dir string, p Plan) error {
	if !validPlanID(p.ID) {
		return fmt.Errorf("housekeeping: invalid plan id %q", p.ID)
	}
	if p.Version == 0 {
		p.Version = planVersion
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return fmt.Errorf("housekeeping: encode plan: %w", err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("housekeeping: create inbox: %w", err)
	}
	tmp, err := os.CreateTemp(dir, p.ID+".tmp-*")
	if err != nil {
		return fmt.Errorf("housekeeping: create temp plan: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op once renamed
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return fmt.Errorf("housekeeping: chmod temp plan: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("housekeeping: write temp plan: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("housekeeping: sync temp plan: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("housekeeping: close temp plan: %w", err)
	}
	if err := os.Rename(tmpName, planPath(dir, p.ID)); err != nil {
		return fmt.Errorf("housekeeping: store plan: %w", err)
	}
	return nil
}

// ReadPlan loads the plan with the given ID from dir.
func ReadPlan(dir, id string) (Plan, error) {
	if !validPlanID(id) {
		return Plan{}, fmt.Errorf("housekeeping: invalid plan id %q", id)
	}
	data, err := os.ReadFile(planPath(dir, id))
	if err != nil {
		return Plan{}, fmt.Errorf("housekeeping: read plan %q: %w", id, err)
	}
	var p Plan
	if err := json.Unmarshal(data, &p); err != nil {
		return Plan{}, fmt.Errorf("housekeeping: decode plan %q: %w", id, err)
	}
	return p, nil
}

// ListPlans returns the plans in dir, oldest first. Files that cannot be read or decoded, or
// whose ID does not match the file name, are skipped. A missing directory is an empty inbox.
func ListPlans(dir string) ([]Plan, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("housekeeping: list inbox: %w", err)
	}
	var plans []Plan
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".json") {
			continue
		}
		id := strings.TrimSuffix(name, ".json")
		p, err := ReadPlan(dir, id)
		if err != nil || p.ID != id {
			continue
		}
		plans = append(plans, p)
	}
	sort.SliceStable(plans, func(i, j int) bool {
		if !plans[i].CreatedAt.Equal(plans[j].CreatedAt) {
			return plans[i].CreatedAt.Before(plans[j].CreatedAt)
		}
		return plans[i].ID < plans[j].ID
	})
	return plans, nil
}

// DeletePlan removes the plan with the given ID from dir.
func DeletePlan(dir, id string) error {
	if !validPlanID(id) {
		return fmt.Errorf("housekeeping: invalid plan id %q", id)
	}
	if err := os.Remove(planPath(dir, id)); err != nil {
		return fmt.Errorf("housekeeping: delete plan %q: %w", id, err)
	}
	return nil
}

func planPath(dir, id string) string { return filepath.Join(dir, id+".json") }
