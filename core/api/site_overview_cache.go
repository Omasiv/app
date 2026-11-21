package api

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// DeploySnapshot is the last successful host check for a site's published tip.
type DeploySnapshot struct {
	Status    DeployStatus `json:"status"`
	CheckedAt time.Time    `json:"checkedAt"`
}

type overviewCache struct {
	Version int             `json:"version"`
	Health  *HealthSnapshot `json:"health"`
	Deploy  *DeploySnapshot `json:"deploy"`
}

func (s *Service) overviewCachePath(siteID string) string {
	return filepath.Join(s.dataDir, "overview", siteID+".json")
}

// Callers hold overviewMu, after acquiring the site repository lock when needed.
func (s *Service) readOverviewCache(siteID string) (overviewCache, error) {
	out := overviewCache{Version: 1}
	data, err := os.ReadFile(s.overviewCachePath(siteID))
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	if json.Unmarshal(data, &out) != nil || out.Version != 1 {
		return overviewCache{Version: 1}, nil
	}
	return out, nil
}

func (s *Service) writeOverviewCache(siteID string, out overviewCache) error {
	data, err := json.Marshal(out)
	if err != nil {
		return err
	}
	file := s.overviewCachePath(siteID)
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(file), ".overview-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, writeErr := tmp.Write(data)
	if err := errors.Join(writeErr, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), file)
}
