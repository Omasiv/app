package devto

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/Omasiv/app/core/longform"
	"github.com/Omasiv/app/core/posterr"
)

const defaultBase = "https://dev.to"

var (
	// ErrUnauthorized: dev.to refused the key (401).
	ErrUnauthorized = errors.New("devto: the API key was refused")
	// ErrNoURL: dev.to created the article but sent no address for it.
	ErrNoURL = errors.New("devto: dev.to created the article but sent no address for it")
)

// Client talks to dev.to with one API key. The key is the shell's: it is passed in per client and never stored by the
// core.
type Client struct {
	key  string
	hc   *http.Client
	base string
}

// NewClient returns a client. A nil hc gets a client with a timeout.
func NewClient(key string, hc *http.Client) *Client {
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	return &Client{key: strings.TrimSpace(key), hc: hc, base: defaultBase}
}

// Created is an article dev.to made.
type Created struct {
	ID  int64
	URL string
}

func (c *Client) do(ctx context.Context, method, path string, body any) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, rd)
	if err != nil {
		return nil, err
	}
	req.Header.Set("api-key", c.key)
	req.Header.Set("Accept", "application/vnd.forem.api-v1+json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("devto %s: %w", method, err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return nil, ErrUnauthorized
	case resp.StatusCode/100 != 2:
		return nil, posterr.FromResponse(resp, time.Now(),
			fmt.Errorf("devto %s: %s: %s", method, resp.Status, bytes.TrimSpace(data[:min(len(data), 300)])))
	}
	return data, nil
}

// Me returns the username the key belongs to. It is how a key is checked.
func (c *Client) Me(ctx context.Context) (string, error) {
	data, err := c.do(ctx, http.MethodGet, "/api/users/me", nil)
	if err != nil {
		return "", err
	}
	var u struct {
		Username string `json:"username"`
	}
	if err := json.Unmarshal(data, &u); err != nil || u.Username == "" {
		return "", errors.New("devto: who the key belongs to: unexpected answer")
	}
	return u.Username, nil
}

// Create posts an article, as a draft unless publish is true.
func (c *Client) Create(ctx context.Context, a longform.Article, publish bool) (Created, error) {
	art := map[string]any{
		"title":         a.Title,
		"body_markdown": a.Markdown,
		"published":     publish,
		"canonical_url": a.CanonicalURL,
	}
	if tags := CleanTags(a.Tags); len(tags) > 0 {
		art["tags"] = tags
	}
	if a.Cover != "" {
		art["main_image"] = a.Cover
	}
	if a.Description != "" {
		art["description"] = a.Description
	}
	data, err := c.do(ctx, http.MethodPost, "/api/articles", map[string]any{"article": art})
	if err != nil {
		return Created{}, err
	}
	var out struct {
		ID  int64  `json:"id"`
		URL string `json:"url"`
	}
	readErr := json.Unmarshal(data, &out)
	if out.URL == "" {
		if readErr != nil {
			// The article may exist, so the caller must not link it; the read failure is kept with the sentinel.
			return Created{}, errors.Join(ErrNoURL, fmt.Errorf("the answer could not be read: %w", readErr))
		}
		return Created{ID: out.ID}, ErrNoURL
	}
	return Created{ID: out.ID, URL: out.URL}, nil
}

// Find looks for the account's article with this canonical address, published or not. ok is false when there is none.
func (c *Client) Find(ctx context.Context, canonicalURL string) (made Created, ok bool, err error) {
	const perPage, maxPages = 100, 10
	for page := 1; page <= maxPages; page++ {
		data, err := c.do(ctx, http.MethodGet, fmt.Sprintf("/api/articles/me/all?per_page=%d&page=%d", perPage, page), nil)
		if err != nil {
			return Created{}, false, err
		}
		var rows []struct {
			ID        int64  `json:"id"`
			URL       string `json:"url"`
			Canonical string `json:"canonical_url"`
		}
		if err := json.Unmarshal(data, &rows); err != nil {
			return Created{}, false, errors.New("devto: the account's articles: unexpected answer")
		}
		for _, r := range rows {
			if r.Canonical == canonicalURL && r.URL != "" {
				return Created{ID: r.ID, URL: r.URL}, true, nil
			}
		}
		if len(rows) < perPage {
			break
		}
	}
	return Created{}, false, nil
}

// CleanTags makes tags dev.to accepts: lower case, letters and digits only, no empties or repeats, the first four.
func CleanTags(tags []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, t := range tags {
		var b strings.Builder
		for _, r := range strings.ToLower(t) {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				b.WriteRune(r)
			}
		}
		if s := b.String(); s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	if len(out) > 4 {
		out = out[:4]
	}
	return out
}
