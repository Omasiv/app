package reader

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// UserAgent is sent with every request; generic on purpose.
const UserAgent = "Mozilla/5.0 (compatible; reader)"

const (
	maxBody      = 5 << 20
	fetchTimeout = 20 * time.Second
	maxItems     = 300 // kept per source
	pageSize     = 50  // asked of atproto per refresh
)

// Resolver turns a handle (or DID) into its DID and PDS; core/atproto's identity resolver fits.
type Resolver interface {
	Resolve(ctx context.Context, handleOrDID string) (did, pds string, err error)
}

// Fetcher fetches sources. Zero fields take defaults (the real AppView, a plain client).
type Fetcher struct {
	Client *http.Client
	// AppView is the Bluesky AppView base URL; "" = https://public.api.bsky.app.
	AppView  string
	Resolver Resolver
}

// Validators are what the server told us last time, so an unchanged feed costs one small request.
type Validators struct {
	ETag         string `json:"etag,omitempty"`
	LastModified string `json:"lastModified,omitempty"`
	// Parser is the ParserVersion that read the stored posts. When the parser learns to read more
	// (a feed's media description, say), older validators are dropped so the feed is read again
	// rather than answered "not modified".
	Parser int `json:"parser,omitempty"`
}

// ParserVersion goes up whenever ParseFeed gains something that changes the posts it returns.
const ParserVersion = 8

// Result is one fetch.
type Result struct {
	// NotModified: the server said nothing changed; Items is empty and the stored ones stay.
	NotModified bool
	Items       []Item
	// Title and SiteURL are what the feed calls itself; used when the subscription has none.
	Title, SiteURL string
	Validators     Validators
	// MovedTo is where a permanent redirect chain (every hop 301 or 308) led; "" otherwise.
	MovedTo string
}

// StatusError is a non-2xx answer.
type StatusError struct{ Code int }

func (e *StatusError) Error() string {
	return fmt.Sprintf("HTTP %d %s", e.Code, http.StatusText(e.Code))
}

func (f *Fetcher) client() *http.Client {
	if f.Client != nil {
		return f.Client
	}
	return http.DefaultClient
}

// Fetch gets a source's current items. Item ids and SourceID are set.
func (f *Fetcher) Fetch(ctx context.Context, s Source, v Validators) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	var res Result
	var err error
	switch s.Kind {
	case KindBluesky:
		res, err = f.bluesky(ctx, s)
	case KindStandard:
		res, err = f.standard(ctx, s)
	default:
		res, err = f.feed(ctx, s, v)
	}
	if err != nil {
		return Result{}, err
	}
	for i := range res.Items {
		it := &res.Items[i]
		it.SourceID = s.ID
		it.ID = itemID(s.ID, it.ID, it.URL, it.Title)
	}
	return res, nil
}

func (f *Fetcher) get(
	ctx context.Context,
	rawURL, accept string,
	v Validators,
) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
		return nil, fmt.Errorf(
			"only http and https addresses can be followed, not %q",
			req.URL.Scheme,
		)
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", accept)
	if v.ETag != "" {
		req.Header.Set("If-None-Match", v.ETag)
	}
	if v.LastModified != "" {
		req.Header.Set("If-Modified-Since", v.LastModified)
	}
	return f.client().Do(req)
}

func readBody(resp *http.Response) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxBody {
		return nil, errors.New("the feed is larger than 5 MiB")
	}
	return b, nil
}

func (f *Fetcher) feed(ctx context.Context, s Source, v Validators) (Result, error) {
	if v.Parser != ParserVersion {
		v = Validators{}
	}
	resp, err := f.get(
		ctx,
		s.URL,
		"application/rss+xml, application/atom+xml, application/feed+json, application/json, application/xml, text/xml;q=0.9, */*;q=0.5",
		v,
	)
	if err != nil {
		return Result{}, err
	}
	defer resp.Body.Close()
	movedTo := permanentMove(resp, s.URL)
	if resp.StatusCode == http.StatusNotModified {
		return Result{NotModified: true, Validators: v, MovedTo: movedTo}, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return Result{}, &StatusError{Code: resp.StatusCode}
	}
	body, err := readBody(resp)
	if err != nil {
		return Result{}, err
	}
	feed, err := ParseFeed(body, resp.Request.URL.String())
	if err != nil {
		return Result{}, err
	}
	return Result{
		Items: capItems(feed.Items), Title: feed.Title, SiteURL: feed.SiteURL,
		Validators: Validators{
			ETag:         resp.Header.Get("ETag"),
			LastModified: resp.Header.Get("Last-Modified"),
			Parser:       ParserVersion,
		},
		MovedTo: movedTo,
	}, nil
}

// permanentMove returns the final address when every redirect hop that led to resp was permanent
// (301 or 308) and the address differs from the source's; "" otherwise. http.Client links each
// redirected request back to the response that caused it, so the chain is walked from resp.Request.
func permanentMove(resp *http.Response, sourceURL string) string {
	if resp.Request == nil || resp.Request.Response == nil {
		return ""
	}
	for r := resp.Request; r.Response != nil; r = r.Response.Request {
		switch r.Response.StatusCode {
		case http.StatusMovedPermanently, http.StatusPermanentRedirect:
		default:
			return ""
		}
	}
	final := resp.Request.URL.String()
	if final == sourceURL {
		return ""
	}
	return final
}

func capItems(items []Item) []Item {
	if len(items) > maxItems {
		return items[:maxItems]
	}
	return items
}

// getJSON GETs a JSON API answer into out.
func (f *Fetcher) getJSON(ctx context.Context, rawURL string, out any) error {
	resp, err := f.get(ctx, rawURL, "application/json", Validators{})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &StatusError{Code: resp.StatusCode}
	}
	b, err := readBody(resp)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

// --- Bluesky

type bskyFeed struct {
	Feed []struct {
		Post struct {
			URI    string `json:"uri"`
			Author struct {
				Handle      string `json:"handle"`
				DisplayName string `json:"displayName"`
			} `json:"author"`
			Record struct {
				Text      string      `json:"text"`
				CreatedAt string      `json:"createdAt"`
				Facets    []bskyFacet `json:"facets"`
			} `json:"record"`
			Embed     json.RawMessage `json:"embed"`
			IndexedAt string          `json:"indexedAt"`
		} `json:"post"`
		Reason json.RawMessage `json:"reason"`
	} `json:"feed"`
}

// atAddress is the handle or DID in an at:// address or a bare handle ("@x.bsky.social" too).
func atAddress(s string) (actor, rest string) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "at://")
	s = strings.TrimPrefix(s, "@")
	actor, rest, _ = strings.Cut(s, "/")
	return actor, rest
}

func (f *Fetcher) bluesky(ctx context.Context, s Source) (Result, error) {
	actor, _ := atAddress(s.URL)
	if actor == "" {
		return Result{}, errors.New("a Bluesky source needs a handle")
	}
	base := f.AppView
	if base == "" {
		base = "https://public.api.bsky.app"
	}
	var out bskyFeed
	q := url.Values{
		"actor":  {actor},
		"limit":  {fmt.Sprint(pageSize)},
		"filter": {"posts_no_replies"},
	}
	if err := f.getJSON(ctx, strings.TrimRight(base, "/")+"/xrpc/app.bsky.feed.getAuthorFeed?"+q.Encode(), &out); err != nil {
		return Result{}, err
	}
	var items []Item
	for _, e := range out.Feed {
		if len(e.Reason) > 0 && string(e.Reason) != "null" {
			continue // a repost
		}
		p := e.Post
		_, _, rkey := splitURI(p.URI)
		text := strings.TrimSpace(p.Record.Text)
		published := parseTime(firstNonEmpty(p.Record.CreatedAt, p.IndexedAt))
		postURL := "https://bsky.app/profile/" + p.Author.Handle + "/post/" + rkey
		embed := bskyEmbedMarkdown(p.Embed, postURL)
		title := snippet(firstLine(text), 90)
		if title == "" && embed != "" {
			title = "Post with media"
		}
		items = append(items, Item{
			ID: p.URI, Ref: p.URI, Title: title, Content: strings.TrimSpace(richText(p.Record.Text, p.Record.Facets) + embed), Summary: snippet(text, 280),
			URL:    postURL,
			Author: firstNonEmpty(p.Author.DisplayName, p.Author.Handle), Published: published,
		})
	}
	name := actor
	if len(out.Feed) > 0 {
		name = firstNonEmpty(
			out.Feed[0].Post.Author.DisplayName,
			out.Feed[0].Post.Author.Handle,
			actor,
		)
	}
	return Result{
		Items:   capItems(items),
		Title:   name,
		SiteURL: "https://bsky.app/profile/" + actor,
	}, nil
}

func firstLine(s string) string {
	l, _, _ := strings.Cut(s, "\n")
	return l
}

// splitURI splits at://did/collection/rkey.
func splitURI(uri string) (did, collection, rkey string) {
	parts := strings.Split(strings.TrimPrefix(uri, "at://"), "/")
	for len(parts) < 3 {
		parts = append(parts, "")
	}
	return parts[0], parts[1], parts[2]
}

// --- Standard.site

type listRecords struct {
	Records []struct {
		URI   string `json:"uri"`
		Value struct {
			Site        string `json:"site"`
			Title       string `json:"title"`
			Path        string `json:"path"`
			Description string `json:"description"`
			TextContent string `json:"textContent"`
			PublishedAt string `json:"publishedAt"`
		} `json:"value"`
	} `json:"records"`
}

type getRecord struct {
	Value struct {
		URL  string `json:"url"`
		Name string `json:"name"`
	} `json:"value"`
}

func (f *Fetcher) standard(ctx context.Context, s Source) (Result, error) {
	actor, rest := atAddress(s.URL)
	if actor == "" {
		return Result{}, errors.New("a Standard.site source needs a handle or DID")
	}
	if f.Resolver == nil {
		return Result{}, errors.New("no way to look up an atproto handle")
	}
	did, pds, err := f.Resolver.Resolve(ctx, actor)
	if err != nil {
		return Result{}, fmt.Errorf("look up %s: %w", actor, err)
	}
	pds = strings.TrimRight(pds, "/")
	var pubURI string // the one publication this source follows; "" = all the author's
	if collection, rkey, ok := strings.Cut(rest, "/"); ok &&
		collection == "site.standard.publication" &&
		rkey != "" {
		pubURI = "at://" + did + "/site.standard.publication/" + rkey
	}
	var list listRecords
	q := url.Values{
		"repo":       {did},
		"collection": {"site.standard.document"},
		"limit":      {fmt.Sprint(pageSize)},
		"reverse":    {"true"},
	}
	if err := f.getJSON(ctx, pds+"/xrpc/com.atproto.repo.listRecords?"+q.Encode(), &list); err != nil {
		return Result{}, err
	}
	pubs := map[string]getRecord{} // publication at-uri → record, fetched once
	publication := func(uri string) getRecord {
		if p, ok := pubs[uri]; ok {
			return p
		}
		var p getRecord
		d, c, r := splitURI(uri)
		if c == "site.standard.publication" && r != "" {
			qq := url.Values{"repo": {d}, "collection": {c}, "rkey": {r}}
			_ = f.getJSON(
				ctx,
				pds+"/xrpc/com.atproto.repo.getRecord?"+qq.Encode(),
				&p,
			) // a missing publication only costs the link
		}
		pubs[uri] = p
		return p
	}
	var items []Item
	title, siteURL := "", ""
	for _, r := range list.Records {
		v := r.Value
		if pubURI != "" && v.Site != pubURI {
			continue
		}
		pub := publication(v.Site)
		if title == "" {
			title, siteURL = pub.Value.Name, pub.Value.URL
		}
		link := ""
		if pub.Value.URL != "" {
			link = strings.TrimRight(pub.Value.URL, "/") + "/" + strings.TrimLeft(v.Path, "/")
		}
		items = append(items, Item{
			ID: r.URI, Ref: r.URI, Title: clean(v.Title), URL: link, Author: pub.Value.Name,
			Published: parseTime(
				v.PublishedAt,
			), Summary: snippet(firstNonEmpty(v.Description, v.TextContent), 280), Content: strings.TrimSpace(v.TextContent),
		})
	}
	sortNewest(items)
	return Result{Items: capItems(items), Title: firstNonEmpty(title, actor), SiteURL: siteURL}, nil
}
