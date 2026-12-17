package atproto

import (
	"fmt"
	"time"

	"github.com/Omasiv/app/core/repo"
)

// Session is one signed-in account: its identity, tokens and the DPoP key they are bound to. The
// shell keeps it as Metadata (plain) and Credentials (secret, in Secrets).
type Session struct {
	Identity             Identity
	AccessToken          string
	RefreshToken         string
	TokenType            string
	Scope                string
	DPoPNonce            string
	AccessTokenExpiresAt *time.Time

	dpop     *dpopKey
	server   AuthorizationServer
	clientID string
}

// Metadata is the session's non-secret data.
type Metadata struct {
	Identity             Identity
	Server               AuthorizationServer
	ClientID             string
	AccessTokenExpiresAt *time.Time
}

// Credentials is the session's secret data, for a credential store.
type Credentials struct {
	AccessToken    string
	RefreshToken   string
	TokenType      string
	Scope          string
	DPoPNonce      string
	DPoPPrivateKey []byte // PKCS#8
}

// Metadata returns the session's non-secret data.
func (s Session) Metadata() Metadata {
	return Metadata{
		Identity: s.Identity, Server: s.server, ClientID: s.clientID,
		AccessTokenExpiresAt: s.AccessTokenExpiresAt,
	}
}

// Credentials returns the session's secret data.
func (s Session) Credentials() (Credentials, error) {
	key, err := s.dpop.marshalPrivateKey()
	if err != nil {
		return Credentials{}, err
	}
	return Credentials{
		AccessToken: s.AccessToken, RefreshToken: s.RefreshToken, TokenType: s.TokenType,
		Scope: s.Scope, DPoPNonce: s.DPoPNonce, DPoPPrivateKey: key,
	}, nil
}

// Restore rebuilds a session from its metadata and credentials, checking them as they were when
// they were issued.
func Restore(m Metadata, c Credentials) (Session, error) {
	if !isSupportedDID(m.Identity.DID) {
		return Session{}, invalid("the saved session has no valid DID")
	}
	if err := validatePDSEndpoint(m.Identity.PDS); err != nil {
		return Session{}, invalid("the saved session has no valid PDS")
	}
	if err := validateIssuer(m.Server.Issuer); err != nil {
		return Session{}, invalid("the saved session has no valid authorization server")
	}
	if c.AccessToken == "" || c.TokenType != "DPoP" || m.ClientID == "" {
		return Session{}, invalid("the saved session is missing OAuth fields")
	}
	key, err := parseDPoPPrivateKey(c.DPoPPrivateKey)
	if err != nil {
		return Session{}, fmt.Errorf("restore the DPoP key: %w", err)
	}
	return Session{
		Identity: m.Identity, AccessToken: c.AccessToken, RefreshToken: c.RefreshToken,
		TokenType: c.TokenType, Scope: c.Scope, DPoPNonce: c.DPoPNonce,
		AccessTokenExpiresAt: m.AccessTokenExpiresAt,
		dpop:                 key, server: m.Server, clientID: m.ClientID,
	}, nil
}

// Expired reports whether the access token is past its expiry (or within margin of it). A session
// without an expiry is not expired.
func (s Session) Expired(margin time.Duration) bool {
	return s.AccessTokenExpiresAt != nil && time.Now().Add(margin).After(*s.AccessTokenExpiresAt)
}

// ErrSessionRefused means the PDS refused the session's token and it could not be refreshed.
var ErrSessionRefused = &repo.Error{Code: repo.CodeAuth, Err: errString("sign in again")}
