package api

import (
	"context"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/webxsid/pressroom/core/media"
	"github.com/webxsid/pressroom/core/schema"
)

// MediaTargetStatus describes the completeness of a storage inventory.
type MediaTargetStatus struct {
	Target   string `json:"target"`
	Complete bool   `json:"complete"`
	Reason   string `json:"reason,omitempty"`
}

func (s *Service) listS3Media(
	ctx context.Context,
	siteID string,
	targets []schema.Media,
	query MediaQuery,
	items map[string]*MediaItem,
) ([]MediaTargetStatus, error) {
	statuses := []MediaTargetStatus{}
	for _, target := range targets {
		if target.Storage != schema.StorageS3 ||
			(query.Target != "" && query.Target != target.Name) {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		status := MediaTargetStatus{Target: target.Name}
		prefix := staticS3Prefix(target.S3.Prefix)
		switch {
		case !validMediaPublicURL(target.S3.PublicURL):
			status.Reason = "invalid public URL"
		case slices.Contains(query.DisabledS3Targets, target.Name):
			status.Reason = "listing disabled"
		case prefix == "" && !slices.Contains(query.BucketWideTargets, target.Name):
			status.Reason = "bucket-wide listing requires opt-in"
		default:
			status.Reason = s.fillS3Media(ctx, siteID, target, prefix, items)
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		status.Complete = status.Reason == ""
		statuses = append(statuses, status)
	}
	return statuses, nil
}

func (s *Service) fillS3Media(
	ctx context.Context,
	siteID string,
	target schema.Media,
	prefix string,
	items map[string]*MediaItem,
) string {
	id, bound := s.boundStorage(siteID, target.Name)
	if !bound {
		return "storage identity not bound"
	}
	s.mu.Lock()
	identity := s.storage[id]
	s.mu.Unlock()
	if endpointsAgree(target, identity) != nil {
		return "storage endpoint does not match"
	}
	keys, ok := s.storageKeys(id)
	if !ok {
		return "storage credentials unavailable"
	}
	client := media.S3{
		Endpoint:  identity.Endpoint,
		Bucket:    target.S3.Bucket,
		Region:    identity.Region,
		AccessKey: keys.AccessKey,
		Secret:    keys.Secret,
		Client:    s.httpc,
		Now:       s.now,
	}
	token := ""
	seen := map[string]bool{}
	for range 20 {
		page, err := client.ListObjects(ctx, prefix, token)
		if err != nil {
			return err.Error()
		}
		for _, object := range page.Objects {
			if !matchesS3Prefix(target.S3.Prefix, object.Key) {
				continue
			}
			item := s3MediaItem(items, target, object.Key)
			item.Exists = true
			item.Size = &object.Size
			if !object.LastModified.IsZero() {
				modified := object.LastModified
				item.Modified = &modified
			}
		}
		token = page.NextToken
		if token == "" {
			return ""
		}
		if seen[token] {
			return "storage repeated a listing token"
		}
		seen[token] = true
	}
	return "listing limit reached"
}

func s3MediaItem(items map[string]*MediaItem, target schema.Media, key string) *MediaItem {
	id := "s3:" + url.QueryEscape(target.Name) + ":" + key
	item := items[id]
	if item == nil {
		ref, err := url.Parse(target.S3.PublicURL)
		urlString := ""
		if err == nil {
			ref.Path = strings.TrimSuffix(ref.Path, "/") + "/" + key
			ref.RawPath = ""
			urlString = ref.String()
		}
		item = &MediaItem{
			ID:      id,
			Source:  "s3",
			Key:     key,
			URL:     urlString,
			Kind:    mediaKind(key),
			Targets: []string{target.Name},
			Usage:   []MediaUsage{},
		}
		items[id] = item
	}
	return item
}

func staticS3Prefix(pattern string) string {
	var prefix string
	for _, segment := range strings.Split(strings.Trim(pattern, "/"), "/") {
		if strings.Contains(segment, "{year}") || strings.Contains(segment, "{month}") ||
			segment == "" {
			break
		}
		prefix += segment + "/"
	}
	return prefix
}

func matchesS3Prefix(pattern, key string) bool {
	pattern = strings.Trim(pattern, "/")
	if pattern == "" {
		return key != "" && !strings.HasSuffix(key, "/")
	}
	rule := regexp.QuoteMeta(pattern)
	rule = strings.NewReplacer(`\{year\}`, `[0-9]{4}`, `\{month\}`, `(?:0[1-9]|1[0-2])`).
		Replace(rule)
	ok, _ := regexp.MatchString("^"+rule+"/.+$", key)
	return ok && !strings.HasSuffix(key, "/")
}

func referencedS3Key(publicURL, ref string) (string, bool) {
	base, err := url.Parse(publicURL)
	if err != nil {
		return "", false
	}
	u, err := url.Parse(ref)
	if err != nil || !strings.EqualFold(u.Host, base.Host) ||
		(u.Scheme != "" && u.Scheme != base.Scheme) {
		return "", false
	}
	key, ok := strings.CutPrefix(u.Path, strings.TrimSuffix(base.Path, "/")+"/")
	return key, ok && key != ""
}

func validMediaPublicURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Host != "" && u.User == nil &&
		(u.Scheme == "http" || u.Scheme == "https")
}
