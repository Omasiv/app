// Package feedcheck fetches a site's deployed feed and reports what it finds (ADR 0093). It reads only what the site
// serves now and changes nothing.
package feedcheck

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Omasiv/app/core/reader"
)

// States of a check.
const (
	OK          = "ok"
	Warning     = "warning"
	NotFound    = "notFound"
	NotAFeed    = "notAFeed"
	Unreachable = "unreachable"
	Neutral     = "neutral"
)

const (
	maxBody = 5 << 20
	timeout = 15 * time.Second
)

// Expect is what the site's config says the feed should show. Zero values are not checked.
type Expect struct {
	Title string
	Limit int
}

// Result is what the check found.
type Result struct {
	State   string
	URL     string // the address that was fetched
	Title   string
	Items   int
	Message string
}

// Check fetches path under siteURL and compares the feed with want. hc nil uses a default client.
func Check(ctx context.Context, hc *http.Client, siteURL, path string, want Expect) Result {
	base := strings.TrimRight(strings.TrimSpace(siteURL), "/")
	u, err := url.Parse(base + path)
	if err != nil || base == "" || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return Result{State: Neutral, Message: "Set the site's address to check the feed."}
	}
	if hc == nil {
		hc = &http.Client{Timeout: timeout}
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	nonce, err := randomHex()
	if err != nil {
		return Result{State: Unreachable, Message: err.Error()}
	}
	q := u.Query()
	q.Set("r", nonce)
	u.RawQuery = q.Encode()
	res := Result{URL: u.String()}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		res.State, res.Message = Unreachable, err.Error()
		return res
	}
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := hc.Do(req)
	if err != nil {
		res.State, res.Message = Unreachable, "The site could not be reached."
		return res
	}
	defer func() { _ = resp.Body.Close() }()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		res.State, res.Message = NotFound, fmt.Sprintf("The site has no feed at %s.", path)
		return res
	case resp.StatusCode != http.StatusOK:
		res.State, res.Message = Unreachable, fmt.Sprintf("The site answered %d.", resp.StatusCode)
		return res
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		res.State, res.Message = Unreachable, "The feed could not be read."
		return res
	}
	if len(body) > maxBody {
		res.State, res.Message = NotAFeed, "The feed is larger than the check reads."
		return res
	}
	f, err := reader.ParseFeed(body, base+"/")
	if err != nil {
		res.State, res.Message = NotAFeed, "The file at that address is not an RSS, Atom or JSON feed."
		return res
	}
	res.Title, res.Items = f.Title, len(f.Items)
	res.State = OK
	var problems []string
	if res.Items == 0 {
		problems = append(problems, "the feed has no items")
	}
	if want.Limit > 0 && res.Items > want.Limit {
		problems = append(problems, fmt.Sprintf("it has %d items, more than the limit of %d", res.Items, want.Limit))
	}
	if want.Title != "" && res.Title != want.Title {
		problems = append(problems, fmt.Sprintf("its title is %q, not %q", res.Title, want.Title))
	}
	if len(problems) > 0 {
		res.State = Warning
		res.Message = "The feed is live, but " + strings.Join(problems, "; ") + "."
		return res
	}
	res.Message = "The feed is live and matches the site's settings."
	return res
}

var errRand = errors.New("feedcheck: no random source")

func randomHex() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", errRand
	}
	return hex.EncodeToString(b), nil
}
