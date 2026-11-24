package api

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

// maxIcon is the largest favicon kept (it is stored with the site list).
const maxIcon = 64 << 10

// SetSiteName sets what the site is called on this device.
func (s *Service) SetSiteName(siteID, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("the site needs a name")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	site, ok := s.sites[siteID]
	if !ok {
		return ErrNotFound
	}
	prev := site.Name
	site.Name = name
	s.sites[siteID] = site
	if err := saveSites(s.dataDir, s.sites); err != nil {
		site.Name = prev
		s.sites[siteID] = site
		return fmt.Errorf("api: site name: %w", err)
	}
	return nil
}

// RefreshSiteIcon fetches the favicon of the site's live address (the page's icon link, else
// /favicon.ico) and keeps it with the site.
func (s *Service) RefreshSiteIcon(ctx context.Context, siteID string) (SiteSummary, error) {
	s.mu.Lock()
	site, ok := s.sites[siteID]
	s.mu.Unlock()
	if !ok {
		return SiteSummary{}, ErrNotFound
	}
	if site.LiveURL == "" {
		return site, errors.New("set the live site's address first")
	}
	base, err := url.Parse(site.LiveURL)
	if err != nil {
		return site, fmt.Errorf("api: site icon: %w", err)
	}
	var candidates []*url.URL
	if page, _, err := s.fetchSmall(ctx, base.String(), 512<<10); err == nil {
		if href := iconHref(page); href != "" {
			if u, err := base.Parse(href); err == nil {
				candidates = append(candidates, u)
			}
		}
	}
	if u, err := base.Parse("/favicon.ico"); err == nil {
		candidates = append(candidates, u)
	}
	icon := ""
	for _, u := range candidates {
		if u.Scheme == "data" {
			icon = u.String()
			break
		}
		body, ct, err := s.fetchSmall(ctx, u.String(), maxIcon)
		if err != nil || len(body) == 0 {
			continue
		}
		mt, _, _ := mime.ParseMediaType(ct)
		if !strings.HasPrefix(mt, "image/") {
			if mt = http.DetectContentType(body); !strings.HasPrefix(mt, "image/") {
				continue
			}
		}
		icon = "data:" + mt + ";base64," + base64.StdEncoding.EncodeToString(body)
		break
	}
	if icon == "" {
		return site, errors.New("the live site has no icon the app could read")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.sites[siteID]
	if !ok {
		return SiteSummary{}, ErrNotFound
	}
	cur.Icon = icon
	s.sites[siteID] = cur
	if err := saveSites(s.dataDir, s.sites); err != nil {
		return cur, fmt.Errorf("api: site icon: %w", err)
	}
	return cur, nil
}

// fetchSmall GETs u through the link client, refusing bodies over limit.
func (s *Service) fetchSmall(ctx context.Context, u string, limit int64) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := s.linkClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("%s: %s", u, resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, "", err
	}
	if int64(len(body)) > limit {
		return nil, "", fmt.Errorf("%s: too large", u)
	}
	return body, resp.Header.Get("Content-Type"), nil
}

// iconHref is the first <link rel="icon"> (or "shortcut icon", "apple-touch-icon") href.
func iconHref(page []byte) string {
	doc, err := html.Parse(strings.NewReader(string(page)))
	if err != nil {
		return ""
	}
	var found string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if found != "" {
			return
		}
		if n.Type == html.ElementNode && n.Data == "link" {
			var rel, href string
			for _, a := range n.Attr {
				switch strings.ToLower(a.Key) {
				case "rel":
					rel = strings.ToLower(a.Val)
				case "href":
					href = strings.TrimSpace(a.Val)
				}
			}
			for _, r := range strings.Fields(rel) {
				if (r == "icon" || r == "apple-touch-icon") && href != "" {
					found = href
					return
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return found
}
