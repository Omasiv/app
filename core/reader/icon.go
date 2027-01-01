package reader

import (
	"bytes"
	"context"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"
)

const (
	// iconAge is how long a site's icon is used before it is looked for again.
	iconAge = 30 * 24 * time.Hour
	// iconTimeout is short, because the posts wait for it.
	iconTimeout = 8 * time.Second
)

// icon returns the address of the icon of the site at page, or "" when the page can't be read. The page's own touch icon
// goes first, then its largest icon, then the usual address. The picture itself is not read.
func (f *Fetcher) icon(ctx context.Context, page string) string {
	ctx, cancel := context.WithTimeout(ctx, iconTimeout)
	defer cancel()
	resp, err := f.get(ctx, page, "text/html, */*;q=0.5", Validators{})
	if err != nil {
		return ""
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return ""
	}
	body, err := readBody(resp)
	if err != nil {
		return ""
	}
	base := resp.Request.URL.String()
	if icon := pageIcon(body, base); icon != "" {
		return icon
	}
	return resolve(base, "/favicon.ico")
}

// pageIcon is the best icon that an HTML page names; "" when there is none that the shell can draw.
func pageIcon(page []byte, base string) string {
	doc, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		return ""
	}
	best, most := "", -1
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode || n.Data != "link" {
			continue
		}
		attr := map[string]string{}
		for _, a := range n.Attr {
			attr[a.Key] = strings.ToLower(a.Val)
			if a.Key == "href" {
				attr["href"] = strings.TrimSpace(a.Val)
			}
		}
		rank := iconSize(attr["sizes"])
		rel := strings.Fields(attr["rel"])
		switch {
		case hasAny(rel, "apple-touch-icon", "apple-touch-icon-precomposed"):
			rank += 10_000
		case !hasAny(rel, "icon"):
			continue
		}
		u, err := url.Parse(resolve(base, attr["href"]))
		if attr["href"] == "" || err != nil || (u.Scheme != "https" && u.Scheme != "http") {
			continue
		}
		// An SVG can't be drawn, and one for a dark page can be white.
		if strings.Contains(attr["type"], "svg") || strings.EqualFold(path.Ext(u.Path), ".svg") || strings.Contains(attr["media"], "dark") {
			continue
		}
		if rank > most {
			best, most = u.String(), rank
		}
	}
	return best
}

func hasAny(have []string, want ...string) bool {
	for _, w := range want {
		if slices.Contains(have, w) {
			return true
		}
	}
	return false
}

// iconSize is the largest width in a sizes attribute, such as "16x16 32x32"; 0 when it names none.
func iconSize(sizes string) int {
	most := 0
	for _, s := range strings.Fields(sizes) {
		w, _, _ := strings.Cut(s, "x")
		if n, err := strconv.Atoi(w); err == nil && n < 10_000 {
			most = max(most, n)
		}
	}
	return most
}
