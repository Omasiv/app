package atproto

import (
	"sort"
	"strings"
)

// Capability identifies an ATProto operation required by a project integration.
type Capability string

const (
	CapabilityStandardSitePublication Capability = "standard-site-publication"
	CapabilityStandardSiteDocuments   Capability = "standard-site-documents"
	CapabilityBlueskyPosting          Capability = "bluesky-posting"
	CapabilityBlobs                   Capability = "blobs"
	// CapabilityBlueskyReactions: likes (a reply is a post, covered by CapabilityBlueskyPosting).
	CapabilityBlueskyReactions Capability = "bluesky-reactions"
)

const (
	standardSitePublicationScope = "repo:site.standard.publication?action=create&action=update&action=delete"
	standardSiteDocumentsScope   = "repo:site.standard.document?action=create&action=update&action=delete"
	blobsScope                   = "blob:*/*"
	blueskyPostingScope          = "repo:app.bsky.feed.post?action=create&action=update"
	blueskyLikeScope             = "repo:app.bsky.feed.like?action=create&action=update&action=delete"
)

// ScopesForCapabilities returns the canonical OAuth scope set for capabilities.
func ScopesForCapabilities(capabilities ...Capability) []string {
	seen := map[string]struct{}{"atproto": {}}
	for _, capability := range capabilities {
		switch capability {
		case CapabilityStandardSitePublication:
			seen[standardSitePublicationScope] = struct{}{}
		case CapabilityStandardSiteDocuments:
			seen[standardSiteDocumentsScope] = struct{}{}
		case CapabilityBlueskyPosting:
			seen[blueskyPostingScope] = struct{}{}
		case CapabilityBlueskyReactions:
			seen[blueskyLikeScope] = struct{}{}
		case CapabilityBlobs:
			seen[blobsScope] = struct{}{}
		}
	}
	result := make([]string, 0, len(seen))
	for scope := range seen {
		result = append(result, scope)
	}
	sort.Strings(result)
	for i, scope := range result {
		if scope == "atproto" {
			result[0], result[i] = result[i], result[0]
			break
		}
	}
	return result
}

// ScopeAllowsLikes reports whether a granted OAuth scope string lets the app write likes: the
// legacy broad scope, or a repo scope for app.bsky.feed.like that allows create and delete. A like
// is only ever created and deleted, so a grant without update still lets the app like.
func ScopeAllowsLikes(granted string) bool {
	for _, f := range strings.Fields(granted) {
		if f == "transition:generic" {
			return true
		}
		rest, ok := strings.CutPrefix(f, "repo:app.bsky.feed.like")
		if !ok {
			continue
		}
		if rest == "" ||
			(strings.Contains(rest, "action=create") && strings.Contains(rest, "action=delete")) {
			return true
		}
	}
	return false
}
