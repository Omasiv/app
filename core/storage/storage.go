// Package storage talks to S3-compatible object storage (AWS S3, Cloudflare R2, MinIO, B2 and
// others) with SigV4-signed requests over net/http. It has no SDK and no cgo.
//
// Keys are the caller's secret material: they are passed in, never stored, and never appear in an
// error. Requests are never followed across redirects, because a signed request must not be sent
// on to another host.
package storage

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Omasiv/app/core/repo"
)

// S3 is one bucket on one S3-compatible endpoint.
type S3 struct {
	Endpoint  string // https://host[:port], no bucket
	Bucket    string
	Region    string // "" means us-east-1
	PublicURL string // base URL the objects are served from
	AccessKey string
	Secret    string
	Client    *http.Client     // nil means a 30-second client
	Now       func() time.Time // nil means time.Now
}

// ErrExists means a conditional create found an object at the key. The caller must not fall back
// to an unconditional write.
var ErrExists = errors.New("storage: object already exists")

// Object describes a listed object without its contents.
type Object struct {
	Key          string
	Size         int64
	LastModified time.Time // zero when the storage doesn't say
}

// Page is one listing page. NextToken is empty on the last page.
type Page struct {
	Objects   []Object
	NextToken string
}

// Key joins a prefix and a file name. The prefix may use {year} and {month}, filled from now.
func Key(prefix, name string, now time.Time) string {
	prefix = strings.NewReplacer("{year}", now.Format("2006"), "{month}", now.Format("01")).
		Replace(strings.Trim(prefix, "/"))
	if prefix == "" {
		return name
	}
	return prefix + "/" + name
}

// Put stores data at key, replacing any object there, and returns the object's public URL.
func (s S3) Put(ctx context.Context, key string, data []byte, mediaType string) (string, error) {
	if err := validateKey(key); err != nil {
		return "", err
	}
	hdr := http.Header{"Content-Type": {mediaType}}
	resp, err := s.call(ctx, http.MethodPut, key, nil, data, hdr)
	if err != nil {
		return "", err
	}
	_ = resp.Body.Close()
	return s.publicURL(key), nil
}

// PutIfAbsent stores data only if key does not exist, and returns its public URL. Providers that do
// not honour If-None-Match must reject the request; a conflict is ErrExists.
func (s S3) PutIfAbsent(ctx context.Context, key string, data []byte, mediaType string) (string, error) {
	if err := validateKey(key); err != nil {
		return "", err
	}
	if strings.TrimSpace(s.PublicURL) == "" {
		return "", &repo.Error{Code: repo.CodeInvalid, Err: errors.New("the public URL is needed")}
	}
	hdr := http.Header{"Content-Type": {mediaType}, "If-None-Match": {"*"}}
	resp, err := s.do(ctx, http.MethodPut, key, nil, data, hdr)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusPreconditionFailed || resp.StatusCode == http.StatusConflict {
		return "", ErrExists
	}
	if err := s.statusCheck(resp); err != nil {
		return "", err
	}
	return s.publicURL(key), nil
}

// Delete removes the object at key. S3 answers success whether or not the object existed.
func (s S3) Delete(ctx context.Context, key string) error {
	if err := validateKey(key); err != nil {
		return err
	}
	resp, err := s.call(ctx, http.MethodDelete, key, nil, nil, nil)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	return nil
}

// Read returns the object at key, failing when it is larger than limit. The limit holds even when
// the storage omits or misstates Content-Length. The media type comes back when the storage sends one.
func (s S3) Read(ctx context.Context, key string, limit int64) ([]byte, string, error) {
	if err := validateKey(key); err != nil {
		return nil, "", err
	}
	if limit <= 0 {
		return nil, "", &repo.Error{Code: repo.CodeInvalid, Err: errors.New("the read limit must be positive")}
	}
	resp, err := s.call(ctx, http.MethodGet, key, nil, nil, nil)
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.ContentLength > limit {
		return nil, "", fmt.Errorf("storage: object exceeds the %d-byte limit", limit)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, "", &repo.Error{Code: repo.CodeNetwork, Err: errors.New("could not read the object")}
	}
	if int64(len(body)) > limit {
		return nil, "", fmt.Errorf("storage: object exceeds the %d-byte limit", limit)
	}
	mt, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	return body, mt, nil
}

// List returns one listing page under prefix. Pass the previous page's NextToken to continue.
func (s S3) List(ctx context.Context, prefix, token string) (Page, error) {
	q := url.Values{"list-type": {"2"}, "max-keys": {"100"}, "prefix": {prefix}}
	if token != "" {
		q.Set("continuation-token", token)
	}
	resp, err := s.call(ctx, http.MethodGet, "", q, nil, nil)
	if err != nil {
		return Page{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	var result struct {
		Truncated bool   `xml:"IsTruncated"`
		Next      string `xml:"NextContinuationToken"`
		Objects   []struct {
			Key          string    `xml:"Key"`
			Size         int64     `xml:"Size"`
			LastModified time.Time `xml:"LastModified"`
		} `xml:"Contents"`
	}
	if err := xml.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil {
		return Page{}, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("invalid listing response")}
	}
	if result.Truncated && result.Next == "" {
		return Page{}, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("listing is missing its continuation token")}
	}
	page := Page{}
	for _, o := range result.Objects {
		page.Objects = append(page.Objects, Object{Key: o.Key, Size: o.Size, LastModified: o.LastModified})
	}
	if result.Truncated {
		page.NextToken = result.Next
	}
	return page, nil
}

// publicURL is where a stored object is served from.
func (s S3) publicURL(key string) string {
	return strings.TrimSuffix(s.PublicURL, "/") + "/" + escapePath(key)
}

// do performs one signed request and returns the answer whatever its status. The caller closes the
// body. key "" addresses the bucket.
func (s S3) do(ctx context.Context, method, key string, query url.Values, body []byte, hdr http.Header) (*http.Response, error) {
	u, err := s.objectURL(key)
	if err != nil {
		return nil, err
	}
	if query != nil {
		u.RawQuery = query.Encode()
	}
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), rdr)
	if err != nil {
		return nil, &repo.Error{Code: repo.CodeInvalid, Err: errors.New("invalid request")}
	}
	if body != nil {
		req.ContentLength = int64(len(body))
	}
	for k, v := range hdr {
		req.Header[k] = v
	}
	s.sign(req, body, s.now())
	resp, err := s.client().Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, &repo.Error{Code: repo.CodeNetwork, Err: fmt.Errorf("could not reach %s", u.Host)}
	}
	return resp, nil
}

// call is do plus the status check: a 2xx answer comes back open for reading, anything else is an error.
func (s S3) call(ctx context.Context, method, key string, query url.Values, body []byte, hdr http.Header) (*http.Response, error) {
	resp, err := s.do(ctx, method, key, query, body, hdr)
	if err != nil {
		return nil, err
	}
	if err := s.statusCheck(resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// statusCheck returns nil for a 2xx answer and drains and closes the body otherwise. The message is the storage's own
// error code and its sentence on it, which often is the only thing that says what to change. It never holds the keys.
func (s S3) statusCheck(resp *http.Response) error {
	if resp.StatusCode/100 == 2 {
		return nil
	}
	defer func() { _ = resp.Body.Close() }()
	var e struct {
		Code    string `xml:"Code"`
		Message string `xml:"Message"`
	}
	_ = xml.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&e)
	why := e.Code
	if why == "" {
		why = http.StatusText(resp.StatusCode)
	}
	if msg := s.withoutKeys(e.Message); msg != "" {
		why += ": " + msg
	}
	switch resp.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return &repo.Error{Code: repo.CodeAuth, Err: fmt.Errorf("storage refused the keys: %s", why)}
	case http.StatusNotFound:
		return &repo.Error{Code: repo.CodeNotFound, Err: fmt.Errorf("not found: %s", why)}
	}
	return &repo.Error{Code: repo.CodeNetwork, Err: fmt.Errorf("storage answered %d: %s", resp.StatusCode, why)}
}

// maxMessage is how much of a storage's own sentence an error keeps, in characters.
const maxMessage = 200

// withoutKeys is the storage's sentence on one line, cut short, with the keys taken out in case it repeats them.
func (s S3) withoutKeys(msg string) string {
	msg = strings.Join(strings.Fields(msg), " ")
	for _, k := range []string{s.Secret, s.AccessKey} {
		if k != "" {
			msg = strings.ReplaceAll(msg, k, "…")
		}
	}
	if r := []rune(msg); len(r) > maxMessage {
		msg = string(r[:maxMessage]) + "…"
	}
	return msg
}

func (s S3) client() *http.Client {
	c := s.Client
	if c == nil {
		c = &http.Client{Timeout: 30 * time.Second}
	}
	copied := *c
	copied.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &copied
}

func (s S3) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// objectURL is virtual-hosted style on AWS and path style elsewhere (R2, MinIO and most others).
// key "" addresses the bucket itself.
func (s S3) objectURL(key string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSuffix(s.Endpoint, "/"))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return nil, &repo.Error{Code: repo.CodeInvalid, Err: errors.New("the endpoint must be an http(s) URL")}
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, &repo.Error{Code: repo.CodeInvalid, Err: errors.New("the endpoint must not carry credentials, a query or a fragment")}
	}
	if strings.HasSuffix(u.Hostname(), "amazonaws.com") {
		u.Host = s.Bucket + "." + u.Host
		u.Path = "/" + key
	} else {
		u.Path = "/" + s.Bucket
		if key != "" {
			u.Path += "/" + key
		}
	}
	u.RawPath = escapePath(u.Path)
	return u, nil
}

// validateKey rejects keys that could escape the bucket path or break a request line.
func validateKey(key string) error {
	if key == "" || strings.Contains(key, `\`) || strings.HasPrefix(key, "/") ||
		!fs.ValidPath(key) || strings.ContainsAny(key, "\x00\r\n") {
		return &repo.Error{Code: repo.CodeInvalid, Err: errors.New("invalid object key")}
	}
	return nil
}
