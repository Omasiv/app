package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"reflect"
	"strings"

	"github.com/webxsid/pressroom/core/feed"
	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// RSS feeds (ADR 0019).

type (
	FeedStatus   = feed.Status
	FeedSettings = feed.Settings
)

// FeedEdit is the feed form as saved. Seen is the settings it opened with:
// if the site's feed changed since, the save is a stale conflict.
type FeedEdit struct {
	Seen     feed.Settings `json:"seen"`
	Settings feed.Settings `json:"settings"`
}

func siteCollections(site fs.FS) []schema.Collection {
	sc, err := schema.Load(site)
	if err != nil {
		return nil // a broken config must not hide the feed
	}
	return sc.Collections
}

// GetFeed reports the site's feed and what the app can change about it.
func (s *Service) GetFeed(siteID string) (FeedStatus, error) {
	var out FeedStatus
	err := s.withSiteFS(siteID, "get feed", func(site fs.FS) (err error) {
		out, err = feed.Detect(site, siteCollections(site))
		return err
	})
	return out, err
}

// SaveFeed changes the site's feed and commits it to the publish branch.
func (s *Service) SaveFeed(ctx context.Context, siteID string, e FeedEdit) (FeedStatus, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return FeedStatus{}, ErrNotFound
	}
	err := s.withSiteRepo(
		siteID,
		"save feed",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			cs := siteCollections(site)
			cur, err := feed.Detect(site, cs)
			if err != nil {
				return err
			}
			if !sameFeed(cur.Settings, e.Seen) {
				return &ConflictError{
					Kind: ConflictStale,
					Path: firstOr(cur.Files, "feed"),
					Msg:  "the site's feed changed since it was opened; reload it",
				}
			}
			files, err := feed.Apply(site, cs, e.Settings)
			if err != nil {
				return err
			}
			if len(files) == 0 {
				return nil
			}
			msg := "Update the RSS feed"
			switch {
			case !cur.Settings.Enabled && e.Settings.Enabled:
				msg = "Turn on the RSS feed"
			case cur.Settings.Enabled && !e.Settings.Enabled:
				msg = "Turn off the RSS feed"
			}
			if _, err := repo.CommitToMain(ctx, gitsync.Change{Base: mainRev, Files: files, Message: msg, Author: author}); err != nil {
				if errors.Is(err, gitsync.ErrConflict) {
					return conflictErr(err, firstOr(cur.Files, "feed"))
				}
				return authErr(err)
			}
			return nil
		},
	)
	if err != nil {
		return FeedStatus{}, err
	}
	return s.GetFeed(siteID)
}

func firstOr(xs []string, d string) string {
	if len(xs) > 0 {
		return xs[0]
	}
	return d
}

// sameFeed compares settings from JSON with Detect's (nil vs empty lists).
func sameFeed(a, b feed.Settings) bool {
	if len(a.Collections) == 0 {
		a.Collections = nil
	}
	if len(b.Collections) == 0 {
		b.Collections = nil
	}
	return reflect.DeepEqual(a, b)
}

// CheckFeedLive fetches the feed from the deployed site.
func (s *Service) CheckFeedLive(ctx context.Context, siteID string) (LiveCheck, error) {
	st, err := s.GetFeed(siteID)
	if err != nil {
		return LiveCheck{}, err
	}
	if !st.Settings.Enabled || st.FeedPath == "" {
		return LiveCheck{}, errors.New("this site has no feed to check")
	}
	address := st.Settings.SiteURL
	if address == "" {
		address = s.liveBase(siteID, "") // the live address set for the deploy check
	}
	base, err := url.Parse(address)
	if err != nil || base.Host == "" || (base.Scheme != "https" && base.Scheme != "http") {
		return LiveCheck{}, errors.New(
			"the site's address isn't known, so the feed can't be checked: set the live site address in Settings > General",
		)
	}
	u := base.JoinPath(st.FeedPath)
	if strings.HasSuffix(base.Path, "/") || base.Path == "" {
		u = base.ResolveReference(&url.URL{Path: strings.TrimPrefix(st.FeedPath, "/")})
	}
	out := LiveCheck{URL: u.String()}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, out.URL, nil)
	if err != nil {
		return LiveCheck{}, err
	}
	resp, err := s.httpc.Do(req)
	if err != nil {
		out.Detail = "could not reach the site: " + err.Error()
		return out, nil
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	switch b := string(body); {
	case resp.StatusCode != http.StatusOK:
		out.Detail = fmt.Sprintf(
			"the site answered %d; deploy it after changing the feed",
			resp.StatusCode,
		)
	case !strings.Contains(b, "<rss") && !strings.Contains(b, "<feed"):
		out.Detail = "the site answered, but not with an RSS or Atom feed"
	default:
		out.OK, out.Detail = true, "the site serves the feed"
	}
	return out, nil
}
