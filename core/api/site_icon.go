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
		for _, href := range iconHrefs(page) {
			if u, err := base.Parse(href); err == nil {
				candidates = append(candidates, u)
			}
		}
	}
	// What the page names may be too big to keep (a 190 KB favicon.ico): the usual small ones
	// come after it.
	for _, p := range []string{"/favicon.svg", "/favicon.png", "/favicon.ico"} {
		if u, err := base.Parse(p); err == nil {
			candidates = append(candidates, u)
		}
	}
	icon := ""
	sawTooLarge := false
	for _, u := range candidates {
		if u.Scheme == "data" {
			icon = u.String()
			break
		}
		body, ct, err := s.fetchSmall(ctx, u.String(), maxIcon)
		if err != nil {
			if strings.Contains(err.Error(), "too large") {
				sawTooLarge = true
			}
			continue
		}
		if len(body) == 0 {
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
		if sawTooLarge {
			return site, errors.New(
				"the live site's icon is over 64 KB. Add a smaller one, such as /favicon.svg",
			)
		}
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

// maxIconAdd is the largest icon that can be kept when the person chooses a big one anyway.
const maxIconAdd = 1 << 20

// IconCandidate is an icon a live site offers.
type IconCandidate struct {
	URL  string `json:"url"`
	Type string `json:"type"` // image/svg+xml, image/png, ...
	Size int    `json:"size"` // bytes
	// TooLarge is over what is kept by default (64 KB); it can still be chosen.
	TooLarge bool `json:"tooLarge"`
	// Data is the icon as a data URI, to show it and to keep it.
	Data string `json:"data"`
}

// FindSiteIcons lists every icon the live site offers: the page's icon links, then the usual
// /favicon.svg, /favicon.png and /favicon.ico. Large ones are listed too (flagged), so the person
// can choose.
func (s *Service) FindSiteIcons(ctx context.Context, siteID string) ([]IconCandidate, error) {
	s.mu.Lock()
	site, ok := s.sites[siteID]
	s.mu.Unlock()
	if !ok {
		return nil, ErrNotFound
	}
	if site.LiveURL == "" {
		return nil, errors.New("set the live site's address first")
	}
	base, err := url.Parse(site.LiveURL)
	if err != nil {
		return nil, fmt.Errorf("api: site icon: %w", err)
	}
	var hrefs []string
	if page, _, err := s.fetchSmall(ctx, base.String(), 512<<10); err == nil {
		hrefs = iconHrefs(page)
	}
	hrefs = append(hrefs, "/favicon.svg", "/favicon.png", "/favicon.ico")
	seen := map[string]bool{}
	out := []IconCandidate{}
	for _, href := range hrefs {
		u, err := base.Parse(href)
		if err != nil || seen[u.String()] {
			continue
		}
		seen[u.String()] = true
		if u.Scheme == "data" {
			out = append(out, IconCandidate{URL: "inline", Data: u.String(), Size: len(u.String())})
			continue
		}
		body, ct, err := s.fetchSmall(ctx, u.String(), maxIconAdd)
		if err != nil || len(body) == 0 {
			continue
		}
		mt, _, _ := mime.ParseMediaType(ct)
		if !strings.HasPrefix(mt, "image/") {
			if mt = http.DetectContentType(body); !strings.HasPrefix(mt, "image/") {
				continue
			}
		}
		out = append(out, IconCandidate{
			URL:      u.String(),
			Type:     mt,
			Size:     len(body),
			TooLarge: len(body) > maxIcon,
			Data:     "data:" + mt + ";base64," + base64.StdEncoding.EncodeToString(body),
		})
	}
	if len(out) == 0 {
		return nil, errors.New("the live site offers no icon the app could read")
	}
	return out, nil
}

// SetSiteIcon keeps a chosen icon (a data URI from FindSiteIcons) with the site.
func (s *Service) SetSiteIcon(siteID, icon string) (SiteSummary, error) {
	if !strings.HasPrefix(icon, "data:image/") || len(icon) > maxIconAdd*4/3+64 {
		return SiteSummary{}, errors.New("that is not an icon the app can keep")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.sites[siteID]
	if !ok {
		return SiteSummary{}, ErrNotFound
	}
	prev := cur.Icon
	cur.Icon = icon
	s.sites[siteID] = cur
	if err := saveSites(s.dataDir, s.sites); err != nil {
		cur.Icon = prev
		s.sites[siteID] = cur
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
	if all := iconHrefs(page); len(all) > 0 {
		return all[0]
	}
	return ""
}

// iconHrefs is every icon link's href, in page order.
func iconHrefs(page []byte) []string {
	doc, err := html.Parse(strings.NewReader(string(page)))
	if err != nil {
		return nil
	}
	var found []string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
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
					found = append(found, href)
					break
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
