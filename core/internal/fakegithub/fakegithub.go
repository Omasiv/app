// Package fakegithub is GitHub's sign-in endpoints over loopback, for tests:
// the device flow, token refresh and "who am I". It follows GitHub's documented
// behaviour (read 2026-11-16) and issues obviously fake tokens.
package fakegithub

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const deviceGrant = "urn:ietf:params:oauth:grant-type:device_code"

type user struct {
	login string
	id    int64
}

type device struct {
	userCode string
	state    string // "pending", "approved", "denied", "expired"
	user     user
	lastPoll time.Time
	interval int
}

// Server is GitHub's sign-in endpoints over loopback. Safe for concurrent use.
type Server struct {
	t        testing.TB
	clientID string
	srv      *httptest.Server

	mu           sync.Mutex
	now          func() time.Time
	interval     int
	accessTTL    time.Duration
	refreshTTL   time.Duration
	devices      map[string]*device // by device code
	access       map[string]user    // live access tokens
	refresh      map[string]user    // live refresh tokens
	pair         map[string]string  // refresh token -> its access token
	n            int
	tokens       int
	failN        int
	failStatus   int
	onToken      func(string)
	lastUserCode string
	cDevice      int
	cPoll        int
	cRefresh     int
	cUser        int
	cSlow        int
	failUser     int

	installs     []*install
	perPage      int    // 0 = honour the request (max 100)
	nextLinkHost string // "" = this server
	emptyForever bool   // every page is empty and has a next link
	listReqs     map[string]int
}

// Repo is a repository as the installation endpoints describe it.
type Repo struct {
	ID            int64
	Owner, Name   string
	CloneURL      string // "" = https://github.com/<owner>/<name>.git
	DefaultBranch string
	Private       bool
	Archived      bool
	Push          bool
}

type install struct {
	id          int64
	account     string
	accountType string
	all         bool
	repos       []Repo
}

// New starts a Server for a GitHub App with this client ID. It is shut down
// when the test ends.
func New(t testing.TB, clientID string) *Server {
	t.Helper()
	s := &Server{
		t: t, clientID: clientID, now: time.Now, interval: 5,
		accessTTL: 8 * time.Hour, refreshTTL: 15897600 * time.Second,
		devices: map[string]*device{}, access: map[string]user{}, refresh: map[string]user{}, pair: map[string]string{},
		listReqs: map[string]int{},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login/device/code", s.deviceCode)
	mux.HandleFunc("POST /login/oauth/access_token", s.token)
	mux.HandleFunc("GET /api/user", s.user)
	mux.HandleFunc("GET /api/user/installations", s.installations)
	mux.HandleFunc("GET /api/user/installations/{id}/repositories", s.installationRepos)
	s.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.failing(w, r) {
			return
		}
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(s.srv.Close)
	return s
}

// LoginURL stands in for https://github.com.
func (s *Server) LoginURL() string { return s.srv.URL }

// APIURL stands in for https://api.github.com.
func (s *Server) APIURL() string { return s.srv.URL + "/api" }

// SetNow replaces the clock used to judge the polling pace.
func (s *Server) SetNow(now func() time.Time) { s.locked(func() { s.now = now }) }

// SetInterval sets the polling interval advertised to new device codes (default 5).
func (s *Server) SetInterval(seconds int) { s.locked(func() { s.interval = seconds }) }

// SetExpiry sets token lifetimes. 0, 0 = tokens that never expire: no
// expires_in and no refresh token, like an app with expiry switched off.
func (s *Server) SetExpiry(access, refresh time.Duration) {
	s.locked(func() { s.accessTTL, s.refreshTTL = access, refresh })
}

// FailNext makes the next n requests answer with this HTTP status and a page
// that is not JSON and echoes the request back (as a careless proxy might).
func (s *Server) FailNext(n, status int) { s.locked(func() { s.failN, s.failStatus = n, status }) }

// OnToken registers a function called with each access token issued.
func (s *Server) OnToken(fn func(access string)) { s.locked(func() { s.onToken = fn }) }

// Approve makes the next poll for userCode succeed as this GitHub user.
func (s *Server) Approve(userCode, login string, id int64) {
	s.setState(userCode, "approved", user{login, id})
}

// Deny makes the next poll for userCode answer access_denied.
func (s *Server) Deny(userCode string) { s.setState(userCode, "denied", user{}) }

// Expire makes the next poll for userCode answer expired_token.
func (s *Server) Expire(userCode string) { s.setState(userCode, "expired", user{}) }

// Counts returns how many requests each endpoint has served.
func (s *Server) Counts() (device, poll, refresh, user int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cDevice, s.cPoll, s.cRefresh, s.cUser
}

// FailNextUser makes the next n "who am I" requests answer 502.
func (s *Server) FailNextUser(n int) { s.locked(func() { s.failUser = n }) }

// SlowDowns returns how many polls were answered slow_down.
func (s *Server) SlowDowns() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cSlow
}

// LastUserCode is the user code of the newest device code.
func (s *Server) LastUserCode() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastUserCode
}

// KillRefreshToken makes a refresh token (and its access token) stop working,
// as if it had been used or revoked elsewhere.
func (s *Server) KillRefreshToken(refresh string) {
	s.locked(func() {
		delete(s.access, s.pair[refresh])
		delete(s.refresh, refresh)
		delete(s.pair, refresh)
	})
}

func (s *Server) locked(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn()
}

func (s *Server) setState(userCode, state string, u user) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, d := range s.devices {
		if d.userCode == userCode {
			d.state, d.user = state, u
			return
		}
	}
	s.t.Errorf("fakegithub: no device code with user code %q", userCode)
}

func (s *Server) failing(w http.ResponseWriter, r *http.Request) bool {
	s.mu.Lock()
	fail := s.failN > 0
	status := s.failStatus
	if fail {
		s.failN--
	}
	s.mu.Unlock()
	if !fail {
		return false
	}
	body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<16))
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(status)
	fmt.Fprintf(
		w,
		"<html>upstream trouble. request was: %s %s auth=%s</html>",
		body,
		r.URL.RawQuery,
		r.Header.Get("Authorization"),
	)
	return true
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func oauthError(w http.ResponseWriter, code, description string, extra map[string]any) {
	m := map[string]any{
		"error":             code,
		"error_description": description,
		"error_uri":         "https://docs.github.com",
	}
	for k, v := range extra {
		m[k] = v
	}
	reply(w, http.StatusOK, m) // GitHub answers OAuth errors with 200
}

// form parses the request and fails the test if it carries a client secret:
// the device flow must work without one.
func (s *Server) form(r *http.Request) {
	_ = r.ParseForm()
	if r.Form.Get("client_secret") != "" {
		s.t.Errorf("fakegithub: %s carried a client_secret", r.URL.Path)
	}
	if !strings.Contains(r.Header.Get("Accept"), "application/json") {
		s.t.Errorf(
			"fakegithub: %s was not asked for JSON (Accept: %q)",
			r.URL.Path,
			r.Header.Get("Accept"),
		)
	}
}

func (s *Server) deviceCode(w http.ResponseWriter, r *http.Request) {
	s.form(r)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cDevice++
	if r.Form.Get("client_id") != s.clientID {
		reply(w, http.StatusNotFound, map[string]any{"error": "Not Found"})
		return
	}
	s.n++
	code := fmt.Sprintf("test-device-%d", s.n)
	d := &device{userCode: fmt.Sprintf("TEST-%04d", s.n), state: "pending", interval: s.interval}
	s.devices[code] = d
	s.lastUserCode = d.userCode
	reply(w, http.StatusOK, map[string]any{
		"device_code": code, "user_code": d.userCode,
		"verification_uri": "https://github.com/login/device",
		"expires_in":       900, "interval": d.interval,
	})
}

func (s *Server) token(w http.ResponseWriter, r *http.Request) {
	s.form(r)
	s.mu.Lock()
	var issued string
	defer func() {
		fn := s.onToken
		s.mu.Unlock()
		if issued != "" && fn != nil {
			fn(issued)
		}
	}()
	if r.Form.Get("client_id") != s.clientID {
		s.cPoll++
		oauthError(
			w,
			"incorrect_client_credentials",
			"The client_id and/or client_secret passed are incorrect.",
			nil,
		)
		return
	}
	switch r.Form.Get("grant_type") {
	case deviceGrant:
		s.cPoll++
		d, ok := s.devices[r.Form.Get("device_code")]
		if !ok {
			oauthError(w, "incorrect_device_code", "The device_code provided is not valid.", nil)
			return
		}
		now := s.now()
		tooFast := !d.lastPoll.IsZero() &&
			now.Sub(d.lastPoll) < time.Duration(d.interval)*time.Second
		d.lastPoll = now
		if tooFast {
			d.interval += 5
			s.cSlow++
			oauthError(
				w,
				"slow_down",
				"Too many requests have been made in the same timeframe.",
				map[string]any{"interval": d.interval},
			)
			return
		}
		switch d.state {
		case "pending":
			oauthError(
				w,
				"authorization_pending",
				"The authorization request is still pending.",
				nil,
			)
		case "denied":
			delete(s.devices, r.Form.Get("device_code"))
			oauthError(w, "access_denied", "The authorization request was denied.", nil)
		case "expired":
			delete(s.devices, r.Form.Get("device_code"))
			oauthError(w, "expired_token", "The device_code has expired.", nil)
		case "approved":
			delete(s.devices, r.Form.Get("device_code"))
			issued = s.issue(w, d.user)
		}
	case "refresh_token":
		s.cRefresh++
		old := r.Form.Get("refresh_token")
		u, ok := s.refresh[old]
		if !ok {
			oauthError(
				w,
				"bad_refresh_token",
				"The refresh token passed is incorrect or expired.",
				nil,
			)
			return
		}
		delete(s.access, s.pair[old])
		delete(s.refresh, old)
		delete(s.pair, old)
		issued = s.issue(w, u)
	default:
		oauthError(w, "unsupported_grant_type", "The grant_type is not supported.", nil)
	}
}

// issue writes a token response. Callers hold s.mu.
func (s *Server) issue(w http.ResponseWriter, u user) string {
	access := fmt.Sprintf("test-access-%d", s.tokenNumber())
	s.access[access] = u
	m := map[string]any{"access_token": access, "token_type": "bearer", "scope": ""}
	if s.accessTTL > 0 {
		refresh := strings.Replace(access, "access", "refresh", 1)
		s.refresh[refresh] = u
		s.pair[refresh] = access
		m["expires_in"] = int(s.accessTTL.Seconds())
		m["refresh_token"] = refresh
		m["refresh_token_expires_in"] = int(s.refreshTTL.Seconds())
	}
	reply(w, http.StatusOK, m)
	return access
}

// tokenNumber counts tokens separately from device codes, so the first pair
// is always test-access-1 / test-refresh-1.
func (s *Server) tokenNumber() int {
	s.tokens++
	return s.tokens
}

func (s *Server) user(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cUser++
	if s.failUser > 0 {
		s.failUser--
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	u, ok := s.access[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")]
	if !ok {
		reply(w, http.StatusUnauthorized, map[string]any{"message": "Bad credentials"})
		return
	}
	reply(
		w,
		http.StatusOK,
		map[string]any{
			"login":      u.login,
			"id":         u.id,
			"avatar_url": fmt.Sprintf("https://avatars.example.com/u/%d", u.id),
		},
	)
}

// AddInstallation installs the app on an account (accountType "User" or
// "Organization"); all = "All repositories". It returns the installation ID.
func (s *Server) AddInstallation(account, accountType string, all bool) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	in := &install{
		id:          int64(1000 + len(s.installs)),
		account:     account,
		accountType: accountType,
		all:         all,
	}
	s.installs = append(s.installs, in)
	return in.id
}

// RemoveInstallations uninstalls the app everywhere.
func (s *Server) RemoveInstallations() { s.locked(func() { s.installs = nil }) }

// AddRepo makes a repository visible through an installation.
func (s *Server) AddRepo(installationID int64, r Repo) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, in := range s.installs {
		if in.id == installationID {
			in.repos = append(in.repos, r)
			return
		}
	}
	s.t.Fatalf("fakegithub: no installation %d", installationID)
}

// SetPerPage forces a page size, so tests paginate with few items.
func (s *Server) SetPerPage(n int) { s.locked(func() { s.perPage = n }) }

// SetEmptyPagesForever makes every list page empty with a next link.
func (s *Server) SetEmptyPagesForever(on bool) { s.locked(func() { s.emptyForever = on }) }

// SetNextLinkHost makes "next" links point at another host.
func (s *Server) SetNextLinkHost(host string) { s.locked(func() { s.nextLinkHost = host }) }

// ListRequests returns how many list requests reached path
// ("/user/installations" or "/user/installations/<id>/repositories").
func (s *Server) ListRequests(path string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.listReqs[path]
}

// listAuth checks the bearer token and API headers. Callers hold s.mu.
func (s *Server) listAuth(w http.ResponseWriter, r *http.Request) bool {
	s.listReqs[strings.TrimPrefix(r.URL.Path, "/api")]++
	if r.Header.Get("X-GitHub-Api-Version") == "" ||
		r.Header.Get("Accept") != "application/vnd.github+json" {
		reply(
			w,
			http.StatusBadRequest,
			map[string]any{"message": "fakegithub: missing API version or Accept header"},
		)
		return false
	}
	if _, ok := s.access[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")]; !ok {
		reply(w, http.StatusUnauthorized, map[string]any{"message": "Bad credentials"})
		return false
	}
	return true
}

// page cuts items to the requested page and sets the Link header. Callers hold s.mu.
func (s *Server) page(w http.ResponseWriter, r *http.Request, n int) (lo, hi int) {
	per, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	if per <= 0 {
		per = 30
	}
	per = min(per, 100)
	if s.perPage > 0 {
		per = s.perPage
	}
	pg, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pg = max(pg, 1)
	lo, hi = min((pg-1)*per, n), min(pg*per, n)
	if s.emptyForever {
		lo, hi, n = 0, 0, pg+1
	}
	if hi < n {
		host := r.Host
		if s.nextLinkHost != "" {
			host = s.nextLinkHost
		}
		q := r.URL.Query()
		q.Set("page", strconv.Itoa(pg+1))
		w.Header().
			Set("Link", fmt.Sprintf(`<http://%s%s?%s>; rel="next", <http://%s%s?page=1>; rel="first"`, host, r.URL.Path, q.Encode(), host, r.URL.Path))
	}
	return lo, hi
}

func (s *Server) installations(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.listAuth(w, r) {
		return
	}
	lo, hi := s.page(w, r, len(s.installs))
	out := []map[string]any{}
	for _, in := range s.installs[lo:hi] {
		sel := "selected"
		if in.all {
			sel = "all"
		}
		out = append(out, map[string]any{
			"id": in.id, "app_slug": "test-app", "repository_selection": sel,
			"account":  map[string]any{"login": in.account, "type": in.accountType},
			"html_url": "https://github.com/settings/installations/" + strconv.FormatInt(in.id, 10),
		})
	}
	reply(w, http.StatusOK, map[string]any{"total_count": len(s.installs), "installations": out})
}

func (s *Server) installationRepos(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.listAuth(w, r) {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var in *install
	for _, x := range s.installs {
		if x.id == id {
			in = x
		}
	}
	if in == nil {
		reply(w, http.StatusNotFound, map[string]any{"message": "Not Found"})
		return
	}
	lo, hi := s.page(w, r, len(in.repos))
	out := []map[string]any{}
	for _, rp := range in.repos[lo:hi] {
		clone := rp.CloneURL
		if clone == "" {
			clone = "https://github.com/" + rp.Owner + "/" + rp.Name + ".git"
		}
		branch := rp.DefaultBranch
		if branch == "" {
			branch = "main"
		}
		out = append(out, map[string]any{
			"id": rp.ID, "name": rp.Name, "full_name": rp.Owner + "/" + rp.Name,
			"owner": map[string]any{
				"login": rp.Owner,
			}, "private": rp.Private, "archived": rp.Archived,
			"default_branch": branch, "clone_url": clone, "html_url": "https://github.com/" + rp.Owner + "/" + rp.Name,
			"permissions": map[string]any{
				"admin":    false,
				"maintain": false,
				"push":     rp.Push,
				"triage":   rp.Push,
				"pull":     true,
			},
			// Padding like a real repository object, so page sizes are realistic.
			"description": strings.Repeat("d", 2000),
		})
	}
	reply(
		w,
		http.StatusOK,
		map[string]any{
			"total_count":          len(in.repos),
			"repository_selection": "selected",
			"repositories":         out,
		},
	)
}
