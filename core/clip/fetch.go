// Package clip fetches web pages and turns them into saved copies: the
// readable text as Markdown, plus Hacker News item resolution. Pure Go;
// the caller passes the HTTP client.
package clip

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"time"
)

// UserAgent is sent with every request; generic on purpose.
const UserAgent = "Mozilla/5.0 (compatible; reader)"

const (
	maxBody      = 5 << 20 // 5 MiB
	fetchTimeout = 20 * time.Second
)

var (
	ErrNotHTML   = errors.New("clip: not an HTML page")
	ErrTooLarge  = errors.New("clip: page larger than 5 MiB")
	ErrNoContent = errors.New("clip: no readable content")
)

// StatusError is a non-2xx response.
type StatusError struct{ Code int }

func (e *StatusError) Error() string {
	return fmt.Sprintf("clip: HTTP %d %s", e.Code, http.StatusText(e.Code))
}

// Page is a fetched HTML page.
type Page struct {
	URL         string // final URL, after redirects
	HTML        []byte
	ContentType string
}

// Fetch GETs rawURL with c and returns the page if it is HTML and at most 5 MiB.
func Fetch(ctx context.Context, c *http.Client, rawURL string) (Page, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return Page{}, fmt.Errorf("clip: fetch: %w", err)
	}
	if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
		return Page{}, fmt.Errorf(
			"clip: fetch %s: only http and https links can be saved",
			req.URL.Scheme,
		)
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	resp, err := c.Do(req)
	if err != nil {
		return Page{}, fmt.Errorf("clip: fetch: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return Page{}, &StatusError{Code: resp.StatusCode}
	}
	ct := resp.Header.Get("Content-Type")
	if mt, _, _ := mime.ParseMediaType(ct); mt != "text/html" && mt != "application/xhtml+xml" {
		return Page{}, fmt.Errorf("%w (%s)", ErrNotHTML, ct)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return Page{}, fmt.Errorf("clip: fetch: %w", err)
	}
	if len(body) > maxBody {
		return Page{}, ErrTooLarge
	}
	return Page{URL: resp.Request.URL.String(), HTML: body, ContentType: ct}, nil
}
