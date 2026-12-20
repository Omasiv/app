package reader

import (
	"bytes"
	"context"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

// Candidate is a feed that can be subscribed to.
type Candidate struct {
	Kind  Kind   `json:"kind"`
	URL   string `json:"url"`
	Title string `json:"title"`
}

var feedTypes = map[string]bool{
	"application/rss+xml": true, "application/atom+xml": true, "application/feed+json": true,
	"application/json": true, "application/xml": true, "text/xml": true,
}

// commonPaths are tried when a page names no feed.
var commonPaths = []string{
	"/feed",
	"/feed.xml",
	"/rss.xml",
	"/atom.xml",
	"/index.xml",
	"/feed.json",
	"/rss",
}

// Discover turns what someone typed into subscribable sources: a feed address (itself), a page
// (the feeds it names, its Standard.site publication, or the usual paths), a Bluesky account ("@x.example",
// "x.bsky.social", or the address of its page on bsky.app) or a Standard.site publication
// ("at://did:plc:…/site.standard.publication/…"). Nothing is
// subscribed; ErrNoFeed means there was nothing to offer.
func (f *Fetcher) Discover(ctx context.Context, input string) ([]Candidate, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, ErrNoFeed
	}
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	if actor, rest, ok := atInput(input); ok {
		find := f.findBluesky
		if strings.HasPrefix(rest, pubCollection+"/") {
			find = f.findPublication
		}
		c, err := find(ctx, strings.TrimSuffix("at://"+actor+"/"+rest, "/"))
		if err != nil {
			return nil, err
		}
		return []Candidate{c}, nil
	}
	if !strings.Contains(input, "://") {
		input = "https://" + input
	}
	resp, err := f.get(
		ctx,
		input,
		"text/html, application/rss+xml, application/atom+xml, application/feed+json, */*;q=0.5",
		Validators{},
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, &StatusError{Code: resp.StatusCode}
	}
	body, err := readBody(resp)
	if err != nil {
		return nil, err
	}
	final := resp.Request.URL.String()
	if feed, err := ParseFeed(body, final); err == nil {
		return []Candidate{{Kind: KindFeed, URL: final, Title: feed.Title}}, nil
	}
	var out []Candidate
	seen := map[string]bool{}
	for _, c := range feedLinks(body, final) {
		if !seen[c.URL] {
			seen[c.URL] = true
			out = append(out, c)
		}
	}
	if len(out) > 0 {
		return out, nil
	}
	if address := publicationLink(body); address != "" {
		if c, err := f.findPublication(ctx, address); err == nil {
			return []Candidate{c}, nil
		}
	}
	base, err := url.Parse(final)
	if err != nil {
		return nil, ErrNoFeed
	}
	for _, p := range commonPaths {
		u := base.ResolveReference(&url.URL{Path: p}).String()
		if feed, ok := f.tryFeed(ctx, u); ok {
			return []Candidate{{Kind: KindFeed, URL: u, Title: feed.Title}}, nil
		}
	}
	return nil, ErrNoFeed
}

// atInput reads what someone typed as an atproto address: the account, and the record if it names one.
func atInput(input string) (actor, rest string, ok bool) {
	if strings.HasPrefix(input, "@") || strings.HasPrefix(input, "at://") {
		actor, rest = atAddress(input)
		return actor, rest, true
	}
	bare := strings.TrimPrefix(strings.TrimPrefix(input, "https://"), "http://")
	if profile, found := strings.CutPrefix(bare, "bsky.app/profile/"); found {
		actor, _, _ = strings.Cut(strings.TrimPrefix(profile, "@"), "/")
		actor, _, _ = strings.Cut(actor, "?")
		return actor, "", actor != ""
	}
	host := strings.ToLower(strings.TrimSuffix(bare, "/"))
	if strings.HasSuffix(host, ".bsky.social") && !strings.Contains(host, "/") {
		return host, "", true
	}
	return "", "", false
}

// publicationLink is the Standard.site publication that a page says it belongs to; "" when it names none.
func publicationLink(page []byte) string {
	doc, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		return ""
	}
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode || n.Data != "link" {
			continue
		}
		var rel, href string
		for _, a := range n.Attr {
			switch a.Key {
			case "rel":
				rel = strings.ToLower(strings.TrimSpace(a.Val))
			case "href":
				href = strings.TrimSpace(a.Val)
			}
		}
		if rel == pubCollection && strings.HasPrefix(href, "at://") {
			return href
		}
	}
	return ""
}

func (f *Fetcher) tryFeed(ctx context.Context, u string) (Feed, bool) {
	resp, err := f.get(
		ctx,
		u,
		"application/rss+xml, application/atom+xml, application/feed+json, */*;q=0.5",
		Validators{},
	)
	if err != nil {
		return Feed{}, false
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return Feed{}, false
	}
	b, err := readBody(resp)
	if err != nil {
		return Feed{}, false
	}
	feed, err := ParseFeed(b, resp.Request.URL.String())
	return feed, err == nil
}

// feedLinks are the <link rel="alternate"> feeds of an HTML page.
func feedLinks(page []byte, base string) []Candidate {
	doc, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		return nil
	}
	var out []Candidate
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "link" {
			var rel, typ, href, title string
			for _, a := range n.Attr {
				switch a.Key {
				case "rel":
					rel = strings.ToLower(a.Val)
				case "type":
					typ = strings.ToLower(strings.TrimSpace(strings.SplitN(a.Val, ";", 2)[0]))
				case "href":
					href = a.Val
				case "title":
					title = a.Val
				}
			}
			if strings.Contains(" "+rel+" ", " alternate ") && feedTypes[typ] && href != "" {
				out = append(
					out,
					Candidate{
						Kind:  KindFeed,
						URL:   resolve(base, href),
						Title: strings.TrimSpace(title),
					},
				)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return out
}
