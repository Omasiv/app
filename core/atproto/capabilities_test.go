package atproto

import "testing"

func TestScopesForStandardSite(t *testing.T) {
	scopes := ScopesForCapabilities(
		CapabilityStandardSitePublication,
		CapabilityStandardSiteDocuments,
	)
	want := map[string]bool{
		"atproto": true,
		"repo:site.standard.publication?action=create&action=update&action=delete": true,
		"repo:site.standard.document?action=create&action=update&action=delete":    true,
	}
	if len(scopes) != len(want) {
		t.Fatalf("ScopesForCapabilities() = %v, want %v", scopes, want)
	}
	for _, scope := range scopes {
		if !want[scope] {
			t.Errorf("unexpected scope %q", scope)
		}
	}
	if scopes[0] != "atproto" {
		t.Errorf("first scope = %q, want atproto", scopes[0])
	}
}

func TestReactionsScopeAndGrants(t *testing.T) {
	found := false
	for _, s := range ScopesForCapabilities(CapabilityBlueskyReactions) {
		found = found || s == "repo:app.bsky.feed.like?action=create&action=update&action=delete"
	}
	if !found {
		t.Fatal("the like scope is missing")
	}
	for granted, want := range map[string]bool{
		"atproto transition:generic":                                  true,
		"atproto repo:app.bsky.feed.like?action=create&action=update&action=delete": true,
		"atproto repo:app.bsky.feed.like":                             true,
		"atproto repo:app.bsky.feed.like?action=create":               false,
		"atproto repo:app.bsky.feed.post?action=create&action=update":               false,
		"atproto":                                                     false,
		"":                                                            false,
	} {
		if got := ScopeAllowsLikes(granted); got != want {
			t.Errorf("ScopeAllowsLikes(%q) = %v, want %v", granted, got, want)
		}
	}
}
