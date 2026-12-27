package atproto

import (
	"sort"
	"strings"
)

// Capability is an atproto operation an integration needs. Each maps to the OAuth scope that grants it.
type Capability string

const (
	CapabilityStandardSitePublication Capability = "standard-site-publication"
	CapabilityStandardSiteDocuments   Capability = "standard-site-documents"
	CapabilityBlueskyPosting          Capability = "bluesky-posting"
	CapabilityBlobs                   Capability = "blobs"
	// CapabilityBlueskyReactions: likes (a reply is a post, covered by CapabilityBlueskyPosting).
	CapabilityBlueskyReactions Capability = "bluesky-reactions"
	// CapabilityBlueskyTimeline: reading the posts of the accounts that the user follows.
	CapabilityBlueskyTimeline Capability = "bluesky-timeline"
	// CapabilityBlueskyThreads: reading a post's replies as the user, with what they liked (ADR 0254).
	CapabilityBlueskyThreads Capability = "bluesky-threads"
)

const (
	scopePublication = "repo:site.standard.publication?action=create&action=update&action=delete"
	scopeDocuments   = "repo:site.standard.document?action=create&action=update&action=delete"
	scopeBlobs       = "blob:*/*"
	scopePost        = "repo:app.bsky.feed.post?action=create&action=update"
	scopeLike        = "repo:app.bsky.feed.like?action=create&action=update&action=delete"
	// The service that may be asked through the account's server is named, with its "#" encoded.
	scopeTimeline = "rpc:app.bsky.feed.getTimeline?aud=did:web:api.bsky.app%23bsky_appview"
	scopeThreads  = "rpc:app.bsky.feed.getPostThread?aud=did:web:api.bsky.app%23bsky_appview"
)

// ScopesFor returns the OAuth scope string for the capabilities, base scope first, sorted after it.
func ScopesFor(capabilities ...Capability) string {
	seen := map[string]bool{"atproto": true}
	for _, c := range capabilities {
		switch c {
		case CapabilityStandardSitePublication:
			seen[scopePublication] = true
		case CapabilityStandardSiteDocuments:
			seen[scopeDocuments] = true
		case CapabilityBlueskyPosting:
			seen[scopePost] = true
		case CapabilityBlueskyReactions:
			seen[scopeLike] = true
		case CapabilityBlueskyTimeline:
			seen[scopeTimeline] = true
		case CapabilityBlueskyThreads:
			seen[scopeThreads] = true
		case CapabilityBlobs:
			seen[scopeBlobs] = true
		}
	}
	rest := make([]string, 0, len(seen))
	for s := range seen {
		if s != "atproto" {
			rest = append(rest, s)
		}
	}
	sort.Strings(rest)
	return strings.Join(append([]string{"atproto"}, rest...), " ")
}

// ScopeAllowsLikes reports whether a granted scope string lets the app like: the broad legacy scope,
// or a like scope that allows create and delete. Likes are only created and deleted, so a grant
// without update still works.
func ScopeAllowsLikes(granted string) bool {
	for _, f := range strings.Fields(granted) {
		if f == "transition:generic" {
			return true
		}
		rest, ok := strings.CutPrefix(f, "repo:app.bsky.feed.like")
		if ok && (rest == "" || strings.Contains(rest, "action=create") && strings.Contains(rest, "action=delete")) {
			return true
		}
	}
	return false
}

// ScopeAllowsThreads reports whether a granted scope string lets the app read a post's replies as the user.
func ScopeAllowsThreads(granted string) bool {
	for _, f := range strings.Fields(granted) {
		if f == "transition:generic" || strings.HasPrefix(f, "rpc:app.bsky.feed.getPostThread") {
			return true
		}
	}
	return false
}
