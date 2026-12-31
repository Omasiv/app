package micropub

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Omasiv/app/core/posterr"
)

var (
	// ErrUnauthorized: the server refused the token (401 or 403).
	ErrUnauthorized = errors.New("micropub: the token was refused")
	// ErrNoLocation: the server created the entry but sent no address for it.
	ErrNoLocation = errors.New("micropub: the server created the post but sent no address for it")
)

// Client talks to one Micropub endpoint with one access token. The token is the shell's: it is passed in per client
// and never stored by the core.
type Client struct {
	endpoint, token string
	hc              *http.Client
}

// NewClient returns a client. endpoint is the Micropub endpoint's https address. A nil hc uses a 20-second timeout.
func NewClient(endpoint, token string, hc *http.Client) *Client {
	if hc == nil {
		hc = &http.Client{Timeout: 20 * time.Second}
	}
	return &Client{endpoint: strings.TrimSpace(endpoint), token: token, hc: hc}
}

// Endpoint is the address the client posts to.
func (c *Client) Endpoint() string { return c.endpoint }

// Config is what the server says about itself.
type Config struct {
	MediaEndpoint string `json:"media-endpoint"`
}

// Entry is a post to create. Name is the title (empty for a note); Categories become tags.
type Entry struct {
	Content    string
	Name       string
	Categories []string
	// Photos are images by address (photo[]); the server fetches them.
	Photos []Photo
}

// Photo is one image of an entry. Alt goes as mp-photo-alt[], which Micro.blog reads and other servers ignore.
type Photo struct {
	URL, Alt string
}

func (c *Client) do(ctx context.Context, req *http.Request) (*http.Response, []byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req = req.WithContext(ctx)
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("micropub %s: %w", req.Method, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return resp, body, ErrUnauthorized
	case resp.StatusCode/100 != 2:
		return resp, body, posterr.FromResponse(resp, time.Now(), fmt.Errorf("micropub %s: %s: %s", req.Method, resp.Status,
			bytes.TrimSpace(body[:min(len(body), 300)])))
	}
	return resp, body, nil
}

// Config asks the endpoint for its configuration. It is also how a token is checked.
func (c *Client) Config(ctx context.Context) (Config, error) {
	u, err := url.Parse(c.endpoint)
	if err != nil {
		return Config{}, fmt.Errorf("micropub: the endpoint is not an address: %w", err)
	}
	q := u.Query()
	q.Set("q", "config")
	u.RawQuery = q.Encode()
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return Config{}, err
	}
	req.Header.Set("Accept", "application/json")
	_, body, err := c.do(ctx, req)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	// A server that answers the query with something else still has a working token.
	_ = json.Unmarshal(body, &cfg)
	return cfg, nil
}

// Create posts an entry and returns its address (the Location header).
func (c *Client) Create(ctx context.Context, e Entry) (string, error) {
	form := url.Values{"h": {"entry"}}
	if e.Content != "" {
		form.Set("content", e.Content)
	}
	if e.Name != "" {
		form.Set("name", e.Name)
	}
	for _, cat := range e.Categories {
		form.Add("category[]", cat)
	}
	for _, p := range e.Photos {
		form.Add("photo[]", p.URL)
		form.Add("mp-photo-alt[]", p.Alt)
	}
	req, err := http.NewRequest(http.MethodPost, c.endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, _, err := c.do(ctx, req)
	if err != nil {
		return "", err
	}
	loc := strings.TrimSpace(resp.Header.Get("Location"))
	if loc == "" {
		return "", ErrNoLocation
	}
	return loc, nil
}
