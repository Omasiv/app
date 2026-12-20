package reader

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// SourceState is what the device knows about a source's last fetch.
type SourceState struct {
	Validators
	LastFetch time.Time `json:"lastFetch,omitempty"`
	// FirstFetchCutoff excludes older posts omitted by the initial back-catalogue limit.
	FirstFetchCutoff time.Time `json:"firstFetchCutoff,omitempty"`
	// LastError is why the last fetch failed; "" = it worked. ErrorStatus is the HTTP status when there was one.
	LastError   string `json:"lastError,omitempty"`
	ErrorStatus int    `json:"errorStatus,omitempty"`
	// FailingSince is when the run of failed fetches began; zero = not failing. Failures counts them.
	FailingSince time.Time `json:"failingSince,omitempty"`
	Failures     int       `json:"failures,omitempty"`
	// MovedTo is the address a permanent (301/308) redirect led to; "" = not moved.
	MovedTo string `json:"movedTo,omitempty"`
	// Site is the page the feed says it belongs to.
	Site string `json:"site,omitempty"`
	// Icon is the address of the site's icon, and IconAt is when it was looked for (ADR 0152).
	Icon   string    `json:"icon,omitempty"`
	IconAt time.Time `json:"iconAt,omitzero"`
}

// ReadState is a source's read marks (ADR 0042): published at or before UpTo = read unless in Unread;
// later = unread unless in Read.
type ReadState struct {
	UpTo   time.Time `json:"upTo,omitempty"`
	Read   []string  `json:"read,omitempty"`
	Unread []string  `json:"unread,omitempty"`
}

// IsRead reports whether an item is read.
func (r ReadState) IsRead(it Item) bool {
	if contains(r.Read, it.ID) {
		return true
	}
	if contains(r.Unread, it.ID) {
		return false
	}
	return !r.UpTo.IsZero() && !it.Published.After(r.UpTo)
}

func contains(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

func without(ids []string, id string) []string {
	out := ids[:0:0]
	for _, x := range ids {
		if x != id {
			out = append(out, x)
		}
	}
	return out
}

// storeMu serialises the reader's files. Each call of the bridge has a Store of its own, so a lock in the Store would not
// keep one call from writing over the marks of another.
var storeMu sync.RWMutex

// Store is the reader's data on this device, under dir. Safe for concurrent use, also with other Stores of dir.
type Store struct {
	dir string
}

// NewStore keeps its files under dir (created when first written).
func NewStore(dir string) *Store { return &Store{dir: dir} }

func (s *Store) itemsPath(id string) string { return filepath.Join(s.dir, "items", id+".json") }
func (s *Store) statePath() string          { return filepath.Join(s.dir, "state.json") }
func (s *Store) readPath() string           { return filepath.Join(s.dir, "read.json") }

func readJSON(path string, out any) error {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("reader: read %s: %w", filepath.Base(path), err)
	}
	if err := json.Unmarshal(b, out); err != nil {
		return fmt.Errorf("reader: parse %s: %w", filepath.Base(path), err)
	}
	return nil
}

func writeJSON(path string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("reader: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return fmt.Errorf("reader: %w", err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(b); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("reader: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("reader: %w", err)
	}
	return os.Rename(tmp.Name(), path)
}

// Items returns a source's stored items, newest first.
func (s *Store) Items(sourceID string) ([]Item, error) {
	storeMu.RLock()
	defer storeMu.RUnlock()
	return s.items(sourceID)
}

// heads returns a source's items without their content, which is most of a file.
func (s *Store) heads(sourceID string) ([]Item, error) {
	storeMu.RLock()
	defer storeMu.RUnlock()
	var stored []struct {
		Item
		Content skipped `json:"content"`
	}
	if err := readJSON(s.itemsPath(sourceID), &stored); err != nil {
		return nil, err
	}
	items := make([]Item, len(stored))
	for i := range stored {
		items[i] = stored[i].Item
	}
	return items, nil
}

// skipped is a JSON value that is not read.
type skipped struct{}

func (*skipped) UnmarshalJSON([]byte) error { return nil }

func (s *Store) items(sourceID string) ([]Item, error) {
	var items []Item
	err := readJSON(s.itemsPath(sourceID), &items)
	return items, err
}

// Merge adds fetched items to a source's stored ones (by id; a refetched item replaces its old copy),
// keeps the newest maxItems and returns how many were not stored before.
func (s *Store) Merge(sourceID string, fetched []Item) (added int, err error) {
	storeMu.Lock()
	defer storeMu.Unlock()
	have, err := s.items(sourceID)
	if err != nil {
		return 0, err
	}
	byID := make(map[string]Item, len(have)+len(fetched))
	for _, it := range have {
		byID[it.ID] = it
	}
	for _, it := range fetched {
		if _, ok := byID[it.ID]; !ok {
			added++
		}
		byID[it.ID] = it
	}
	all := make([]Item, 0, len(byID))
	for _, it := range byID {
		all = append(all, it)
	}
	sort.Slice(all, func(i, j int) bool {
		if !all[i].Published.Equal(all[j].Published) {
			return all[i].Published.After(all[j].Published)
		}
		return all[i].ID < all[j].ID
	})
	if len(all) > maxItems {
		all = all[:maxItems]
	}
	return added, writeJSON(s.itemsPath(sourceID), all)
}

// Forget removes everything stored for a source (when it is unsubscribed).
func (s *Store) Forget(sourceID string) error {
	storeMu.Lock()
	defer storeMu.Unlock()
	if err := os.Remove(s.itemsPath(sourceID)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("reader: %w", err)
	}
	var st map[string]SourceState
	if err := readJSON(s.statePath(), &st); err != nil {
		return err
	}
	var rd map[string]ReadState
	if err := readJSON(s.readPath(), &rd); err != nil {
		return err
	}
	delete(st, sourceID)
	delete(rd, sourceID)
	if err := writeJSON(s.statePath(), st); err != nil {
		return err
	}
	return writeJSON(s.readPath(), rd)
}

// State returns what is known about a source's last fetch.
func (s *Store) State(sourceID string) (SourceState, error) {
	storeMu.RLock()
	defer storeMu.RUnlock()
	var all map[string]SourceState
	err := readJSON(s.statePath(), &all)
	return all[sourceID], err
}

// SetState records a source's last fetch.
func (s *Store) SetState(sourceID string, st SourceState) error {
	storeMu.Lock()
	defer storeMu.Unlock()
	var all map[string]SourceState
	if err := readJSON(s.statePath(), &all); err != nil {
		return err
	}
	if all == nil {
		all = map[string]SourceState{}
	}
	all[sourceID] = st
	return writeJSON(s.statePath(), all)
}

// Read returns a source's read marks.
func (s *Store) Read(sourceID string) (ReadState, error) {
	storeMu.RLock()
	defer storeMu.RUnlock()
	var all map[string]ReadState
	err := readJSON(s.readPath(), &all)
	return all[sourceID], err
}

// reads returns the read marks of every source.
func (s *Store) reads() (map[string]ReadState, error) {
	storeMu.RLock()
	defer storeMu.RUnlock()
	var all map[string]ReadState
	err := readJSON(s.readPath(), &all)
	return all, err
}

func (s *Store) updateRead(sourceID string, fn func(*ReadState)) error {
	storeMu.Lock()
	defer storeMu.Unlock()
	var all map[string]ReadState
	if err := readJSON(s.readPath(), &all); err != nil {
		return err
	}
	if all == nil {
		all = map[string]ReadState{}
	}
	r := all[sourceID]
	fn(&r)
	all[sourceID] = r
	return writeJSON(s.readPath(), all)
}

// MarkRead marks one item read.
func (s *Store) MarkRead(it Item) error { return s.MarkItems([]Item{it}, true) }

// MarkUnread marks one item unread.
func (s *Store) MarkUnread(it Item) error { return s.MarkItems([]Item{it}, false) }

// MarkItems marks items read or unread, one write per source however many items it has.
func (s *Store) MarkItems(items []Item, read bool) error {
	bySource := map[string][]Item{}
	var order []string
	for _, it := range items {
		if _, ok := bySource[it.SourceID]; !ok {
			order = append(order, it.SourceID)
		}
		bySource[it.SourceID] = append(bySource[it.SourceID], it)
	}
	for _, id := range order {
		group := bySource[id]
		err := s.updateRead(id, func(r *ReadState) {
			for _, it := range group {
				covered := !r.UpTo.IsZero() && !it.Published.After(r.UpTo)
				if read {
					r.Unread = without(r.Unread, it.ID)
					if !covered && !contains(r.Read, it.ID) {
						r.Read = append(r.Read, it.ID)
					}
				} else {
					r.Read = without(r.Read, it.ID)
					if covered && !contains(r.Unread, it.ID) {
						r.Unread = append(r.Unread, it.ID)
					}
				}
			}
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// MarkAllRead reads everything published up to now or to the newest stored item, whichever is later,
// and clears the exceptions, so the state stays small.
func (s *Store) MarkAllRead(sourceID string, now time.Time) error {
	return s.MarkSourcesRead([]string{sourceID}, now)
}

// MarkSourcesRead is MarkAllRead for several sources, in one write: all of them are marked, or none.
func (s *Store) MarkSourcesRead(sourceIDs []string, now time.Time) error {
	if len(sourceIDs) == 0 {
		return nil
	}
	storeMu.Lock()
	defer storeMu.Unlock()
	var all map[string]ReadState
	if err := readJSON(s.readPath(), &all); err != nil {
		return err
	}
	if all == nil {
		all = map[string]ReadState{}
	}
	for _, id := range sourceIDs {
		items, err := s.items(id)
		if err != nil {
			return err
		}
		upTo := now
		for _, it := range items {
			if it.Published.After(upTo) {
				upTo = it.Published
			}
		}
		all[id] = ReadState{UpTo: upTo}
	}
	return writeJSON(s.readPath(), all)
}

// Unread counts a source's unread items.
func (s *Store) Unread(sourceID string) (int, error) {
	items, err := s.Items(sourceID)
	if err != nil {
		return 0, err
	}
	r, err := s.Read(sourceID)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, it := range items {
		if !r.IsRead(it) {
			n++
		}
	}
	return n, nil
}

// FirstPosts is how many of a feed's newest posts are kept when it is followed, unless the
// reader chose another number.
const FirstPosts = 20

// Newest returns the n newest of items (by publish date). n <= 0 means FirstPosts; n at or over
// maxItems keeps everything.
func Newest(items []Item, n int) []Item {
	if n <= 0 {
		n = FirstPosts
	}
	if n >= len(items) {
		return items
	}
	sorted := append([]Item(nil), items...)
	sort.SliceStable(
		sorted,
		func(i, j int) bool { return sorted[i].Published.After(sorted[j].Published) },
	)
	return sorted[:n]
}
