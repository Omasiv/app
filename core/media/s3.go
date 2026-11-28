package media

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// S3 uploads to an S3-compatible bucket (R2, S3, MinIO, B2, Wasabi...) with
// one SigV4-signed PUT. Keys come from the keychain and never appear in
// errors.
type S3 struct {
	Endpoint  string // https://host[:port]; no bucket
	Bucket    string
	Region    string // "" = us-east-1
	PublicURL string // base URL objects are served from
	AccessKey string
	Secret    string
	Client    *http.Client     // nil = http.DefaultClient
	Now       func() time.Time // nil = time.Now
}

// ErrS3 wraps every upload failure.
var ErrS3 = errors.New("media: upload failed")

// Key joins a prefix (with {year} and {month} filled in) and a file name.
func Key(prefix, name string, now time.Time) string {
	prefix = strings.NewReplacer("{year}", now.Format("2006"), "{month}", now.Format("01")).
		Replace(strings.Trim(prefix, "/"))
	if prefix == "" {
		return name
	}
	return prefix + "/" + name
}

// Put stores data at key and returns the object's public URL.
func (s S3) Put(ctx context.Context, key string, data []byte, mime string) (string, error) {
	u, err := s.objectURL(key)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, u.String(), bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrS3, err)
	}
	req.ContentLength = int64(len(data))
	req.Header.Set("Content-Type", mime)
	now := time.Now
	if s.Now != nil {
		now = s.Now
	}
	s.sign(req, data, now().UTC())
	client := s.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // the URL carries no secret, but keep messages short
		}
		return "", fmt.Errorf("%w: could not reach %s: %v", ErrS3, u.Host, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode/100 != 2 {
		var e struct {
			Code string `xml:"Code"`
		}
		_ = xml.Unmarshal(body, &e)
		why := e.Code
		if why == "" {
			why = http.StatusText(resp.StatusCode)
		}
		return "", fmt.Errorf("%w: bucket %s answered %d %s", ErrS3, s.Bucket, resp.StatusCode, why)
	}
	return strings.TrimSuffix(s.PublicURL, "/") + "/" + escapePath(key), nil
}

// Delete removes the object at key. S3 answers 204 whether or not it existed.
func (s S3) Delete(ctx context.Context, key string) error {
	u, err := s.objectURL(key)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, u.String(), nil)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrS3, err)
	}
	now := time.Now
	if s.Now != nil {
		now = s.Now
	}
	s.sign(req, nil, now().UTC())
	client := s.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return fmt.Errorf("%w: could not reach %s: %v", ErrS3, u.Host, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode/100 != 2 {
		var e struct {
			Code string `xml:"Code"`
		}
		_ = xml.Unmarshal(body, &e)
		why := e.Code
		if why == "" {
			why = http.StatusText(resp.StatusCode)
		}
		return fmt.Errorf("%w: bucket %s answered %d %s", ErrS3, s.Bucket, resp.StatusCode, why)
	}
	return nil
}

// objectURL is virtual-hosted style for AWS, path style elsewhere (R2,
// MinIO and most others).
func (s S3) objectURL(key string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSuffix(s.Endpoint, "/"))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return nil, fmt.Errorf("%w: endpoint %q is not an http(s) URL", ErrS3, s.Endpoint)
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf(
			"%w: endpoint must not contain credentials, a query or a fragment",
			ErrS3,
		)
	}
	if strings.HasSuffix(u.Hostname(), "amazonaws.com") {
		u.Host = s.Bucket + "." + u.Host
		u.Path = "/" + key
	} else {
		u.Path = "/" + s.Bucket + "/" + key
	}
	u.RawPath = escapePath(u.Path)
	return u, nil
}

// sign adds SigV4 headers for service s3, signing every header set on req.
func (s S3) sign(req *http.Request, body []byte, t time.Time) {
	region := s.Region
	if region == "" {
		region = "us-east-1"
	}
	payload := sha256.Sum256(body)
	amzDate := t.Format("20060102T150405Z")
	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("X-Amz-Content-Sha256", hex.EncodeToString(payload[:]))
	req.Header.Set(
		"Authorization",
		authorization(req, s.AccessKey, s.Secret, region, hex.EncodeToString(payload[:]), t),
	)
}

func authorization(
	req *http.Request,
	accessKey, secret, region, payloadHash string,
	t time.Time,
) string {
	headers := map[string]string{"host": req.URL.Host}
	for k, v := range req.Header {
		if lk := strings.ToLower(k); lk != "authorization" {
			headers[lk] = strings.TrimSpace(strings.Join(v, ","))
		}
	}
	names := make([]string, 0, len(headers))
	for k := range headers {
		names = append(names, k)
	}
	sort.Strings(names)
	var canonHeaders strings.Builder
	for _, k := range names {
		canonHeaders.WriteString(k + ":" + headers[k] + "\n")
	}
	signed := strings.Join(names, ";")
	uri := req.URL.EscapedPath()
	if uri == "" {
		uri = "/"
	}
	canonical := strings.Join(
		[]string{
			req.Method,
			uri,
			canonicalQuery(req.URL.Query()),
			canonHeaders.String(),
			signed,
			payloadHash,
		},
		"\n",
	)
	day := t.Format("20060102")
	scope := day + "/" + region + "/s3/aws4_request"
	sum := sha256.Sum256([]byte(canonical))
	toSign := "AWS4-HMAC-SHA256\n" + t.Format(
		"20060102T150405Z",
	) + "\n" + scope + "\n" + hex.EncodeToString(
		sum[:],
	)
	key := hmacSHA([]byte("AWS4"+secret), day)
	key = hmacSHA(key, region)
	key = hmacSHA(key, "s3")
	key = hmacSHA(key, "aws4_request")
	sig := hex.EncodeToString(hmacSHA(key, toSign))
	return "AWS4-HMAC-SHA256 Credential=" + accessKey + "/" + scope + ", SignedHeaders=" + signed + ", Signature=" + sig
}

func canonicalQuery(q url.Values) string {
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		vs := append([]string{}, q[k]...)
		sort.Strings(vs)
		for _, v := range vs {
			parts = append(parts, uriEncode(k)+"="+uriEncode(v))
		}
	}
	return strings.Join(parts, "&")
}

func hmacSHA(key []byte, data string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(data))
	return h.Sum(nil)
}

// uriEncode is SigV4's encoding: everything but A-Z a-z 0-9 - _ . ~ as %XX.
func uriEncode(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' ||
			c == '_' ||
			c == '.' ||
			c == '~' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func escapePath(p string) string {
	segs := strings.Split(p, "/")
	for i, s := range segs {
		segs[i] = uriEncode(s)
	}
	return strings.Join(segs, "/")
}

// ReadPreview reads a bounded object from the configured bucket.
func (s S3) ReadPreview(ctx context.Context, key string) ([]byte, error) {
	u, err := s.objectURL(key)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	now := s.Now
	if now == nil {
		now = time.Now
	}
	s.sign(req, nil, now().UTC())
	client := s.Client
	if client == nil {
		client = http.DefaultClient
	}
	noRedirect := *client
	noRedirect.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := noRedirect.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: could not read preview from %s", ErrS3, u.Host)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: bucket %s answered %d", ErrS3, s.Bucket, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxInput+1))
	if err != nil {
		return nil, fmt.Errorf("read preview: %w", err)
	}
	if len(data) > MaxInput {
		return nil, fmt.Errorf("file exceeds the 20 MiB preview limit")
	}
	return data, nil
}
