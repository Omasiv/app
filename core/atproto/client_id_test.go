package atproto

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/repo"
)

func TestClientIDFollowsTheRedirect(t *testing.T) {
	if got, err := clientIDFor(AppRedirect, "atproto"); err != nil || got != HostedClientID {
		t.Errorf("app redirect: %q, %v", got, err)
	}
	for _, loop := range []string{"http://127.0.0.1:50000/callback", "http://[::1]:50000/callback"} {
		if got, err := clientIDFor(loop, "atproto"); err != nil || !strings.HasPrefix(got, "http://localhost?") {
			t.Errorf("%s: %q, %v", loop, got, err)
		}
	}
	for _, bad := range []string{
		"https://evil.example/cb", "com.omasiv://oauth/callback", "com.omasiv:/other", "other:/cb",
		"https://127.0.0.1/cb", "http://127.0.0.1.evil.example/cb", "http://user@127.0.0.1/cb", "",
	} {
		if _, err := clientIDFor(bad, "atproto"); repo.CodeOf(err) != repo.CodeInvalid {
			t.Errorf("%q: err = %v, want invalid", bad, err)
		}
	}
}

// The file is the app's identity with every Bluesky server, so it must say what the core sends (ADR 0129).
func TestClientFileMatchesTheCore(t *testing.T) {
	data, err := os.ReadFile("../../site/public/oauth/client-metadata.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		ClientID        string   `json:"client_id"`
		ApplicationType string   `json:"application_type"`
		GrantTypes      []string `json:"grant_types"`
		ResponseTypes   []string `json:"response_types"`
		RedirectURIs    []string `json:"redirect_uris"`
		Scope           string   `json:"scope"`
		AuthMethod      string   `json:"token_endpoint_auth_method"`
		DPoP            bool     `json:"dpop_bound_access_tokens"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	if f.ClientID != HostedClientID || !slices.Equal(f.RedirectURIs, []string{AppRedirect}) {
		t.Errorf("client %q, redirects %v", f.ClientID, f.RedirectURIs)
	}
	if f.ApplicationType != "native" || f.AuthMethod != "none" || !f.DPoP {
		t.Errorf("type %q, auth %q, dpop %v", f.ApplicationType, f.AuthMethod, f.DPoP)
	}
	if !slices.Equal(f.GrantTypes, []string{"authorization_code", "refresh_token"}) || !slices.Equal(f.ResponseTypes, []string{"code"}) {
		t.Errorf("grants %v, responses %v", f.GrantTypes, f.ResponseTypes)
	}
	want := ScopesFor(CapabilityStandardSitePublication, CapabilityStandardSiteDocuments, CapabilityBlueskyPosting,
		CapabilityBlobs, CapabilityBlueskyReactions, CapabilityBlueskyTimeline, CapabilityBlueskyThreads)
	if f.Scope != want {
		t.Errorf("scope = %q\nwant    %q", f.Scope, want)
	}
}
