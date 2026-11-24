package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/webxsid/pressroom/core/feed"
	"github.com/webxsid/pressroom/core/gitsync"
)

// The build marker (ADR 0050): deploy status for sites whose host has no API the app can ask.

// BuildMarker is where the site's build marker goes and whether it is on.
type BuildMarker = feed.Marker

// GetBuildMarker reports the site's build marker.
func (s *Service) GetBuildMarker(siteID string) (BuildMarker, error) {
	var out BuildMarker
	err := s.withSiteFS(siteID, "get build marker", func(site fs.FS) error {
		out = feed.DetectMarker(site)
		return nil
	})
	out.ConfigURL = out.SiteURL
	out.SiteURL = s.liveBase(siteID, out.SiteURL)
	return out, err
}

// SetLiveURL sets the address the deploy check looks at, for this device; "" goes back to the address in
// the site's config. It must be an http or https address.
func (s *Service) SetLiveURL(siteID, address string) error {
	address = strings.TrimSpace(address)
	if address != "" {
		u, err := url.Parse(address)
		if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
			return errors.New("the live site's address must start with https:// or http://")
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	site, ok := s.sites[siteID]
	if !ok {
		return ErrNotFound
	}
	prev, prevIcon := site.LiveURL, site.Icon
	if address != site.LiveURL {
		site.Icon = "" // another site's icon; fetched again on request
	}
	site.LiveURL = address
	s.sites[siteID] = site
	if err := saveSites(s.dataDir, s.sites); err != nil {
		site.LiveURL, site.Icon = prev, prevIcon
		s.sites[siteID] = site
		return fmt.Errorf("api: live address: %w", err)
	}
	return nil
}

// liveBase is the address to look at: the one set on this device, else the site's config.
func (s *Service) liveBase(siteID, fromConfig string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if u := s.sites[siteID].LiveURL; u != "" {
		return u
	}
	return fromConfig
}

// SaveBuildMarker turns the marker on (committing the file, with a fresh token) or off (removing it).
func (s *Service) SaveBuildMarker(
	ctx context.Context,
	siteID string,
	on bool,
) (BuildMarker, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return BuildMarker{}, ErrNotFound
	}
	err := s.withSiteRepo(
		siteID,
		"save build marker",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			m := feed.DetectMarker(site)
			if !m.Supported {
				return errors.New("the app can't place a build marker for this kind of site")
			}
			if m.On == on {
				return nil
			}
			change := gitsync.Change{
				Base:    mainRev,
				Author:  author,
				Files:   map[string][]byte{m.File: nil},
				Message: "Turn off the deploy check",
			}
			if on {
				change.Files[m.File], change.Message = feed.MarkerFile(
					m,
					newBuildToken(),
				), "Turn on the deploy check"
			}
			if _, err := repo.CommitToMain(ctx, change); err != nil {
				if errors.Is(err, gitsync.ErrConflict) {
					return conflictErr(err, m.File)
				}
				return authErr(err)
			}
			return nil
		},
	)
	if err != nil {
		return BuildMarker{}, err
	}
	return s.GetBuildMarker(siteID)
}

func newBuildToken() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// markerFiles is the marker file with a fresh token when the site has one on, for adding to a commit
// that goes to the publish branch; nil when it has none.
func markerFiles(site fs.FS) map[string][]byte {
	m := feed.DetectMarker(site)
	if !m.Supported || !m.On {
		return nil
	}
	return map[string][]byte{m.File: feed.MarkerFile(m, newBuildToken())}
}

// markerCheck compares the token committed at rev with the one the live site serves. ok is false when
// the site has no marker at rev (or no address to ask), so nothing is reported.
func (s *Service) markerCheck(ctx context.Context, siteID, rev string) (c DeployCheck, ok bool) {
	var m feed.Marker
	var token string
	err := s.withSiteRepo(
		siteID,
		"read build marker",
		func(repo *gitsync.Repo, _ string, _ fs.FS) error {
			at, err := repo.FS(rev)
			if err != nil {
				return err
			}
			m = feed.DetectMarker(at)
			if m.Supported && m.On {
				if data, err := fs.ReadFile(at, m.File); err == nil {
					token = feed.MarkerToken(data)
				}
			}
			return nil
		},
	)
	if err != nil || token == "" {
		return c, false
	}
	c = DeployCheck{Name: "Live site"}
	base, err := url.Parse(s.liveBase(siteID, m.SiteURL))
	if err != nil || base.Host == "" || (base.Scheme != "https" && base.Scheme != "http") {
		c.State, c.Detail = "neutral", "The site's address isn't known, so the app can't see whether it is live."
		return c, true
	}
	u := base.ResolveReference(&url.URL{Path: strings.TrimSuffix(base.Path, "/") + m.Path})
	u.RawQuery = "t=" + strconv.FormatInt(s.now().UnixNano(), 10) // past caches
	c.URL = u.String()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL, nil)
	if err != nil {
		return c, false
	}
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := s.httpc.Do(req)
	if err != nil {
		c.State, c.Detail = "pending", "Waiting for the live site (it can't be reached yet)."
		return c, true
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
	switch live := feed.ParseLiveMarker(body); {
	case resp.StatusCode == http.StatusOK && live == token:
		c.State, c.Detail = "success", "The live site is serving this publish."
	default:
		c.State, c.Detail = "pending", "Waiting for the live site to serve this publish."
	}
	return c, true
}
