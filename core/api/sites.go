package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// sitesFile holds the site list inside dataDir.
const sitesFile = "sites.json"

// sitesVersion is bumped when the file format changes incompatibly.
const sitesVersion = 1

type sitesDoc struct {
	Version int           `json:"version"`
	Sites   []SiteSummary `json:"sites"`
}

// loadSites reads the site list from dir. A missing file is an empty list.
func loadSites(dir string) (map[string]SiteSummary, error) {
	sites := map[string]SiteSummary{}
	b, err := os.ReadFile(filepath.Join(dir, sitesFile))
	if errors.Is(err, fs.ErrNotExist) {
		return sites, nil
	}
	if err != nil {
		return nil, fmt.Errorf("api: read site list: %w", err)
	}
	var doc sitesDoc
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("api: parse site list %s: %w", sitesFile, err)
	}
	if doc.Version > sitesVersion {
		return nil, fmt.Errorf("api: site list version %d is newer than this app supports (%d)", doc.Version, sitesVersion)
	}
	for _, s := range doc.Sites {
		sites[s.ID] = s
	}
	return sites, nil
}

// saveSites writes the site list to dir atomically: a temp file in the same
// folder, synced, then renamed over the old one, so a crash never leaves a
// half-written list.
func saveSites(dir string, sites map[string]SiteSummary) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("api: create data dir: %w", err)
	}
	b, err := json.MarshalIndent(sitesDoc{Version: sitesVersion, Sites: sortedSites(sites)}, "", "  ")
	if err != nil {
		return fmt.Errorf("api: encode site list: %w", err)
	}
	return writeFileAtomic(dir, sitesFile, append(b, '\n'), "site list")
}

// writeFileAtomic writes name inside dir: a temp file in the same folder,
// synced, then renamed over the old one. what names the file in errors.
func writeFileAtomic(dir, name string, data []byte, what string) error {
	tmp, err := os.CreateTemp(dir, name+".*.tmp")
	if err != nil {
		return fmt.Errorf("api: save %s: %w", what, err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // fails harmlessly once renamed
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("api: save %s: %w", what, err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("api: save %s: %w", what, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("api: save %s: %w", what, err)
	}
	if err := os.Rename(tmp.Name(), filepath.Join(dir, name)); err != nil {
		return fmt.Errorf("api: save %s: %w", what, err)
	}
	return nil
}

// sortedSites returns sites ordered by ID, so the file and ListSites are stable.
func sortedSites(sites map[string]SiteSummary) []SiteSummary {
	out := make([]SiteSummary, 0, len(sites))
	for _, s := range sites {
		if s.SaveHistory == "" {
			s.SaveHistory = SaveHistoryEach
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
