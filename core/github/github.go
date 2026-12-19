// Package github is the GitHub sign-in for github.com (ADR 0096): the OAuth device flow, refresh, and the token's owner.
// It keeps no state and no secrets; the shell passes the client ID and holds the tokens. Installations of the GitHub App
// are not handled here.
package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/Omasiv/app/core/repo"
)

// DefaultBase is github.com, where the device flow lives. DefaultAPI is the REST API.
const (
	DefaultBase = "https://github.com"
	DefaultAPI  = "https://api.github.com"
)

// apiVersion is the REST API version the sign-in asks for.
const apiVersion = "2022-11-28"

const (
	requestTimeout = 30 * time.Second
	maxBody        = 1 << 20
	deviceGrant    = "urn:ietf:params:oauth:grant-type:device_code"
)

// The statuses a poll can return. Only signedIn carries tokens; slowDown carries the new interval.
const (
	Pending  = "pending"
	SlowDown = "slowDown"
	Denied   = "denied"
	Expired  = "expired"
	SignedIn = "signedIn"
)

// ErrNoClient is the refusal for a sign-in with no client ID: the build does not set one.
var ErrNoClient = &repo.Error{Code: repo.CodeInvalid, Err: errors.New("GitHub sign-in is not set up in this build")}

// ErrBadRefresh is the refusal for a refresh token GitHub no longer accepts: the user must sign in again.
var ErrBadRefresh = &repo.Error{Code: repo.CodeAuth, Err: errors.New("the GitHub sign-in has ended: sign in again")}

// Device is what the user needs to approve the sign-in, and what the poll needs to ask about it.
type Device struct {
	DeviceCode      string
	UserCode        string
	VerificationURI string
	ExpiresIn       time.Duration
	Interval        time.Duration
}

// Tokens is an access token and the refresh token that replaces it. ExpiresIn and RefreshExpiresIn are zero when
// GitHub does not say.
type Tokens struct {
	Access           string
	Refresh          string
	ExpiresIn        time.Duration
	RefreshExpiresIn time.Duration
}

// Poll is one answer. Tokens are set only for SignedIn; Interval is the new pace for SlowDown.
type Poll struct {
	Status   string
	Tokens   Tokens
	Interval time.Duration
}

// User is the account the token belongs to.
type User struct {
	ID    int64
	Login string
	// Avatar is the address of the user's picture, or "".
	Avatar string
}

// StartDevice asks GitHub for a device code and the user code to show. base is the GitHub origin.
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
	status, body, err := do(ctx, hc, http.MethodPost, base+"/login/device/code",
		url.Values{"client_id": {clientID}}, "")
	if err != nil {
		return Device{}, err
	}
	if status == http.StatusNotFound {
		return Device{}, &repo.Error{Code: repo.CodeInvalid, Err: errors.New("GitHub does not accept this app's client ID")}
	}
	if code := oauthError(body); code != "" {
		return Device{}, oauthFailure(code, "start the GitHub sign-in")
	}
	if status != http.StatusOK {
		return Device{}, statusError("start the GitHub sign-in", status)
	}
	if err := json.Unmarshal(body, &v); err != nil {
		return Device{}, statusError("read the GitHub sign-in", status)
	}
	if v.DeviceCode == "" || v.UserCode == "" || v.VerificationURI == "" {
		return Device{}, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("GitHub sent no sign-in code")}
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

// PollDevice asks once whether the user has approved the sign-in. pending, slowDown, denied and expired are answers;
// only signedIn comes with tokens.
func PollDevice(ctx context.Context, hc *http.Client, base, clientID, deviceCode string) (Poll, error) {
	if clientID == "" {
		return Poll{}, ErrNoClient
	}
	return tokenRequest(ctx, hc, base, url.Values{
		"client_id": {clientID}, "device_code": {deviceCode}, "grant_type": {deviceGrant},
	}, "finish the GitHub sign-in")
}

// Refresh trades a refresh token for a new pair. GitHub invalidates the old pair when it answers, so the caller must save
// the new pair before it uses the new access token.
func Refresh(ctx context.Context, hc *http.Client, base, clientID, refresh string) (Tokens, error) {
	if clientID == "" {
		return Tokens{}, ErrNoClient
	}
	if refresh == "" {
		return Tokens{}, ErrBadRefresh
	}
	p, err := tokenRequest(ctx, hc, base, url.Values{
		"grant_type": {"refresh_token"}, "refresh_token": {refresh}, "client_id": {clientID},
	}, "refresh the GitHub sign-in")
	if err != nil {
		return Tokens{}, err
	}
	if p.Status != SignedIn {
		return Tokens{}, ErrBadRefresh
	}
	return p.Tokens, nil
}

// Verify reads the account the access token belongs to. A refused token is auth. A 403 is
// not: the host answers it when it limits requests.
func Verify(ctx context.Context, hc *http.Client, api, access string) (User, error) {
	status, body, err := do(ctx, hc, http.MethodGet, api+"/user", nil, access)
	if err != nil {
		return User{}, err
	}
	if status == http.StatusUnauthorized {
		return User{}, &repo.Error{Code: repo.CodeAuth, Err: errors.New("GitHub refused the token")}
	}
	if status != http.StatusOK {
		return User{}, &repo.Error{Code: repo.CodeNetwork, Err: fmt.Errorf("could not read the GitHub account (GitHub answered %d)", status)}
	}
	var v struct {
		ID     int64  `json:"id"`
		Login  string `json:"login"`
		Avatar string `json:"avatar_url"`
	}
	if err := json.Unmarshal(body, &v); err != nil || v.ID == 0 || v.Login == "" {
		return User{}, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("GitHub sent no account")}
	}
	return User{ID: v.ID, Login: v.Login, Avatar: v.Avatar}, nil
}

// tokenRequest posts to the token endpoint. GitHub answers OAuth errors with HTTP 200, so the code is read from the body
// first.
func tokenRequest(ctx context.Context, hc *http.Client, base string, form url.Values, step string) (Poll, error) {
	status, body, err := do(ctx, hc, http.MethodPost, base+"/login/oauth/access_token", form, "")
	if err != nil {
		return Poll{}, err
	}
	var v struct {
		Access           string `json:"access_token"`
		Refresh          string `json:"refresh_token"`
		ExpiresIn        int64  `json:"expires_in"`
		RefreshExpiresIn int64  `json:"refresh_token_expires_in"`
		Interval         int64  `json:"interval"`
	}
	if code := oauthError(body); code != "" {
		switch code {
		case "authorization_pending":
			return Poll{Status: Pending}, nil
		case "slow_down":
			iv := time.Duration(0)
			if err := json.Unmarshal(body, &v); err == nil && v.Interval > 0 {
				iv = time.Duration(v.Interval) * time.Second
			}
			return Poll{Status: SlowDown, Interval: iv}, nil
		case "access_denied":
			return Poll{Status: Denied}, nil
		case "expired_token", "token_expired":
			return Poll{Status: Expired}, nil
		case "bad_refresh_token", "invalid_grant":
			return Poll{}, ErrBadRefresh
		}
		return Poll{}, oauthFailure(code, step)
	}
	if status != http.StatusOK {
		return Poll{}, statusError(step, status)
	}
	if err := json.Unmarshal(body, &v); err != nil || v.Access == "" {
		return Poll{}, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("GitHub sent no token")}
	}
	return Poll{Status: SignedIn, Tokens: Tokens{
		Access:           v.Access,
		Refresh:          v.Refresh,
		ExpiresIn:        time.Duration(v.ExpiresIn) * time.Second,
		RefreshExpiresIn: time.Duration(v.RefreshExpiresIn) * time.Second,
	}}, nil
}

// codePattern is what an OAuth error code looks like. Anything else is reported as "unknown", never quoted.
var codePattern = regexp.MustCompile(`^[a-z_]{1,64}$`)

// oauthFailure is the error for an OAuth code this sign-in does not expect.
func oauthFailure(code, step string) error {
	if code == "device_flow_disabled" {
		return &repo.Error{Code: repo.CodeInvalid, Err: errors.New("device flow is not enabled for this GitHub App")}
	}
	if !codePattern.MatchString(code) {
		code = "unknown"
	}
	return &repo.Error{Code: repo.CodeNetwork, Err: fmt.Errorf("could not %s (GitHub answered %s)", step, code)}
}

// statusError names the step and the status. It never carries the body, which can hold tokens.
func statusError(step string, status int) error {
	code := repo.CodeNetwork
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		code = repo.CodeAuth
	}
	return &repo.Error{Code: code, Err: fmt.Errorf("could not %s (GitHub answered %d)", step, status)}
}

// oauthError is the error code in an OAuth answer, "" if there is none.
func oauthError(body []byte) string {
	var v struct {
		Error string `json:"error"`
	}
	// Best effort: a body that is not JSON has no error code, which is the empty result the callers expect.
	_ = json.Unmarshal(body, &v)
	return v.Error
}

// do sends one request and returns its status and bounded body. A form is posted as form-encoded; bearer is sent when
// set. Redirects are not followed, so a secret cannot be sent on to another host.
func do(ctx context.Context, hc *http.Client, method, u string, form url.Values, bearer string) (int, []byte, error) {
	if hc == nil {
		hc = &http.Client{Timeout: requestTimeout}
	}
	c := *hc
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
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
	req.Header.Set("X-GitHub-Api-Version", apiVersion)
	resp, err := c.Do(req)
	if err != nil {
		return 0, nil, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("could not reach GitHub")}
	}
	defer func() { _ = resp.Body.Close() }()
	// Read one byte past the cap, so an answer over the cap is reported as too large, not as unreadable.
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return 0, nil, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("could not read GitHub's answer")}
	}
	if len(b) > maxBody {
		return 0, nil, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("GitHub's answer is too large to read")}
	}
	return resp.StatusCode, bytes.TrimSpace(b), nil
}
