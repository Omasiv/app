package fediverse

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/Omasiv/app/core/repo"
)

// Scopes is what the app asks for. write:media is needed to attach images, and write:favourites to like a post.
const Scopes = "profile read:accounts read:statuses write:statuses write:media write:favourites"

// ClientName is the app's name on the user's server.
const ClientName = "omasiv"

// OutOfBand is the redirect for a server that refuses a loopback redirect. The user then pastes the
// code the server shows.
const OutOfBand = "urn:ietf:wg:oauth:2.0:oob"

// ErrRedirectRefused: the server would not register the redirect given. Retry with OutOfBand.
var ErrRedirectRefused = errors.New("the server refused this redirect address")

// App is the client the app registered on one instance. Its secret lives only in Secrets.
type App struct{ ClientID, ClientSecret string }

// Session is a signed-in account's credentials. It lives only in Secrets.
type Session struct {
	Instance    string
	App         App
	AccessToken string
}

// PKCE is a code verifier and its S256 challenge.
type PKCE struct{ Verifier, Challenge string }

// NewPKCE makes a fresh verifier and challenge.
func NewPKCE() (PKCE, error) {
	v, err := randomToken(32)
	if err != nil {
		return PKCE{}, err
	}
	sum := sha256.Sum256([]byte(v))
	return PKCE{Verifier: v, Challenge: base64.RawURLEncoding.EncodeToString(sum[:])}, nil
}

// NewState returns an unguessable value for the OAuth state parameter.
func NewState() (string, error) { return randomToken(16) }

func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// RegisterApp registers the app on the instance for one redirect address. A server that refuses
// the address gives ErrRedirectRefused, so the caller can retry with OutOfBand. instance is an origin
// from NormalizeInstance.
func RegisterApp(ctx context.Context, hc *http.Client, instance, redirect string) (App, error) {
	var v struct {
		ClientID     string `json:"client_id"`
		ClientSecret string `json:"client_secret"`
	}
	body, _ := json.Marshal(map[string]string{"client_name": ClientName, "redirect_uris": redirect, "scopes": Scopes})
	status, err := postJSON(ctx, hc, instance+"/api/v1/apps", "application/json", bytes.NewReader(body), &v)
	if err != nil {
		if status == http.StatusBadRequest || status == http.StatusUnprocessableEntity {
			return App{}, ErrRedirectRefused
		}
		return App{}, err
	}
	if v.ClientID == "" || v.ClientSecret == "" {
		return App{}, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("the server did not register the app")}
	}
	return App{ClientID: v.ClientID, ClientSecret: v.ClientSecret}, nil
}

// AuthorizeURL is the page the user opens to approve the app.
func AuthorizeURL(instance string, app App, redirect, state string, pkce PKCE) string {
	q := url.Values{
		"response_type": {"code"}, "client_id": {app.ClientID}, "redirect_uri": {redirect},
		"scope": {Scopes}, "state": {state},
		"code_challenge": {pkce.Challenge}, "code_challenge_method": {"S256"},
	}
	return instance + "/oauth/authorize?" + q.Encode()
}

// Exchange trades the code the server gave for an access token. redirect must be the one the app
// was registered with and the authorize request used.
func Exchange(ctx context.Context, hc *http.Client, instance string, app App, redirect, verifier, code string) (Session, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return Session{}, &repo.Error{Code: repo.CodeInvalid, Err: errors.New("the server sent no sign-in code")}
	}
	form := url.Values{
		"grant_type": {"authorization_code"}, "code": {code},
		"client_id": {app.ClientID}, "client_secret": {app.ClientSecret},
		"redirect_uri": {redirect}, "code_verifier": {verifier}, "scope": {Scopes},
	}
	var v struct {
		AccessToken string `json:"access_token"`
	}
	if _, err := postJSON(ctx, hc, instance+"/oauth/token", "application/x-www-form-urlencoded",
		strings.NewReader(form.Encode()), &v); err != nil {
		return Session{}, err
	}
	if v.AccessToken == "" {
		return Session{}, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("the server sent no access token")}
	}
	return Session{Instance: instance, App: app, AccessToken: v.AccessToken}, nil
}

// postJSON sends one form or JSON POST. Errors name the status, never the body: it holds secrets.
func postJSON(ctx context.Context, hc *http.Client, u, contentType string, body io.Reader, out any) (int, error) {
	if hc == nil {
		hc = &http.Client{Timeout: requestTimeout}
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, body)
	if err != nil {
		return 0, &repo.Error{Code: repo.CodeInvalid, Err: err}
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", "application/json")
	resp, err := hc.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		return 0, &repo.Error{Code: repo.CodeNetwork, Err: fmt.Errorf("could not reach the server: %w", err)}
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode/100 != 2 {
		return resp.StatusCode, &repo.Error{Code: repo.CodeNetwork, Err: fmt.Errorf("the server answered %d", resp.StatusCode)}
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out); err != nil {
		return resp.StatusCode, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("invalid answer from the server")}
	}
	return resp.StatusCode, nil
}
