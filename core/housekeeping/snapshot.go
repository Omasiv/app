package housekeeping

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/reader"
)

// The Reader's layout under the data dir. These restate core/api/reader_repo.go (core/api
// cannot be imported from here: it imports this package); keep them in step with it.
const (
	readerSubdir        = "reader"             // <dataDir>/reader holds the store and the clone
	readerCloneSubdir   = "repo"               // <dataDir>/reader/repo is the clone
	readerRepoFile      = "repo.json"          // the Reader repository setting, in <dataDir>/reader
	subscriptionsPath   = "subscriptions.opml" // api.SubscriptionsPath
	defaultReaderBranch = "main"
)

// LoadFeeds reads the subscribed feeds and what this device knows about them, without
// writing anything (no fetch, no recovery, no cache), so a second process can call it while
// the app runs. With no Reader repository set up it returns no feeds and no error. A missing
// state or items file means the feed is unknown (zero values), not an error.
func LoadFeeds(dataDir string) ([]Feed, error) {
	dir := filepath.Join(dataDir, readerSubdir)
	b, err := os.ReadFile(filepath.Join(dir, readerRepoFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("housekeeping: read %s: %w", readerRepoFile, err)
	}
	var cfg struct {
		Set    *bool  `json:"set"`
		Branch string `json:"branch"`
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		return nil, fmt.Errorf("housekeeping: parse %s: %w", readerRepoFile, err)
	}
	if cfg.Set != nil && !*cfg.Set {
		return nil, nil
	}
	branch := cfg.Branch
	if branch == "" {
		branch = defaultReaderBranch
	}

	opml, err := gitsync.ReadFileAtMain(
		filepath.Join(dir, readerCloneSubdir), branch, subscriptionsPath,
	)
	if errors.Is(err, gitsync.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("housekeeping: read subscriptions: %w", err)
	}
	sources, err := reader.ReadOPML(bytes.NewReader(opml))
	if err != nil {
		return nil, err
	}

	return FeedsFrom(reader.NewStore(dir), sources)
}

// FeedsFrom joins each source with what store knows about it: its fetch state, its newest
// post and its unread count. Missing state or items mean zero values, not an error.
func FeedsFrom(store *reader.Store, sources []reader.Source) ([]Feed, error) {
	feeds := make([]Feed, 0, len(sources))
	for _, s := range sources {
		var err error
		f := Feed{Source: s}
		if f.State, err = store.State(s.ID); err != nil {
			return nil, err
		}
		items, err := store.Items(s.ID)
		if err != nil {
			return nil, err
		}
		for _, it := range items {
			if it.Published.After(f.Newest) {
				f.Newest = it.Published
			}
		}
		if f.Unread, err = store.Unread(s.ID); err != nil {
			return nil, err
		}
		feeds = append(feeds, f)
	}
	return feeds, nil
}
