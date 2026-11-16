package hosts

import (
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
)

const (
	deviceGrant = "urn:ietf:params:oauth:grant-type:device_code"
	// maxResponse bounds what is read from GitHub: its sign-in answers are tiny.
	maxResponse = 64 << 10
	httpTimeout = 30 * time.Second
)

var (
	// ErrPending: the user has not finished in the browser yet; poll again.
	ErrPending = errors.New("hosts: sign-in not finished yet")
	// ErrSlowDown: polled too fast. The error is a *SlowDownError with the new interval.
	ErrSlowDown = errors.New("hosts: polling too fast")
	// ErrExpired: the device code expired before the user finished.
	ErrExpired = errors.New("hosts: the sign-in code expired")
	// ErrDenied: the user cancelled on the host.
	ErrDenied = errors.New("hosts: sign-in was cancelled on the host")
	// ErrBadRefresh: the refresh token was used, revoked or expired; sign in again.
	ErrBadRefresh = errors.New("hosts: the refresh token is no longer valid")
	// ErrNotConfigured: no client ID was given, so sign-in is off.
	ErrNotConfigured = errors.New("hosts: sign-in is not set up for this host")
	// ErrUnauthorized: the host refused the access token.
	ErrUnauthorized = errors.New("hosts: the host refused the token")
)

// SlowDownError carries the interval to use from now on.
type SlowDownError struct{ Interval time.Duration }

func (e *SlowDownError) Error() string        { return ErrSlowDown.Error() }
func (e *SlowDownError) Is(target error) bool { return target == ErrSlowDown }

// APIError is a definite answer from GitHub that is not one of the errors
// above (e.g. a wrong client ID). Unlike a network failure, trying again
// will not help.
type APIError struct {
	Code        string // GitHub's error code, e.g. "incorrect_client_credentials"
	Description string
}

func (e *APIError) Error() string {
	switch e.Code {
	case "incorrect_client_credentials":
		return "hosts: GitHub does not accept this app's client ID"
	case "device_flow_disabled":
		return "hosts: device flow is not enabled in the GitHub App's settings"
	}
	if e.Description == "" {
		return "hosts: GitHub answered " + e.Code
	}
	return "hosts: GitHub answered " + e.Code + ": " + e.Description
}

// GitHubConfig is how to reach GitHub and which GitHub App to sign in to.
type GitHubConfig struct {
	ClientID string // "" = sign-in is off
	Host     string // the git host accounts are for; "" = github.com
	LoginURL string // "" = https://github.com
	APIURL   string // "" = https://api.github.com
}

// GitHubClient is a client for GitHub's device flow. It uses no client secret.
// Safe for concurrent use.
type GitHubClient struct {
	cfg GitHubConfig
	hc  *http.Client
}

// NewGitHub returns a client. hc nil = a client with a 30 s timeout.
func NewGitHub(cfg GitHubConfig, hc *http.Client) *GitHubClient {
	if cfg.Host == "" {
		cfg.Host = "github.com"
	}
	if cfg.LoginURL == "" {
		cfg.LoginURL = "https://github.com"
	}
	if cfg.APIURL == "" {
		cfg.APIURL = "https://api.github.com"
	}
	var c http.Client
	if hc == nil {
		c.Timeout = httpTimeout
	} else {
		c = *hc
	}
	// Never follow a redirect: it would re-send the device code or refresh
	// token in the body to wherever it points.
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &GitHubClient{cfg: cfg, hc: &c}
}

// Host is the git host this client signs in to (e.g. "github.com").
func (g *GitHubClient) Host() string { return g.cfg.Host }

// Configured reports whether a client ID was given.
func (g *GitHubClient) Configured() bool { return g.cfg.ClientID != "" }

// DeviceCode is a started sign-in.
type DeviceCode struct {
	DeviceCode      string // secret: never shown or logged
	UserCode        string
	VerificationURI string
	ExpiresIn       time.Duration
	Interval        time.Duration
}

// Token is what a finished sign-in or a refresh gives.
type Token struct {
	Access           string
	Refresh          string        // "" when the app's tokens do not expire
	ExpiresIn        time.Duration // 0 = does not expire
	RefreshExpiresIn time.Duration
}

// User is who a token belongs to.
type User struct {
	Login string
	ID    int64
}

// StartDevice asks GitHub for a device code and the user code to show.
func (g *GitHubClient) StartDevice(ctx context.Context) (DeviceCode, error) {
	if !g.Configured() {
		return DeviceCode{}, ErrNotConfigured
	}
	var out struct {
		oauthError
		DeviceCode      string `json:"device_code"`
		UserCode        string `json:"user_code"`
		VerificationURI string `json:"verification_uri"`
		ExpiresIn       int64  `json:"expires_in"`
		Interval        int64  `json:"interval"`
	}
	status, err := g.post(ctx, "/login/device/code", url.Values{"client_id": {g.cfg.ClientID}}, &out)
	if err != nil {
		return DeviceCode{}, fmt.Errorf("hosts: start GitHub sign-in: %w", err)
	}
	if status == http.StatusNotFound {
		// What GitHub answers for a client ID it does not know.
		return DeviceCode{}, fmt.Errorf("hosts: start GitHub sign-in: %w", &APIError{Code: "incorrect_client_credentials"})
	}
	if err := out.err(status); err != nil {
		return DeviceCode{}, fmt.Errorf("hosts: start GitHub sign-in: %w", err)
	}
	if out.DeviceCode == "" || out.UserCode == "" || out.VerificationURI == "" {
		return DeviceCode{}, errors.New("hosts: start GitHub sign-in: the answer had no code")
	}
	if out.Interval <= 0 {
		out.Interval = 5
	}
	return DeviceCode{
		DeviceCode: out.DeviceCode, UserCode: out.UserCode, VerificationURI: out.VerificationURI,
		ExpiresIn: time.Duration(out.ExpiresIn) * time.Second, Interval: time.Duration(out.Interval) * time.Second,
	}, nil
}

// PollDevice asks once whether the user has finished. ErrPending and
// ErrSlowDown mean ask again; the caller keeps the pace.
func (g *GitHubClient) PollDevice(ctx context.Context, deviceCode string) (Token, error) {
	if !g.Configured() {
		return Token{}, ErrNotConfigured
	}
	t, err := g.tokenRequest(ctx, url.Values{
		"client_id": {g.cfg.ClientID}, "device_code": {deviceCode}, "grant_type": {deviceGrant},
	})
	if err != nil {
		return Token{}, fmt.Errorf("hosts: GitHub sign-in: %w", err)
	}
	return t, nil
}

// Refresh trades a refresh token for a new pair. GitHub kills the old pair as
// soon as it answers, so the caller must save the result before anything else.
func (g *GitHubClient) Refresh(ctx context.Context, refreshToken string) (Token, error) {
	if !g.Configured() {
		return Token{}, ErrNotConfigured
	}
	if refreshToken == "" {
		return Token{}, ErrBadRefresh
	}
	t, err := g.tokenRequest(ctx, url.Values{
		"client_id": {g.cfg.ClientID}, "grant_type": {"refresh_token"}, "refresh_token": {refreshToken},
	})
	if err != nil {
		return Token{}, fmt.Errorf("hosts: refresh GitHub token: %w", err)
	}
	return t, nil
}

func (g *GitHubClient) tokenRequest(ctx context.Context, form url.Values) (Token, error) {
	var out struct {
		oauthError
		Access           string `json:"access_token"`
		Refresh          string `json:"refresh_token"`
		ExpiresIn        int64  `json:"expires_in"`
		RefreshExpiresIn int64  `json:"refresh_token_expires_in"`
	}
	status, err := g.post(ctx, "/login/oauth/access_token", form, &out)
	if err != nil {
		return Token{}, err
	}
	if err := out.err(status, form.Get("device_code"), form.Get("refresh_token")); err != nil {
		return Token{}, err
	}
	if out.Access == "" {
		return Token{}, errors.New("the answer had no token")
	}
	return Token{
		Access: out.Access, Refresh: out.Refresh,
		ExpiresIn:        time.Duration(out.ExpiresIn) * time.Second,
		RefreshExpiresIn: time.Duration(out.RefreshExpiresIn) * time.Second,
	}, nil
}

// User asks GitHub who the access token belongs to.
func (g *GitHubClient) User(ctx context.Context, accessToken string) (User, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.cfg.APIURL+"/user", nil)
	if err != nil {
		return User{}, fmt.Errorf("hosts: GitHub user: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	var out struct {
		Login string `json:"login"`
		ID    int64  `json:"id"`
	}
	status, err := g.do(req, &out, accessToken)
	if err != nil {
		return User{}, fmt.Errorf("hosts: GitHub user: %w", err)
	}
	switch {
	case status == http.StatusUnauthorized:
		return User{}, fmt.Errorf("hosts: GitHub user: %w", ErrUnauthorized)
	case status != http.StatusOK:
		return User{}, fmt.Errorf("hosts: GitHub user: unexpected answer (HTTP %d)", status)
	case out.Login == "" || out.ID == 0:
		return User{}, errors.New("hosts: GitHub user: the answer had no user")
	}
	return User{Login: out.Login, ID: out.ID}, nil
}

// oauthError is the error part of an OAuth answer. GitHub sends these with
// HTTP 200.
type oauthError struct {
	Code        string `json:"error"`
	Description string `json:"error_description"`
	Interval    int64  `json:"interval"`
}

// codePattern is what an OAuth error code looks like; anything else is
// reported as "unknown" rather than quoted.
var codePattern = regexp.MustCompile(`^[a-z_]{1,64}$`)

// err turns the answer into an error. sent are the secrets the request
// carried; a server or proxy may echo them, so they are removed.
func (e oauthError) err(status int, sent ...string) error {
	switch e.Code {
	case "":
		if status != http.StatusOK {
			return fmt.Errorf("unexpected answer (HTTP %d)", status)
		}
		return nil
	case "authorization_pending":
		return ErrPending
	case "slow_down":
		return &SlowDownError{Interval: time.Duration(e.Interval) * time.Second}
	case "expired_token", "token_expired": // GitHub's docs use both spellings
		return ErrExpired
	case "access_denied":
		return ErrDenied
	case "bad_refresh_token":
		return ErrBadRefresh
	}
	// The description is GitHub's own fixed text for the code; it is kept
	// short in case a server puts something else there.
	code := e.Code
	if !codePattern.MatchString(code) {
		code = "unknown"
	}
	d := e.Description
	for _, s := range sent {
		if s != "" {
			d = strings.ReplaceAll(d, s, "[removed]")
		}
	}
	if len(d) > 200 {
		d = strings.ToValidUTF8(d[:200], "")
	}
	return &APIError{Code: code, Description: d}
}

// post sends a form to a login endpoint and decodes the JSON answer into out.
func (g *GitHubClient) post(ctx context.Context, path string, form url.Values, out any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.cfg.LoginURL+path, strings.NewReader(form.Encode()))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	return g.do(req, out, form.Get("device_code"), form.Get("refresh_token"))
}

// do runs the request and decodes a JSON answer of bounded size. Errors never
// quote the answer (a server or proxy may echo the request, secrets included),
// and the secrets that were sent are removed from transport errors too.
func (g *GitHubClient) do(req *http.Request, out any, sent ...string) (int, error) {
	resp, err := g.hc.Do(req)
	if err != nil {
		if ctxErr := req.Context().Err(); ctxErr != nil {
			return 0, ctxErr
		}
		msg := err.Error()
		for _, s := range sent {
			if s != "" {
				msg = strings.ReplaceAll(msg, s, "[removed]")
			}
		}
		return 0, errors.New(msg)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if err != nil {
		if ctxErr := req.Context().Err(); ctxErr != nil {
			return 0, ctxErr
		}
		return 0, fmt.Errorf("reading the answer failed (HTTP %d)", resp.StatusCode)
	}
	if len(body) > maxResponse {
		return 0, fmt.Errorf("the answer is too large (HTTP %d)", resp.StatusCode)
	}
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return 0, fmt.Errorf("the server redirected the request, which is not followed (HTTP %d)", resp.StatusCode)
	}
	if resp.StatusCode >= 500 {
		return 0, fmt.Errorf("the server failed (HTTP %d)", resp.StatusCode)
	}
	if err := json.Unmarshal(body, out); err != nil {
		if resp.StatusCode == http.StatusOK {
			return 0, errors.New("the answer was not JSON (HTTP 200)")
		}
		// A 4xx without JSON: let the caller judge by status.
		return resp.StatusCode, nil
	}
	return resp.StatusCode, nil
}
