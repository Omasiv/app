package reader

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// UserAgent is sent with every request; generic on purpose.
const UserAgent = "Mozilla/5.0 (compatible; reader)"

const (
	maxBody      = 5 << 20
	fetchTimeout = 20 * time.Second
	maxItems     = 300 // kept per source
)

// Fetcher fetches feed sources. A zero Client takes a plain one.
type Fetcher struct {
	Client *http.Client
	// AppView is the Bluesky service that is asked for posts; "" = DefaultAppView.
	AppView string
	// Resolver finds the server of an atproto account. Without one, Standard.site sources can't be fetched.
	Resolver Resolver
	// Icons: a refresh also looks for the icon of each source's site (ADR 0152).
	Icons bool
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
const ParserVersion = 9

// Result is one fetch.
type Result struct {
	// NotModified: the server said nothing changed; Items is empty and the stored ones stay.
	NotModified bool
	Items       []Item
	// Title and SiteURL are what the feed calls itself; used when the subscription has none.
	Title, SiteURL string
	Validators     Validators
	// Icon is the source's own picture, when its server names one; "" otherwise.
	Icon string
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
	case KindFeed:
		res, err = f.feed(ctx, s, v)
	case KindBluesky:
		res, err = f.bluesky(ctx, s)
	case KindStandard:
		res, err = f.standard(ctx, s)
	default:
		return Result{}, fmt.Errorf("%w: %s", ErrUnsupportedKind, s.Kind)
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
	defer func() { _ = resp.Body.Close() }()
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

// getJSON reads the JSON answer of an API into out.
func (f *Fetcher) getJSON(ctx context.Context, rawURL string, out any) error {
	resp, err := f.get(ctx, rawURL, "application/json", Validators{})
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &StatusError{Code: resp.StatusCode}
	}
	b, err := readBody(resp)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, out); err != nil {
		return fmt.Errorf("the answer is not the expected JSON: %w", err)
	}
	return nil
}

func capItems(items []Item) []Item {
	if len(items) > maxItems {
		return items[:maxItems]
	}
	return items
}

// atAddress splits a Bluesky handle, DID or at:// address into its actor and the rest of the path.
func atAddress(s string) (actor, rest string) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "at://")
	s = strings.TrimPrefix(s, "@")
	actor, rest, _ = strings.Cut(s, "/")
	return actor, rest
}
