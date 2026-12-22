// Package siteicon finds the icons a live site offers, for the site's badge in the app (ADR 0193). It reads only what
// the caller asks for, when asked; nothing is kept here.
package siteicon

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

const (
	// MaxKept is the largest icon kept without asking: one over it is marked too large.
	MaxKept = 64 << 10
	// maxIcon is the largest icon read at all.
	maxIcon = 1 << 20
	// maxPage is how much of the live page is read for its icon links.
	maxPage = 512 << 10
	// userAgent is the one the Reader sends: a site that refuses unknown clients still answers it.
	userAgent = "Mozilla/5.0 (compatible; reader)"
)

// Candidate is one icon the site offers.
type Candidate struct {
	URL      string
	Type     string // image/png, image/x-icon, ...
	Data     []byte
	TooLarge bool // over MaxKept
}

// Find lists the icons the site at live offers: the ones its page names, the touch icon and larger sizes first, then
// the usual addresses. An address that answers with something other than an image is left out. It is an error when
// none answers.
func Find(ctx context.Context, client *http.Client, live string) ([]Candidate, error) {
	base, err := url.Parse(strings.TrimSpace(live))
	if err != nil || (base.Scheme != "https" && base.Scheme != "http") || base.Host == "" {
		return nil, errors.New("siteicon: the live address must start with http:// or https://")
	}
	var addrs []string
	if page, _, err := get(ctx, client, base.String(), maxPage); err == nil {
		addrs = pageIcons(page, base)
	}
	for _, p := range []string{"/apple-touch-icon.png", "/favicon.png", "/favicon.ico"} {
		if u, err := base.Parse(p); err == nil {
			addrs = append(addrs, u.String())
		}
	}
	seen := map[string]bool{}
	out := []Candidate{}
	for _, a := range addrs {
		if seen[a] {
			continue
		}
		seen[a] = true
		body, ct, err := get(ctx, client, a, maxIcon)
		if err != nil || len(body) == 0 {
			continue
		}
		mt, _, _ := mime.ParseMediaType(ct)
		if !strings.HasPrefix(mt, "image/") {
			if mt = http.DetectContentType(body); !strings.HasPrefix(mt, "image/") {
				continue
			}
		}
		if strings.Contains(mt, "svg") {
			continue
		}
		out = append(out, Candidate{URL: a, Type: mt, Data: body, TooLarge: len(body) > MaxKept})
	}
	if len(out) == 0 {
		return nil, errors.New("siteicon: the live site offers no icon the app could read")
	}
	return out, nil
}

// get reads at most limit bytes of addr. A larger body is an error, so a big page or icon is not half read.
func get(ctx context.Context, client *http.Client, addr string, limit int64) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("siteicon: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, "", fmt.Errorf("siteicon: %s answered %d", addr, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, "", fmt.Errorf("siteicon: %w", err)
	}
	if int64(len(body)) > limit {
		return nil, "", fmt.Errorf("siteicon: %s is too large", addr)
	}
	return body, resp.Header.Get("Content-Type"), nil
}

// pageIcons returns the icon links of page, best first: touch icons, then by their largest size. SVG icons and ones
// for a dark page are left out: they cannot be drawn, or are white.
func pageIcons(page []byte, base *url.URL) []string {
	doc, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		return nil
	}
	type found struct {
		addr string
		rank int
	}
	var all []found
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode || n.Data != "link" {
			continue
		}
		attr := map[string]string{}
		for _, a := range n.Attr {
			attr[a.Key] = strings.TrimSpace(a.Val)
		}
		rel := strings.Fields(strings.ToLower(attr["rel"]))
		rank := largest(attr["sizes"])
		switch {
		case has(rel, "apple-touch-icon") || has(rel, "apple-touch-icon-precomposed"):
			rank += 10_000
		case !has(rel, "icon"):
			continue
		}
		if attr["href"] == "" || strings.Contains(strings.ToLower(attr["type"]), "svg") ||
			strings.Contains(strings.ToLower(attr["media"]), "dark") {
			continue
		}
		u, err := base.Parse(attr["href"])
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || strings.EqualFold(path.Ext(u.Path), ".svg") {
			continue
		}
		all = append(all, found{u.String(), rank})
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].rank > all[j].rank })
	out := make([]string, len(all))
	for i, f := range all {
		out[i] = f.addr
	}
	return out
}

func has(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

// largest is the largest width in a sizes attribute, such as "16x16 32x32"; 0 when it names none.
func largest(sizes string) int {
	most := 0
	for _, s := range strings.Fields(strings.ToLower(sizes)) {
		w, _, _ := strings.Cut(s, "x")
		if n, err := strconv.Atoi(w); err == nil && n > most {
			most = n
		}
	}
	return most
}
