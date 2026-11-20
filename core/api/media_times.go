package api

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// Clones are shallow, so git can't say when a repository file was added. The
// app remembers when this device uploaded, replaced or edited one, which is
// enough for "newest first" on files it handled. Older files have no date.
// Object storage reports its own modified times.

func (s *Service) mediaTimesPath() string { return filepath.Join(s.dataDir, "media-times.json") }

// readMediaTimes is the file's content: site ID, then path, then time.
func (s *Service) readMediaTimes() map[string]map[string]time.Time {
	out := map[string]map[string]time.Time{}
	data, err := os.ReadFile(s.mediaTimesPath())
	if err != nil || json.Unmarshal(data, &out) != nil {
		return map[string]map[string]time.Time{}
	}
	return out
}

// noteMediaTime records now for path after a change that succeeded. It is a
// convenience: a failure to write it never fails the change.
func (s *Service) noteMediaTime(siteID, path string, changeErr error) {
	if changeErr != nil || path == "" {
		return
	}
	s.timesMu.Lock()
	defer s.timesMu.Unlock()
	all := s.readMediaTimes()
	if all[siteID] == nil {
		all[siteID] = map[string]time.Time{}
	}
	all[siteID][path] = s.now().UTC()
	data, err := json.Marshal(all)
	if err != nil || os.MkdirAll(s.dataDir, 0o700) != nil {
		return
	}
	tmp, err := os.CreateTemp(s.dataDir, ".media-times-*.tmp")
	if err != nil {
		return
	}
	defer os.Remove(tmp.Name())
	_, werr := tmp.Write(data)
	if errors.Join(werr, tmp.Close()) != nil {
		return
	}
	_ = os.Rename(tmp.Name(), s.mediaTimesPath())
}

// mediaTimesFor is the recorded times for one site.
func (s *Service) mediaTimesFor(siteID string) map[string]time.Time {
	s.timesMu.Lock()
	defer s.timesMu.Unlock()
	return s.readMediaTimes()[siteID]
}
