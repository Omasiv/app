package api

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/webxsid/pressroom/core/explore"
	"github.com/webxsid/pressroom/core/reader"
)

// Explore (ADR 0043): curated lists and the Standard.site directory, fetched when asked for.

// ExploreSource is a curated list, without its feeds.
type ExploreSource struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Group       string `json:"group"`
	License     string `json:"license"`
}

// ExploreFeed is one feed in a list. Category is the list's own grouping ("" = none).
type ExploreFeed struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	URL      string `json:"url"`
	Title    string `json:"title"`
	SiteURL  string `json:"siteURL"`
	Category string `json:"category"`
	Followed bool   `json:"followed"`
}

// ExploreList is an opened source. Stale: the network failed and FetchedAt is an older copy.
type ExploreList struct {
	Source    ExploreSource `json:"source"`
	Feeds     []ExploreFeed `json:"feeds"`
	FetchedAt time.Time     `json:"fetchedAt"`
	Stale     bool          `json:"stale"`
}

// ExplorePublication is a Standard.site publication open to discovery.
type ExplorePublication struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SiteURL     string `json:"siteURL"`
	Address     string `json:"address"`
	Followed    bool   `json:"followed"`
}

// ExplorePage is one page of the directory; Next is "" at the end.
type ExplorePage struct {
	Publications []ExplorePublication `json:"publications"`
	Next         string               `json:"next"`
}

func (s *Service) exploreCatalog() []explore.Source {
	if s.exploreSources != nil {
		return s.exploreSources
	}
	return explore.Sources()
}

func (s *Service) exploreClient() *explore.Client {
	return &explore.Client{HTTP: s.httpc, Dir: filepath.Join(s.readerDir(), "explore")}
}

// ListExploreSources lists the curated lists. Nothing is fetched.
func (s *Service) ListExploreSources() []ExploreSource {
	var out []ExploreSource
	for _, x := range s.exploreCatalog() {
		out = append(
			out,
			ExploreSource{
				ID:          x.ID,
				Title:       x.Title,
				Description: x.Description,
				Group:       x.Group,
				License:     x.License,
			},
		)
	}
	return out
}

// followedIDs is the set of subscription ids; none set up = empty.
func (s *Service) followedIDs() map[string]bool {
	have := map[string]bool{}
	if cur, err := s.subscriptions(); err == nil {
		for _, c := range cur {
			have[c.ID] = true
		}
	}
	return have
}

// GetExploreSource opens a list. refresh skips the cache. Offline with a cached copy gives Stale.
func (s *Service) GetExploreSource(
	ctx context.Context,
	id string,
	refresh bool,
) (ExploreList, error) {
	var src explore.Source
	found := false
	for _, x := range s.exploreCatalog() {
		if x.ID == id {
			src, found = x, true
		}
	}
	if !found {
		return ExploreList{}, fmt.Errorf("api: explore: no list %q", id)
	}
	l, err := s.exploreClient().List(ctx, src, refresh)
	if err != nil {
		return ExploreList{}, fmt.Errorf("api: explore: %w", err)
	}
	have := s.followedIDs()
	out := ExploreList{
		Source: ExploreSource{
			ID:          src.ID,
			Title:       src.Title,
			Description: src.Description,
			Group:       src.Group,
			License:     src.License,
		},
		FetchedAt: l.FetchedAt, Stale: l.Stale,
	}
	for _, f := range l.Feeds {
		out.Feeds = append(
			out.Feeds,
			ExploreFeed{
				ID:       f.ID,
				Kind:     string(f.Kind),
				URL:      f.URL,
				Title:    f.Title,
				SiteURL:  f.SiteURL,
				Category: f.Folder,
				Followed: have[f.ID],
			},
		)
	}
	return out, nil
}

// ExploreDirectory returns a page of Standard.site publications that opted in to discovery.
func (s *Service) ExploreDirectory(ctx context.Context, cursor string) (ExplorePage, error) {
	d := &explore.Directory{HTTP: s.httpc, Relay: s.exploreRelay, Resolver: identityResolver{s}}
	pubs, next, err := d.Page(ctx, cursor)
	if err != nil {
		return ExplorePage{}, fmt.Errorf("api: explore: %w", err)
	}
	have := s.followedIDs()
	out := ExplorePage{Next: next, Publications: []ExplorePublication{}}
	for _, p := range pubs {
		id := reader.SourceID(reader.KindStandard, p.Address)
		out.Publications = append(
			out.Publications,
			ExplorePublication{
				ID:          id,
				Name:        p.Name,
				Description: p.Description,
				SiteURL:     p.SiteURL,
				Address:     p.Address,
				Followed:    have[id],
			},
		)
	}
	return out, nil
}

// FollowFeeds follows several feeds at once under a folder ("" = keep each one's own). They are
// added without fetching (RefreshFeeds does); ones already followed are skipped. It returns how many were added.
func (s *Service) FollowFeeds(
	ctx context.Context,
	items []SubscribeInput,
	folder string,
) (int, error) {
	folder = strings.TrimSpace(folder)
	added := 0
	err := s.editSubscriptions(ctx, func(cur []reader.Source) ([]reader.Source, string, error) {
		have := map[string]bool{}
		for _, c := range cur {
			have[c.ID] = true
		}
		for _, in := range items {
			kind := reader.Kind(in.Kind)
			if kind != reader.KindFeed && kind != reader.KindBluesky &&
				kind != reader.KindStandard {
				return nil, "", fmt.Errorf("api: follow: unknown kind %q", in.Kind)
			}
			if strings.TrimSpace(in.URL) == "" {
				continue
			}
			src := reader.NewSource(kind, in.URL, strings.TrimSpace(in.Title))
			if have[src.ID] {
				continue
			}
			have[src.ID] = true
			src.Folder = firstNonEmptyStr(folder, strings.TrimSpace(in.Folder))
			cur = append(cur, src)
			added++
		}
		if added == 0 {
			return nil, "", nil
		}
		return cur, fmt.Sprintf("Follow %d feeds", added), nil
	})
	return added, err
}

func firstNonEmptyStr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
