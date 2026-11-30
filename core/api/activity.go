package api

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// ActivityItem records a local operation without entry content or credentials.
type ActivityItem struct {
	ID     string    `json:"id"`
	SiteID string    `json:"siteId"`
	At     time.Time `json:"at"`
	Kind   string    `json:"kind"`
	Entry  *EntryRef `json:"entry,omitempty"`
	Draft  string    `json:"draft,omitempty"`
	Files  int       `json:"files,omitempty"`
}

// ActivityQuery filters and pages the device activity log.
type ActivityQuery struct {
	SiteID string `json:"siteId,omitempty"`
	Cursor string `json:"cursor,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}

// ActivityPage contains activity events and log availability.
type ActivityPage struct {
	Items      []ActivityItem `json:"items"`
	NextCursor string         `json:"nextCursor,omitempty"`
	Available  bool           `json:"available"`
}
type activityFile struct {
	Version int            `json:"version"`
	Items   []ActivityItem `json:"items"`
}

type activityCursor struct {
	Site string
	ID   string
}

// activityPath(): returns the full system path for activity.json
func (s *Service) activityPath() string {
	return filepath.Join(s.dataDir, "activity.json")
}

func (s *Service) loadActivity() (activityFile, error) {
	out := activityFile{
		Version: 1,
		Items:   []ActivityItem{},
	}
	data, err := os.ReadFile(s.activityPath())
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	if err = json.Unmarshal(data, &out); err != nil {
		return out, err
	}
	if out.Version != 1 {
		return out, fmt.Errorf("unknown activity version %d", out.Version)
	}
	return out, nil
}

func (s *Service) storeActivity(f activityFile) error {
	data, err := json.Marshal(f)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(s.dataDir, 0o700); err != nil {
		return err
	}
	file, err := os.CreateTemp(s.dataDir, ".activity-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	_, werr := file.Write(data)
	if err = errors.Join(werr, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), s.activityPath())
}

func (s *Service) recordActivity(siteID, kind string, entry *EntryRef, draft string, files int) {
	id, err := newSiteID()
	if err != nil {
		s.activityMu.Lock()
		s.activityUnavailable = true
		s.activityMu.Unlock()
		return
	}
	s.activityMu.Lock()
	defer s.activityMu.Unlock()
	s.mu.Lock()
	_, exists := s.sites[siteID]
	s.mu.Unlock()
	if !exists {
		return
	}
	f, err := s.loadActivity()
	if err != nil {
		s.activityUnavailable = true
		return
	}
	f.Items = append(
		f.Items,
		ActivityItem{
			ID:     id,
			SiteID: siteID,
			At:     s.now(),
			Kind:   kind,
			Entry:  entry,
			Draft:  draft,
			Files:  files,
		},
	)
	if len(f.Items) > 1000 {
		f.Items = f.Items[len(f.Items)-1000:]
	}
	if err := s.storeActivity(f); err != nil {
		s.activityUnavailable = true
	}
}

// ListActivity returns newest local events first.
func (s *Service) ListActivity(query ActivityQuery) (ActivityPage, error) {
	s.activityMu.Lock()
	defer s.activityMu.Unlock()
	f, err := s.loadActivity()
	if err != nil {
		return ActivityPage{Items: []ActivityItem{}, Available: false}, nil
	}
	s.mu.Lock()
	sites := make(map[string]bool, len(s.sites))
	for id := range s.sites {
		sites[id] = true
	}
	s.mu.Unlock()
	items := []ActivityItem{}
	for _, item := range f.Items {
		if sites[item.SiteID] && (query.SiteID == "" || item.SiteID == query.SiteID) {
			items = append(items, item)
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].At.Equal(items[j].At) {
			return items[i].ID > items[j].ID
		}
		return items[i].At.After(items[j].At)
	})

	if query.Cursor != "" {
		data, err := base64.RawURLEncoding.DecodeString(query.Cursor)
		if err != nil {
			return ActivityPage{}, fmt.Errorf("invalid activity cursor")
		}

		var cursor activityCursor
		if json.Unmarshal(data, &cursor) != nil || cursor.Site != query.SiteID {
			return ActivityPage{}, fmt.Errorf("invalid activity cursor")
		}
		index := -1
		for i, item := range items {
			if item.ID == cursor.ID {
				index = i
				break
			}
		}
		if index < 0 {
			return ActivityPage{}, fmt.Errorf("activity cursor expired")
		}
		items = items[index+1:]
	}
	limit := query.Limit
	if limit <= 0 {
		limit = 30
	}

	limit = min(limit, 100) // max 100 events in a call

	out := ActivityPage{
		Items:     items,
		Available: !s.activityUnavailable,
	}

	if len(items) > limit {
		out.Items = items[:limit]
		cursor, _ := json.Marshal(
			activityCursor{
				Site: query.SiteID,
				ID:   items[limit-1].ID,
			},
		)
		out.NextCursor = base64.RawURLEncoding.EncodeToString(cursor)
	}
	return out, nil
}

func (s *Service) forgetSiteActivity(siteID string) {
	s.activityMu.Lock()
	defer s.activityMu.Unlock()
	f, err := s.loadActivity()
	if err != nil {
		s.activityUnavailable = true
		return
	}
	kept := f.Items[:0]
	for _, item := range f.Items {
		if item.SiteID != siteID {
			kept = append(kept, item)
		}
	}
	f.Items = kept
	if err := s.storeActivity(f); err != nil {
		s.activityUnavailable = true
	}
}
