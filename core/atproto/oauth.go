package atproto

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// AuthorizationServer is the account's OAuth server, from its metadata.
type AuthorizationServer struct {
	Issuer                             string
	AuthorizationEndpoint              string
	TokenEndpoint                      string
	PushedAuthorizationRequestEndpoint string
}

type protectedResource struct {
	AuthorizationServers []string `json:"authorization_servers"`
}

type serverMetadata struct {
	Issuer                             string   `json:"issuer"`
	AuthorizationEndpoint              string   `json:"authorization_endpoint"`
	TokenEndpoint                      string   `json:"token_endpoint"`
	PushedAuthorizationRequestEndpoint string   `json:"pushed_authorization_request_endpoint"`
	CodeChallengeMethodsSupported      []string `json:"code_challenge_methods_supported"`
	DPoPSigningAlgValuesSupported      []string `json:"dpop_signing_alg_values_supported"`
}

// discover finds the account's authorization server from its PDS, and checks its metadata.
func (c *Client) discover(ctx context.Context, pds string) (AuthorizationServer, error) {
	body, err := c.getBody(ctx, pds+"/.well-known/oauth-protected-resource", 1<<20)
	if err != nil {
		return AuthorizationServer{}, err
	}
	var pr protectedResource
	if err := json.Unmarshal(body, &pr); err != nil {
		return AuthorizationServer{}, invalid("the PDS's protected-resource metadata is not JSON")
	}
	if len(pr.AuthorizationServers) != 1 {
		return AuthorizationServer{}, invalid("the PDS must name exactly one authorization server")
	}
	issuer := pr.AuthorizationServers[0]
	if err := validateIssuer(issuer); err != nil {
		return AuthorizationServer{}, err
	}
	body, err = c.getBody(ctx, issuer+"/.well-known/oauth-authorization-server", 1<<20)
	if err != nil {
		return AuthorizationServer{}, err
	}
	var m serverMetadata
	if err := json.Unmarshal(body, &m); err != nil {
		return AuthorizationServer{}, invalid("the authorization server's metadata is not JSON")
	}
	return checkMetadata(issuer, m)
}

func checkMetadata(issuer string, m serverMetadata) (AuthorizationServer, error) {
	switch {
	case m.Issuer != issuer:
		return AuthorizationServer{}, invalid("the authorization server names a different issuer")
	case validateHTTPSEndpoint(m.AuthorizationEndpoint) != nil,
		validateHTTPSEndpoint(m.TokenEndpoint) != nil,
		validateHTTPSEndpoint(m.PushedAuthorizationRequestEndpoint) != nil:
		return AuthorizationServer{}, invalid("the authorization server's endpoints must be https")
	case !slices.Contains(m.CodeChallengeMethodsSupported, "S256"):
		return AuthorizationServer{}, invalid("the authorization server does not support S256 PKCE")
	case len(m.DPoPSigningAlgValuesSupported) == 0:
		return AuthorizationServer{}, invalid("the authorization server does not offer DPoP")
	}
	return AuthorizationServer{
		Issuer:                             issuer,
		AuthorizationEndpoint:              m.AuthorizationEndpoint,
		TokenEndpoint:                      m.TokenEndpoint,
		PushedAuthorizationRequestEndpoint: m.PushedAuthorizationRequestEndpoint,
	}, nil
}

// validateIssuer accepts an https origin with no userinfo, query, fragment, path or default port.
func validateIssuer(issuer string) error {
	u, err := url.Parse(issuer)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil ||
		u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") || u.Port() == "443" {
		return invalid("the authorization server must be an https origin")
	}
	return nil
}

// validateHTTPSEndpoint accepts an https URL with a host and no userinfo or fragment.
func validateHTTPSEndpoint(value string) error {
	u, err := url.Parse(value)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Fragment != "" {
		return fmt.Errorf("not an https endpoint")
	}
	return nil
}

const (
	// HostedClientID is the app's identity with every Bluesky server (ADR 0129): the address of the file that
	// describes it, site/public/oauth/client-metadata.json. It must never change.
	HostedClientID = "https://omasiv.com/oauth/client-metadata.json"
	// AppRedirect is the app's own return address. Its scheme is the client's host reversed, as atproto asks.
	AppRedirect = "com.omasiv:/oauth/callback"
)

// clientIDFor returns the client that may use a return address: the hosted one for the app's own address, and the
// development one for a loopback address. Any other address is refused before a request is sent.
func clientIDFor(redirectURI, scope string) (string, error) {
	if redirectURI == AppRedirect {
		return HostedClientID, nil
	}
	u, err := url.Parse(redirectURI)
	if err == nil && u.Scheme == "http" && u.User == nil && (u.Hostname() == "127.0.0.1" || u.Hostname() == "::1") {
		return localhostClientID(redirectURI, scope), nil
	}
	return "", invalid("the return address is not the app's")
}

// localhostClientID is the development OAuth client: the client ID names the redirect and scope, so
// no metadata needs hosting. Sessions from it are shorter-lived than a hosted client's (pressroom ADR 0016).
func localhostClientID(redirectURI, scope string) string {
	v := url.Values{}
	v.Set("redirect_uri", redirectURI)
	v.Set("scope", scope)
	return "http://localhost?" + v.Encode()
}

// scopeContainsAtproto reports whether a granted scope string includes the base atproto scope.
func scopeContainsAtproto(scope string) bool {
	return slices.Contains(strings.Fields(scope), "atproto")
}
