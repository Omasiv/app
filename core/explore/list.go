package explore

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Omasiv/app/core/reader"
)

const (
	maxOPML      = 12 << 20
	listTTL      = 24 * time.Hour
	fetchTimeout = 20 * time.Second
	userAgent    = "omasiv"
)

// ErrTooLarge: the list is bigger than we are willing to read.
var ErrTooLarge = errors.New("explore: the list is too large")

// Client fetches and caches lists. Zero Now = time.Now; nil HTTP = http.DefaultClient.
type Client struct {
	HTTP *http.Client
	Dir  string // the Reader's explore folder, <dataDir>/reader/explore
	Now  func() time.Time
}

// List is one source's feeds. Feeds carry the OPML's category in Folder.
type List struct {
	Source    Source          `json:"source"`
	Feeds     []reader.Source `json:"feeds"`
	FetchedAt time.Time       `json:"fetchedAt"`
	// Stale: the network failed, so this is an older copy.
	Stale bool `json:"stale"`
}

func (c *Client) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func (c *Client) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

// List returns the source's feeds: from the cache while it is fresh, else fetched (refresh forces a fetch). When the
// fetch fails and a cached copy exists, that copy is returned as Stale.
func (c *Client) List(ctx context.Context, src Source, refresh bool) (List, error) {
	if len(src.Feeds) > 0 { // built in: nothing to fetch or cache
		return List{Source: src, Feeds: src.Feeds, FetchedAt: c.now()}, nil
	}
	path := filepath.Join(c.Dir, src.ID+".opml")
	cached, at, haveCache := readCache(path)
	if haveCache && !refresh && c.now().Sub(at) < listTTL {
		return c.parse(src, cached, at, false)
	}
	body, err := c.get(ctx, src.URL)
	if err == nil {
		var l List
		if l, err = c.parse(src, body, c.now(), false); err == nil {
			if werr := writeCache(path, body, l.FetchedAt); werr != nil {
				return List{}, werr
			}
			return l, nil
		}
	}
	if haveCache {
		if l, perr := c.parse(src, cached, at, true); perr == nil {
			return l, nil
		}
	}
	return List{}, err
}

func (c *Client) parse(src Source, body []byte, at time.Time, stale bool) (List, error) {
	feeds, err := reader.ReadOPML(bytes.NewReader(body))
	if err != nil {
		return List{}, fmt.Errorf("explore: %s is not a readable OPML list: %w", src.ID, err)
	}
	return List{Source: src, Feeds: feeds, FetchedAt: at, Stale: stale}, nil
}

func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.http().Do(req)
	if err != nil {
		return nil, fmt.Errorf("explore: fetch list: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("explore: fetch list: HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxOPML+1))
	if err != nil {
		return nil, fmt.Errorf("explore: read list: %w", err)
	}
	if len(body) > maxOPML {
		return nil, ErrTooLarge
	}
	return body, nil
}

func readCache(path string) ([]byte, time.Time, bool) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, time.Time{}, false
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, time.Time{}, false
	}
	return b, info.ModTime(), true
}

func writeCache(path string, body []byte, at time.Time) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("explore: cache: %w", err)
	}
	if err := os.WriteFile(path, body, 0o644); err != nil {
		return fmt.Errorf("explore: cache: %w", err)
	}
	return os.Chtimes(path, at, at)
}
