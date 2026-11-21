package api

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

const linkStaleAfter = 7 * 24 * time.Hour

// linkResult is what the last external check learned about one URL.
type linkResult struct {
	Status  string    `json:"status"` // ok | broken | moved | unreachable | unknown
	Detail  string    `json:"detail"`
	To      string    `json:"to,omitempty"`
	Checked time.Time `json:"checked"`
}

// linkStore keeps one site's external link results and ignored URLs on this
// device, in <dataDir>/linkcache/<siteID>.json. Nothing is synced.
type linkStore struct {
	path string
	mu   sync.Mutex
}

type linkFile struct {
	Version int                   `json:"version"`
	Results map[string]linkResult `json:"results"`
	Ignored []string              `json:"ignored"`
}

// openLinkStore does not touch the disk until used.
func openLinkStore(dataDir, siteID string) *linkStore {
	return &linkStore{path: filepath.Join(dataDir, "linkcache", siteID+".json")}
}

func (l *linkStore) load() (linkFile, error) {
	f := linkFile{Version: 1, Results: map[string]linkResult{}}
	data, err := os.ReadFile(l.path)
	if errors.Is(err, fs.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return f, err
	}
	if err := json.Unmarshal(data, &f); err != nil {
		// A cache is disposable: a damaged one reads as empty and is rewritten
		// by the next check, instead of breaking the Health screen.
		return linkFile{Version: 1, Results: map[string]linkResult{}}, nil
	}
	if f.Results == nil {
		f.Results = map[string]linkResult{}
	}
	return f, nil
}

func (l *linkStore) save(f linkFile) error {
	f.Version = 1
	sort.Strings(f.Ignored)
	data, err := json.Marshal(f)
	if err != nil {
		return err
	}
	dir := filepath.Dir(l.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".link-*.tmp")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(data)
	cerr := tmp.Close()
	if err := errors.Join(werr, cerr); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := os.Rename(tmp.Name(), l.path); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return nil
}

// Results returns the cached results by URL and the ignored URLs.
func (l *linkStore) Results() (map[string]linkResult, map[string]bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	f, err := l.load()
	if err != nil {
		return nil, nil, err
	}
	ign := make(map[string]bool, len(f.Ignored))
	for _, u := range f.Ignored {
		ign[u] = true
	}
	return f.Results, ign, nil
}

func (l *linkStore) Put(url string, r linkResult) error {
	return l.PutAll(map[string]linkResult{url: r})
}

func (l *linkStore) PutAll(rs map[string]linkResult) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	f, err := l.load()
	if err != nil {
		return err
	}
	for u, r := range rs {
		f.Results[u] = r
	}
	return l.save(f)
}

func (l *linkStore) SetIgnored(url string, ignored bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	f, err := l.load()
	if err != nil {
		return err
	}
	kept := f.Ignored[:0]
	for _, u := range f.Ignored {
		if u != url {
			kept = append(kept, u)
		}
	}
	f.Ignored = kept
	if ignored {
		f.Ignored = append(f.Ignored, url)
	}
	return l.save(f)
}

// applyCache fills Status, Detail, To, Stale and Ignored on external links
// from the cache. Links with no result count in unchecked and are not listed;
// "ok" links are dropped; ignored links stay listed with Ignored set.
func applyCache(
	ext []Link,
	results map[string]linkResult,
	ignored map[string]bool,
	now time.Time,
) (listed []Link, unchecked int) {
	listed = []Link{}
	for _, l := range ext {
		r, ok := results[l.URL]
		if !ok {
			unchecked++
			continue
		}
		if r.Status == "ok" {
			continue
		}
		l.Status, l.Detail, l.To = r.Status, r.Detail, r.To
		l.Stale = now.Sub(r.Checked) > linkStaleAfter
		l.Ignored = ignored[l.URL]
		listed = append(listed, l)
	}
	return listed, unchecked
}

// linkStoreFor is the site's link store: always the same one, so its mutex
// serialises every writer.
func (s *Service) linkStoreFor(siteID string) *linkStore {
	s.mu.Lock()
	defer s.mu.Unlock()
	if st, ok := s.linkStores[siteID]; ok {
		return st
	}
	st := openLinkStore(s.dataDir, siteID)
	s.linkStores[siteID] = st
	return st
}
