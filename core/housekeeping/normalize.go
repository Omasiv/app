package housekeeping

import (
	"net/url"
	"strings"
)

// NormalizeAddress reduces a feed or site address to the form used to compare sources:
// the scheme becomes https, a leading "www." and trailing slashes are dropped, tracking
// parameters (utm_*, fbclid, gclid) are removed and the rest of the query is sorted. Other
// addresses (atproto handles and the like) are only trimmed and lowercased.
func NormalizeAddress(raw string) string {
	s := strings.TrimSpace(raw)
	u, err := url.Parse(s)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return strings.TrimSuffix(strings.ToLower(s), "/")
	}
	host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	path := strings.TrimRight(u.EscapedPath(), "/")
	q := u.Query()
	for k := range q {
		if isTrackingParam(k) {
			delete(q, k)
		}
	}
	out := "https://" + host + path
	if enc := q.Encode(); enc != "" {
		out += "?" + enc
	}
	return out
}

func isTrackingParam(k string) bool {
	k = strings.ToLower(k)
	return strings.HasPrefix(k, "utm_") || k == "fbclid" || k == "gclid"
}
