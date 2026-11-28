package media

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"strings"
	"time"
)

// ErrObjectExists means a conditional create found an object at the key.
var ErrObjectExists = errors.New("media: object already exists")

// ReadObject reads one object and enforces limit even when storage omits or
// lies about Content-Length. It returns the object's media type when present.
func (s S3) ReadObject(ctx context.Context, key string, limit int64) ([]byte, string, error) {
	if err := validateObjectKey(key); err != nil || limit <= 0 {
		return nil, "", fmt.Errorf("%w: invalid object read request", ErrS3)
	}
	u, err := s.objectURL(key)
	if err != nil {
		return nil, "", fmt.Errorf("%w: invalid object read request", ErrS3)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, "", fmt.Errorf("%w: invalid object read request", ErrS3)
	}
	s.sign(req, nil, s.nowUTC())
	resp, err := s.transferClient().Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, "", ctx.Err()
		}
		return nil, "", fmt.Errorf("%w: could not read object", ErrS3)
	}
	defer resp.Body.Close()
	if resp.ContentLength > limit {
		return nil, "", fmt.Errorf("%w: object exceeds size limit", ErrS3)
	}
	if resp.StatusCode/100 != 2 {
		return nil, "", fmt.Errorf("%w: storage returned HTTP %d", ErrS3, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		if ctx.Err() != nil {
			return nil, "", ctx.Err()
		}
		return nil, "", fmt.Errorf("%w: could not read object", ErrS3)
	}
	if int64(len(body)) > limit {
		return nil, "", fmt.Errorf("%w: object exceeds size limit", ErrS3)
	}
	contentType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	return body, contentType, nil
}

// PutIfAbsent stores data only if key does not exist and returns its public URL.
// Providers that do not honor If-None-Match must reject this request; callers
// must never fall back to an unconditional overwrite.
func (s S3) PutIfAbsent(
	ctx context.Context,
	key string,
	data []byte,
	mediaType string,
) (string, error) {
	if err := validateObjectKey(key); err != nil || strings.TrimSpace(s.PublicURL) == "" {
		return "", fmt.Errorf("%w: invalid conditional object write request", ErrS3)
	}
	u, err := s.objectURL(key)
	if err != nil {
		return "", fmt.Errorf("%w: invalid conditional object write request", ErrS3)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, u.String(), bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("%w: invalid conditional object write request", ErrS3)
	}
	req.ContentLength = int64(len(data))
	req.Header.Set("Content-Type", mediaType)
	req.Header.Set("If-None-Match", "*")
	s.sign(req, data, s.nowUTC())
	resp, err := s.transferClient().Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("%w: could not write object", ErrS3)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusPreconditionFailed || resp.StatusCode == http.StatusConflict {
		return "", ErrObjectExists
	}
	if resp.StatusCode/100 != 2 {
		return "", fmt.Errorf("%w: storage returned HTTP %d", ErrS3, resp.StatusCode)
	}
	return strings.TrimSuffix(s.PublicURL, "/") + "/" + escapePath(key), nil
}

func (s S3) transferClient() *http.Client {
	client := http.DefaultClient
	if s.Client != nil {
		client = s.Client
	}
	copy := *client
	copy.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &copy
}

func (s S3) nowUTC() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func validateObjectKey(key string) error {
	if key == "" || strings.Contains(key, `\`) || strings.HasPrefix(key, "/") ||
		!fs.ValidPath(key) ||
		strings.ContainsAny(key, "\x00\r\n") {
		return fmt.Errorf("invalid object key")
	}
	return nil
}
