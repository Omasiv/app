// Package gitlab is the GitLab sign-in for gitlab.com (ADR 0082): the OAuth device flow, refresh, and the token's owner.
// It keeps no state and no secrets; the shell passes the client ID and holds the tokens.
package gitlab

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

// DefaultBase is gitlab.com.
const DefaultBase = "https://gitlab.com"

// Scopes is what sign-in asks for: who you are, and git over HTTPS, read and write.
const Scopes = "read_api read_repository write_repository"

const (
	requestTimeout = 30 * time.Second
	maxBody        = 1 << 20
	deviceGrant    = "urn:ietf:params:oauth:grant-type:device_code"
)

// The statuses a poll can return. Only signedIn carries tokens.
const (
	Pending  = "pending"
	SlowDown = "slowDown"
	Denied   = "denied"
	Expired  = "expired"
	SignedIn = "signedIn"
)

// ErrNoClient is the refusal for a sign-in with no client ID: the build does not set one.
var ErrNoClient = &repo.Error{Code: repo.CodeInvalid, Err: errors.New("GitLab sign-in is not set up in this build")}

// ErrBadRefresh is the refusal for a refresh token GitLab no longer accepts: the user must sign in again.
var ErrBadRefresh = &repo.Error{Code: repo.CodeAuth, Err: errors.New("the GitLab sign-in has ended: sign in again")}

// Device is what the user needs to approve the sign-in, and what the poll needs to ask about it.
type Device struct {
	DeviceCode      string
	UserCode        string
	VerificationURI string
	ExpiresIn       time.Duration
	Interval        time.Duration
}

// Tokens is an access token and the refresh token that replaces it.
type Tokens struct {
	Access    string
	Refresh   string
	ExpiresIn time.Duration
}

// User is the account the token belongs to.
type User struct {
	ID       int64
	Username string
	// Avatar is the address of the user's picture, or "".
	Avatar string
}

// StartDevice asks GitLab for a device code and the user code to show. base is the GitLab origin.
func StartDevice(ctx context.Context, hc *http.Client, base, clientID string) (Device, error) {
	if clientID == "" {
		return Device{}, ErrNoClient
	}
	var v struct {
		DeviceCode      string `json:"device_code"`
		UserCode        string `json:"user_code"`
		VerificationURI string `json:"verification_uri"`
		ExpiresIn       int64  `json:"expires_in"`
		Interval        int64  `json:"interval"`
	}
	status, body, err := do(ctx, hc, http.MethodPost, base+"/oauth/authorize_device",
		url.Values{"client_id": {clientID}, "scope": {Scopes}}, "")
	if err != nil {
		return Device{}, err
	}
	if status != http.StatusOK {
		return Device{}, statusError("start the GitLab sign-in", status)
	}
	if err := json.Unmarshal(body, &v); err != nil {
		return Device{}, statusError("read the GitLab sign-in", status)
	}
	if v.DeviceCode == "" || v.UserCode == "" || v.VerificationURI == "" {
		return Device{}, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("GitLab sent no sign-in code")}
	}
	if v.Interval <= 0 {
		v.Interval = 5
	}
	return Device{
		DeviceCode:      v.DeviceCode,
		UserCode:        v.UserCode,
		VerificationURI: v.VerificationURI,
		ExpiresIn:       time.Duration(v.ExpiresIn) * time.Second,
		Interval:        time.Duration(v.Interval) * time.Second,
	}, nil
}

// PollDevice asks once whether the user has approved the sign-in. The statuses pending, slowDown, denied and expired
// are answers; only signedIn comes with tokens.
func PollDevice(ctx context.Context, hc *http.Client, base, clientID, deviceCode string) (string, Tokens, error) {
	if clientID == "" {
		return "", Tokens{}, ErrNoClient
	}
	form := url.Values{"grant_type": {deviceGrant}, "device_code": {deviceCode}, "client_id": {clientID}}
	status, body, err := do(ctx, hc, http.MethodPost, base+"/oauth/token", form, "")
	if err != nil {
		return "", Tokens{}, err
	}
	if status == http.StatusOK {
		t, err := tokensFrom(body)
		return SignedIn, t, err
	}
	switch oauthError(body) {
	case "authorization_pending":
		return Pending, Tokens{}, nil
	case "slow_down":
		return SlowDown, Tokens{}, nil
	case "access_denied":
		return Denied, Tokens{}, nil
	case "expired_token":
		return Expired, Tokens{}, nil
	}
	return "", Tokens{}, statusError("finish the GitLab sign-in", status)
}

// Refresh trades a refresh token for a new pair. GitLab invalidates the old pair when it answers, so the caller must
// save the new pair before it uses the new access token.
func Refresh(ctx context.Context, hc *http.Client, base, clientID, refresh string) (Tokens, error) {
	if clientID == "" {
		return Tokens{}, ErrNoClient
	}
	if refresh == "" {
		return Tokens{}, ErrBadRefresh
	}
	form := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}, "client_id": {clientID}}
	status, body, err := do(ctx, hc, http.MethodPost, base+"/oauth/token", form, "")
	if err != nil {
		return Tokens{}, err
	}
	if status == http.StatusOK {
		return tokensFrom(body)
	}
	if oauthError(body) == "invalid_grant" {
		return Tokens{}, ErrBadRefresh
	}
	return Tokens{}, statusError("refresh the GitLab sign-in", status)
}

// Verify reads the account the access token belongs to. A refused token is auth. A 403 is
// not: the host answers it when it limits requests.
func Verify(ctx context.Context, hc *http.Client, base, access string) (User, error) {
	status, body, err := do(ctx, hc, http.MethodGet, base+"/api/v4/user", nil, access)
	if err != nil {
		return User{}, err
	}
	if status == http.StatusUnauthorized {
		return User{}, &repo.Error{Code: repo.CodeAuth, Err: errors.New("GitLab refused the token")}
	}
	if status != http.StatusOK {
		return User{}, &repo.Error{Code: repo.CodeNetwork, Err: fmt.Errorf("could not read the GitLab account (GitLab answered %d)", status)}
	}
	var v struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
		Avatar   string `json:"avatar_url"`
	}
	if err := json.Unmarshal(body, &v); err != nil || v.ID == 0 || v.Username == "" {
		return User{}, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("GitLab sent no account")}
	}
	return User{ID: v.ID, Username: v.Username, Avatar: v.Avatar}, nil
}

func tokensFrom(body []byte) (Tokens, error) {
	var v struct {
		Access    string `json:"access_token"`
		Refresh   string `json:"refresh_token"`
		ExpiresIn int64  `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &v); err != nil || v.Access == "" {
		return Tokens{}, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("GitLab sent no token")}
	}
	return Tokens{Access: v.Access, Refresh: v.Refresh, ExpiresIn: time.Duration(v.ExpiresIn) * time.Second}, nil
}

// oauthError is the error code in an OAuth error answer, "" if there is none.
func oauthError(body []byte) string {
	var v struct {
		Error string `json:"error"`
	}
	// Best effort: a body that is not JSON has no error code, which is the empty result the callers expect.
	_ = json.Unmarshal(body, &v)
	return v.Error
}

// statusError names the step and the status. It never carries the body, which can hold tokens.
func statusError(step string, status int) error {
	code := repo.CodeNetwork
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		code = repo.CodeAuth
	}
	return &repo.Error{Code: code, Err: fmt.Errorf("could not %s (GitLab answered %d)", step, status)}
}

// do sends one request and returns its status and bounded body. A form is posted as form-encoded; bearer is sent when set.
func do(ctx context.Context, hc *http.Client, method, u string, form url.Values, bearer string) (int, []byte, error) {
	if hc == nil {
		hc = &http.Client{Timeout: requestTimeout, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}}
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return 0, nil, &repo.Error{Code: repo.CodeInvalid, Err: err}
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := hc.Do(req)
	if err != nil {
		return 0, nil, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("could not reach GitLab")}
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return 0, nil, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("could not read GitLab's answer")}
	}
	return resp.StatusCode, bytes.TrimSpace(b), nil
}
