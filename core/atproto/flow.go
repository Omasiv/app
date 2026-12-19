package atproto

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Omasiv/app/core/repo"
)

// Pending is one sign-in between Begin and Finish: the verifier, state and DPoP key that the
// exchange needs. The shell keeps it in memory for the sign-in's short life; it holds no secret
// the account's keychain must keep.
type Pending struct {
	identity    Identity
	server      AuthorizationServer
	clientID    string
	redirectURI string
	state       string
	verifier    string
	nonce       string // the DPoP nonce the PAR answer gave
	key         *dpopKey
	scope       string
}

// Identity is the account this sign-in is for.
func (p *Pending) Identity() Identity { return p.identity }

// Callback is the query the authorization server sent to the redirect address.
type Callback struct {
	Code, State, Issuer string
	// Error is set when the user declined or the server failed; the other fields are then empty.
	Error, ErrorDescription string
}

// Begin starts a sign-in for an account. It finds the account's authorization server, pushes the
// request (PAR) and returns the page the user must open. redirectURI is the shell's loopback address,
// which must be the one the callback will arrive on. scope is the OAuth scope string.
func (c *Client) Begin(ctx context.Context, id Identity, redirectURI, scope string) (*Pending, string, error) {
	if scope == "" || redirectURI == "" {
		return nil, "", invalid("a scope and a redirect address are needed")
	}
	if !isSupportedDID(id.DID) {
		return nil, "", invalid("the account has no DID")
	}
	clientID, err := clientIDFor(redirectURI, scope)
	if err != nil {
		return nil, "", err
	}
	server, err := c.discover(ctx, id.PDS)
	if err != nil {
		return nil, "", err
	}
	state, err := randomBase64URL(32)
	if err != nil {
		return nil, "", err
	}
	verifier, err := randomBase64URL(32)
	if err != nil {
		return nil, "", err
	}
	key, err := newDPoPKey()
	if err != nil {
		return nil, "", err
	}
	challenge := pkceChallenge(verifier)
	par := url.Values{
		"client_id": {clientID}, "response_type": {"code"}, "redirect_uri": {redirectURI},
		"scope": {scope}, "state": {state}, "code_challenge": {challenge},
		"code_challenge_method": {"S256"}, "login_hint": {id.DID},
	}
	reqURI, nonce, err := c.pushAuthorization(ctx, server, par, key)
	if err != nil {
		return nil, "", err
	}
	p := &Pending{
		identity: id, server: server, clientID: clientID, redirectURI: redirectURI,
		state: state, verifier: verifier, nonce: nonce, key: key, scope: scope,
	}
	auth := server.AuthorizationEndpoint + "?" + url.Values{
		"client_id": {clientID}, "request_uri": {reqURI},
	}.Encode()
	return p, auth, nil
}

// Finish completes a sign-in with the callback the authorization server sent. It checks the state and
// the issuer (RFC 9207), then exchanges the code for a session.
func (c *Client) Finish(ctx context.Context, p *Pending, cb Callback) (Session, error) {
	if p == nil {
		return Session{}, invalid("there is no sign-in to finish")
	}
	if cb.Error != "" {
		msg := "the sign-in was declined: " + cb.Error
		if cb.ErrorDescription != "" {
			msg += ": " + cb.ErrorDescription
		}
		return Session{}, &repo.Error{Code: repo.CodeAuth, Err: errString(msg)}
	}
	if cb.State != p.state {
		return Session{}, invalid("the sign-in state does not match")
	}
	if cb.Issuer != p.server.Issuer {
		return Session{}, invalid("the sign-in came from a different authorization server")
	}
	if cb.Code == "" {
		return Session{}, invalid("the sign-in sent no code")
	}
	form := url.Values{
		"grant_type": {"authorization_code"}, "code": {cb.Code}, "code_verifier": {p.verifier},
		"redirect_uri": {p.redirectURI}, "client_id": {p.clientID},
	}
	tok, err := c.tokenRequest(ctx, p.server.TokenEndpoint, form, p.key, p.nonce)
	if err != nil {
		return Session{}, err
	}
	if tok.Subject != p.identity.DID {
		return Session{}, invalid("the token is for a different account")
	}
	return Session{
		Identity: p.identity, AccessToken: tok.AccessToken, RefreshToken: tok.RefreshToken,
		TokenType: tok.TokenType, Scope: tok.Scope, DPoPNonce: tok.DPoPNonce,
		AccessTokenExpiresAt: tok.ExpiresAt,
		dpop:                 p.key, server: p.server, clientID: p.clientID,
	}, nil
}

// Refresh exchanges a session's refresh token for a new token set. The DID must stay the same.
func (c *Client) Refresh(ctx context.Context, s Session) (Session, error) {
	if s.RefreshToken == "" || s.dpop == nil {
		return Session{}, &repo.Error{Code: repo.CodeAuth, Err: errString("the session cannot be refreshed; sign in again")}
	}
	form := url.Values{
		"grant_type": {"refresh_token"}, "refresh_token": {s.RefreshToken}, "client_id": {s.clientID},
	}
	tok, err := c.tokenRequest(ctx, s.server.TokenEndpoint, form, s.dpop, s.DPoPNonce)
	if err != nil {
		return Session{}, err
	}
	if tok.Subject != s.Identity.DID {
		return Session{}, invalid("the refreshed token is for a different account")
	}
	if !scopeContainsAtproto(tok.Scope) {
		return Session{}, invalid("the refreshed token does not grant atproto")
	}
	refresh := tok.RefreshToken
	if refresh == "" {
		refresh = s.RefreshToken
	}
	return Session{
		Identity: s.Identity, AccessToken: tok.AccessToken, RefreshToken: refresh,
		TokenType: tok.TokenType, Scope: tok.Scope, DPoPNonce: tok.DPoPNonce,
		AccessTokenExpiresAt: tok.ExpiresAt,
		dpop:                 s.dpop, server: s.server, clientID: s.clientID,
	}, nil
}

type tokenWire struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	Scope        string `json:"scope"`
	Subject      string `json:"sub"`
	ExpiresIn    int    `json:"expires_in"`
}

type tokenResult struct {
	AccessToken, RefreshToken, TokenType, Scope, Subject, DPoPNonce string
	ExpiresAt                                                       *time.Time
}

// tokenRequest posts a form to the token endpoint with a DPoP proof. A server that asks for a nonce
// is retried once with the nonce it gave.
func (c *Client) tokenRequest(ctx context.Context, endpoint string, form url.Values, key *dpopKey, nonce string) (tokenResult, error) {
	status, body, respNonce, err := c.formPost(ctx, endpoint, form, key, nonce)
	if err != nil {
		return tokenResult{}, err
	}
	if status != http.StatusOK && respNonce != "" && oauthErrorCode(body) == "use_dpop_nonce" && nonce != respNonce {
		status, body, respNonce, err = c.formPost(ctx, endpoint, form, key, respNonce)
		if err != nil {
			return tokenResult{}, err
		}
	}
	if status != http.StatusOK {
		return tokenResult{}, &repo.Error{Code: repo.CodeAuth, Err: fmt.Errorf("the token request was refused (%d): %s", status, oauthErrorCode(body))}
	}
	if respNonce == "" {
		return tokenResult{}, &repo.Error{Code: repo.CodeNetwork, Err: errString("the token response has no DPoP nonce")}
	}
	var w tokenWire
	if err := json.Unmarshal(body, &w); err != nil {
		return tokenResult{}, &repo.Error{Code: repo.CodeNetwork, Err: errString("the token response is not JSON")}
	}
	if w.AccessToken == "" || w.TokenType != "DPoP" || w.Subject == "" {
		return tokenResult{}, &repo.Error{Code: repo.CodeNetwork, Err: errString("the token response is incomplete")}
	}
	var exp *time.Time
	if w.ExpiresIn > 0 {
		t := time.Now().UTC().Add(time.Duration(w.ExpiresIn) * time.Second)
		exp = &t
	}
	return tokenResult{
		AccessToken: w.AccessToken, RefreshToken: w.RefreshToken, TokenType: w.TokenType,
		Scope: w.Scope, Subject: w.Subject, DPoPNonce: respNonce, ExpiresAt: exp,
	}, nil
}

// formPost sends one form POST with a DPoP proof and returns the status, body (bounded) and the
// response's DPoP-Nonce.
func (c *Client) formPost(ctx context.Context, endpoint string, form url.Values, key *dpopKey, nonce string) (int, []byte, string, error) {
	proof, err := key.proof(http.MethodPost, endpoint, nonce)
	if err != nil {
		return 0, nil, "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return 0, nil, "", &repo.Error{Code: repo.CodeInvalid, Err: err}
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("DPoP", proof)
	resp, err := c.noRedirect().Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return 0, nil, "", ctx.Err()
		}
		return 0, nil, "", &repo.Error{Code: repo.CodeNetwork, Err: errors.New("could not reach the authorization server")}
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return 0, nil, "", &repo.Error{Code: repo.CodeNetwork, Err: errors.New("could not read the authorization server's answer")}
	}
	return resp.StatusCode, body, resp.Header.Get("DPoP-Nonce"), nil
}

// pushAuthorization sends the PAR request and returns its request_uri and the DPoP nonce.
func (c *Client) pushAuthorization(ctx context.Context, server AuthorizationServer, par url.Values, key *dpopKey) (string, string, error) {
	status, body, nonce, err := c.formPost(ctx, server.PushedAuthorizationRequestEndpoint, par, key, "")
	if err != nil {
		return "", "", err
	}
	if status != http.StatusCreated && nonce != "" && oauthErrorCode(body) == "use_dpop_nonce" {
		status, body, nonce, err = c.formPost(ctx, server.PushedAuthorizationRequestEndpoint, par, key, nonce)
		if err != nil {
			return "", "", err
		}
	}
	if status != http.StatusCreated {
		return "", "", &repo.Error{Code: repo.CodeAuth, Err: fmt.Errorf("the authorization request was refused (%d): %s", status, oauthErrorCode(body))}
	}
	var out struct {
		RequestURI string `json:"request_uri"`
		ExpiresIn  int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &out); err != nil || out.RequestURI == "" || out.ExpiresIn <= 0 {
		return "", "", &repo.Error{Code: repo.CodeNetwork, Err: errString("the authorization request's answer is incomplete")}
	}
	if nonce == "" {
		return "", "", &repo.Error{Code: repo.CodeNetwork, Err: errString("the authorization request's answer has no DPoP nonce")}
	}
	return out.RequestURI, nonce, nil
}

// oauthErrorCode reads the OAuth "error" field from an answer body, for messages and retry decisions.
// It never returns the body itself.
func oauthErrorCode(body []byte) string {
	var e struct {
		Error string `json:"error"`
	}
	// Best effort: a body that is not JSON has no error code, which is the empty result the callers expect.
	_ = json.Unmarshal(bytes.TrimSpace(body), &e)
	return e.Error
}

func pkceChallenge(verifier string) string {
	return sha256Base64URL(verifier)
}
