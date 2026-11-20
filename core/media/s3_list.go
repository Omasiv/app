package media

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// S3Object describes a listed object without its contents.
type S3Object struct {
	Key          string
	Size         int64
	LastModified time.Time // zero when the storage doesn't say
}

// S3ObjectPage holds objects and the token for the next page, if any.
type S3ObjectPage struct {
	Objects   []S3Object
	NextToken string
}

// ListObjects returns one signed listing page under prefix.
func (s S3) ListObjects(ctx context.Context, prefix, token string) (S3ObjectPage, error) {
	u, err := s.objectURL("")
	if err != nil {
		return S3ObjectPage{}, err
	}
	if u.Path != "/" {
		u.Path = strings.TrimSuffix(u.Path, "/")
		u.RawPath = escapePath(u.Path)
	}
	q := u.Query()
	q.Set("list-type", "2")
	q.Set("max-keys", "100")
	q.Set("prefix", prefix)
	if token != "" {
		q.Set("continuation-token", token)
	}
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return S3ObjectPage{}, fmt.Errorf("S3 list: invalid request")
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
	listClient := *client
	listClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := listClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return S3ObjectPage{}, ctx.Err()
		}
		return S3ObjectPage{}, fmt.Errorf("S3 list: could not reach storage")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return S3ObjectPage{}, fmt.Errorf("S3 list: storage returned HTTP %d", resp.StatusCode)
	}
	var result struct {
		XMLName   xml.Name   `xml:"ListBucketResult"`
		Truncated bool       `xml:"IsTruncated"`
		Next      string     `xml:"NextContinuationToken"`
		Objects   []S3Object `xml:"Contents"`
	}
	if err := xml.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil {
		return S3ObjectPage{}, fmt.Errorf("S3 list: invalid response")
	}
	if result.Truncated && result.Next == "" {
		return S3ObjectPage{}, fmt.Errorf("S3 list: missing continuation token")
	}
	page := S3ObjectPage{Objects: result.Objects}
	if result.Truncated {
		page.NextToken = result.Next
	}
	return page, nil
}
