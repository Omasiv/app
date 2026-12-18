// Package buildmarker is the small file a built site serves, so a publish can be seen on the live site without a host
// integration (ADR 0088). Each publish writes a fresh random token; the live site is checked for it.
package buildmarker

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/Omasiv/app/core/repo"
)

// Name is the marker's file name, and Served is where the built site serves it.
const (
	Name   = "omasiv-build.json"
	Served = "/omasiv-build.json"
)

// Result of a live check.
const (
	Success = "success" // the live site serves the published token
	Pending = "pending" // the live site serves another token; the deploy may still be running
	Neutral = "neutral" // no marker, no address, or a generator with no marker
	Unknown = "unknown" // the live site could not be read
)

const requestTimeout = 15 * time.Second

var tokenPattern = regexp.MustCompile(`"build":"([0-9a-f]{32})"`)

// Path returns where the generator keeps the marker, in the site. input is the Eleventy input folder ("." when it is the
// root); other generators ignore it. It returns false for a generator with no marker.
func Path(generator, input string) (string, bool) {
	switch generator {
	case "astro":
		return "public/" + Name, true
	case "hugo", "zola":
		return "static/" + Name, true
	case "jekyll":
		return Name, true
	case "eleventy":
		return path.Join(input, "omasiv-build.11ty.cjs"), true
	}
	return "", false
}

// NewToken returns a fresh random token: 32 lower-case hex digits.
func NewToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Render returns the marker file for a generator with token. Eleventy renders the same JSON from a template.
func Render(generator, token string) []byte {
	if generator == "eleventy" {
		return []byte("// omasiv-build\n" +
			"// Written by Omasiv (ADR 0088). Turning the build marker off removes this file.\n" +
			"module.exports = class {\n" +
			"  data() {\n" +
			"    return { permalink: '" + Served + "', eleventyExcludeFromCollections: true };\n" +
			"  }\n\n" +
			"  render() {\n" +
			"    return '{\"build\":\"" + token + "\"}\\n';\n" +
			"  }\n" +
			"};\n")
	}
	return []byte(`{"build":"` + token + "\"}\n")
}

// Owned reports whether the file at p is the app's marker: its token renders back to exactly the file. It returns the
// token when it is. A file the site wrote, or one edited by hand, is not owned.
func Owned(site fs.FS, generator, p string) (token string, owned bool, err error) {
	b, err := fs.ReadFile(site, p)
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	m := tokenPattern.FindSubmatch(b)
	if m == nil {
		return "", false, nil
	}
	token = string(m[1])
	if !bytes.Equal(b, Render(generator, token)) {
		return "", false, nil
	}
	return token, true, nil
}

// Live fetches the marker the live site serves at address and returns its token. address is the site's address, as the
// shell gives it; a random query string avoids caches.
func Live(ctx context.Context, hc *http.Client, address string) (string, error) {
	if hc == nil {
		hc = &http.Client{Timeout: requestTimeout}
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	u, err := url.Parse(strings.TrimRight(address, "/") + Served)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", &repo.Error{Code: repo.CodeInvalid, Err: errors.New("the live address must be an absolute http or https address")}
	}
	nonce, err := NewToken()
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("r", nonce)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", &repo.Error{Code: repo.CodeInvalid, Err: err}
	}
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := hc.Do(req)
	if err != nil {
		return "", &repo.Error{Code: repo.CodeNetwork, Err: errors.New("could not reach the live site")}
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", &repo.Error{Code: repo.CodeNetwork, Err: fmt.Errorf("the live site answered %d", resp.StatusCode)}
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if err != nil {
		return "", &repo.Error{Code: repo.CodeNetwork, Err: errors.New("could not read the live site's marker")}
	}
	m := tokenPattern.FindSubmatch(b)
	if m == nil {
		return "", &repo.Error{Code: repo.CodeNetwork, Err: errors.New("the live site has no build marker")}
	}
	return string(m[1]), nil
}

// Check compares the published token with the live one. It never reports a failure: a mismatch may only mean the deploy
// is still running.
func Check(published, live string, liveErr error) string {
	switch {
	case liveErr != nil:
		return Unknown
	case live == published:
		return Success
	default:
		return Pending
	}
}
