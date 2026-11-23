// Package fakemasto is an in-process Mastodon-API server for tests (hard
// rule 7): instance info, app registration, OAuth with PKCE, statuses with
// idempotency keys, and a status's context. Every request to its host is
// served through Client's transport; nothing touches the network except the
// app's own loopback OAuth callback.
package fakemasto

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
)

const (
	// Host and URL of the one test instance.
	Host = "masto.example.com"
	URL  = "https://" + Host
	// Token is the access token the fake accepts until Revoke.
	Token = "token-alice"
	// AccountID and Acct are the one test user.
	AccountID = "1001"
	Acct      = "alice"
)

// Post is a status the fake received.
type Post struct {
	ID, Key, Text, Visibility, Language string
	// Media is the alt text of each attached image, in order.
	Media []string
}

type reply struct {
	id, acct, name, html string
}

type counts struct{ replies, favs, boosts int }

// Server is the fake. Safe for concurrent use.
type Server struct {
	mu      sync.Mutex
	posts   []Post
	byKey   map[string]Post
	replies map[string][]reply
	counts  map[string]counts
	revoked bool
	drop    bool
	limit   int               // status posts still to refuse with 429
	media   map[string]string // media id -> alt text
	next    int

	apps  map[string]string // client id -> secret
	codes map[string]codeInfo
	// RefuseLoopback makes app registration refuse an http redirect URI, to force the code-paste flow.
	RefuseLoopback bool
	// Browser requests seen, for tests that assert the flow.
	registered int
}

type codeInfo struct {
	clientID, challenge, redirect string
}

// New returns a fake with the one test user.
func New() *Server {
	return &Server{
		byKey:   map[string]Post{},
		media:   map[string]string{},
		replies: map[string][]reply{},
		counts:  map[string]counts{},
		apps:    map[string]string{},
		codes:   map[string]codeInfo{},
	}
}

// Client returns an http.Client whose every request to a non-loopback host
// is answered by the fake.
func (s *Server) Client() *http.Client {
	return &http.Client{
		Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
			if h := r.URL.Hostname(); h == "127.0.0.1" || h == "localhost" {
				return http.DefaultTransport.RoundTrip(r)
			}
			rec := httptest.NewRecorder()
			s.serve(rec, r)
			s.mu.Lock()
			drop := s.drop && r.Method == http.MethodPost && r.URL.Path == "/api/v1/statuses"
			if drop {
				s.drop = false
			}
			s.mu.Unlock()
			if drop {
				return nil, errors.New("fakemasto: connection reset")
			}
			return rec.Result(), nil
		}),
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// Posts returns the statuses received, oldest first.
func (s *Server) Posts() []Post {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Post(nil), s.posts...)
}

// RateLimitNext makes the next n status posts fail with 429 Too Many Requests.
func (s *Server) RateLimitNext(n int) { s.mu.Lock(); s.limit = n; s.mu.Unlock() }

// DropNextResponse makes the next status post succeed on the server but fail on the wire.
func (s *Server) DropNextResponse() { s.mu.Lock(); s.drop = true; s.mu.Unlock() }

// Revoke makes every authorized request answer 401.
func (s *Server) Revoke() { s.mu.Lock(); s.revoked = true; s.mu.Unlock() }

// Restore undoes Revoke: the token works again, as after signing in again.
func (s *Server) Restore() { s.mu.Lock(); s.revoked = false; s.mu.Unlock() }

// AddReply adds a reply under a status.
func (s *Server) AddReply(statusID, acct, name, html string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	s.replies[statusID] = append(
		s.replies[statusID],
		reply{id: "r" + itoa(s.next), acct: acct, name: name, html: html},
	)
}

// SetCounts sets a status's reply, favourite and boost counts.
func (s *Server) SetCounts(statusID string, replies, favs, boosts int) {
	s.mu.Lock()
	s.counts[statusID] = counts{replies, favs, boosts}
	s.mu.Unlock()
}

// DeletePost removes a status, as its author deleting it would.
func (s *Server) DeletePost(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, p := range s.posts {
		if p.ID == id {
			s.posts = append(s.posts[:i], s.posts[i+1:]...)
			break
		}
	}
}

// Registered is how many apps were registered.
func (s *Server) Registered() int { s.mu.Lock(); defer s.mu.Unlock(); return s.registered }

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	if r.URL.Hostname() != Host {
		http.NotFound(w, r)
		return
	}
	switch p := r.URL.Path; {
	case p == "/api/v2/instance":
		writeJSON(
			w,
			200,
			map[string]any{
				"configuration": map[string]any{
					"statuses": map[string]any{
						"max_characters":              500,
						"characters_reserved_per_url": 23,
					},
				},
			},
		)
	case p == "/api/v1/apps" && r.Method == http.MethodPost:
		s.registerApp(w, r)
	case p == "/oauth/authorize":
		s.authorize(w, r)
	case p == "/oauth/token" && r.Method == http.MethodPost:
		s.token(w, r)
	case strings.HasPrefix(p, "/api/"):
		s.api(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) authed(w http.ResponseWriter, r *http.Request) bool {
	s.mu.Lock()
	revoked := s.revoked
	s.mu.Unlock()
	if revoked || r.Header.Get("Authorization") != "Bearer "+Token {
		writeJSON(w, 401, map[string]string{"error": "The access token is invalid"})
		return false
	}
	return true
}

func (s *Server) api(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) {
		return
	}
	p := r.URL.Path
	switch {
	case p == "/api/v1/accounts/verify_credentials":
		writeJSON(
			w,
			200,
			map[string]any{
				"id":           AccountID,
				"acct":         Acct,
				"display_name": "Alice",
				"avatar":       URL + "/avatar.png",
			},
		)
	case p == "/api/v2/media" && r.Method == http.MethodPost:
		if err := r.ParseMultipartForm(16 << 20); err != nil {
			writeJSON(w, 422, map[string]string{"error": "bad upload"})
			return
		}
		if _, _, err := r.FormFile("file"); err != nil {
			writeJSON(w, 422, map[string]string{"error": "no file"})
			return
		}
		s.mu.Lock()
		s.next++
		id := "m" + itoa(s.next)
		s.media[id] = r.FormValue("description")
		s.mu.Unlock()
		writeJSON(w, 200, map[string]any{"id": id, "url": URL + "/media/" + id})
	case p == "/api/v1/statuses" && r.Method == http.MethodPost:
		s.postStatus(w, r)
	case strings.HasPrefix(p, "/api/v1/statuses/"):
		rest := strings.TrimPrefix(p, "/api/v1/statuses/")
		id, sub, _ := strings.Cut(rest, "/")
		s.mu.Lock()
		known := false
		for _, po := range s.posts {
			if po.ID == id {
				known = true
			}
		}
		c := s.counts[id]
		rs := s.replies[id]
		s.mu.Unlock()
		if !known {
			writeJSON(w, 404, map[string]string{"error": "Record not found"})
			return
		}
		switch sub {
		case "":
			if c.replies == 0 {
				c.replies = len(rs)
			}
			writeJSON(
				w,
				200,
				map[string]any{
					"id":               id,
					"url":              URL + "/@" + Acct + "/" + id,
					"replies_count":    c.replies,
					"favourites_count": c.favs,
					"reblogs_count":    c.boosts,
				},
			)
		case "context":
			desc := []map[string]any{}
			for _, x := range rs {
				desc = append(desc, map[string]any{
					"id": x.id, "url": URL + "/@" + x.acct + "/" + x.id, "content": x.html, "created_at": "2026-11-21T10:00:00.000Z",
					"account": map[string]any{
						"acct":         x.acct,
						"display_name": x.name,
						"avatar":       URL + "/a.png",
					},
				})
			}
			writeJSON(w, 200, map[string]any{"ancestors": []any{}, "descendants": desc})
		default:
			http.NotFound(w, r)
		}
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) postStatus(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Status     string   `json:"status"`
		Visibility string   `json:"visibility"`
		Language   string   `json:"language"`
		MediaIDs   []string `json:"media_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, 422, map[string]string{"error": "bad body"})
		return
	}
	key := r.Header.Get("Idempotency-Key")
	s.mu.Lock()
	if s.limit > 0 {
		s.limit--
		s.mu.Unlock()
		w.Header().Set("Retry-After", "1")
		writeJSON(w, 429, map[string]string{"error": "Too many requests"})
		return
	}
	if p, ok := s.byKey[key]; ok && key != "" {
		s.mu.Unlock()
		writeJSON(w, 200, map[string]any{"id": p.ID, "url": URL + "/@" + Acct + "/" + p.ID})
		return
	}
	s.next++
	p := Post{
		ID:         "s" + itoa(s.next),
		Key:        key,
		Text:       in.Status,
		Visibility: in.Visibility,
		Language:   in.Language,
	}
	for _, id := range in.MediaIDs {
		alt, ok := s.media[id]
		if !ok {
			s.mu.Unlock()
			writeJSON(w, 422, map[string]string{"error": "unknown media " + id})
			return
		}
		p.Media = append(p.Media, alt)
	}
	s.posts = append(s.posts, p)
	if key != "" {
		s.byKey[key] = p
	}
	s.mu.Unlock()
	writeJSON(w, 200, map[string]any{"id": p.ID, "url": URL + "/@" + Acct + "/" + p.ID})
}

func (s *Server) registerApp(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ClientName   string `json:"client_name"`
		RedirectURIs string `json:"redirect_uris"`
		Scopes       string `json:"scopes"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	if s.RefuseLoopback && strings.HasPrefix(in.RedirectURIs, "http://") {
		writeJSON(
			w,
			422,
			map[string]string{"error": "Validation failed: Redirect URI must be an HTTPS URI"},
		)
		return
	}
	id, secret := randHex(8), randHex(16)
	s.mu.Lock()
	s.apps[id] = secret
	s.registered++
	s.mu.Unlock()
	writeJSON(
		w,
		200,
		map[string]any{"client_id": id, "client_secret": secret, "redirect_uri": in.RedirectURIs},
	)
}

// authorize approves at once: it redirects to the redirect URI with a code (or shows it, for the out-of-band flow).
func (s *Server) authorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	s.mu.Lock()
	_, ok := s.apps[q.Get("client_id")]
	s.mu.Unlock()
	if !ok || q.Get("response_type") != "code" || q.Get("code_challenge_method") != "S256" ||
		q.Get("code_challenge") == "" {
		writeJSON(w, 400, map[string]string{"error": "invalid_request"})
		return
	}
	code := randHex(12)
	s.mu.Lock()
	s.codes[code] = codeInfo{
		clientID:  q.Get("client_id"),
		challenge: q.Get("code_challenge"),
		redirect:  q.Get("redirect_uri"),
	}
	s.mu.Unlock()
	redirect := q.Get("redirect_uri")
	if redirect == "urn:ietf:wg:oauth:2.0:oob" {
		writeJSON(w, 200, map[string]string{"code": code})
		return
	}
	u, err := url.Parse(redirect)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid_redirect"})
		return
	}
	v := u.Query()
	v.Set("code", code)
	v.Set("state", q.Get("state"))
	u.RawQuery = v.Encode()
	http.Redirect(w, r, u.String(), http.StatusFound)
}

func (s *Server) token(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	f := r.PostForm
	s.mu.Lock()
	info, ok := s.codes[f.Get("code")]
	delete(s.codes, f.Get("code"))
	secret := s.apps[f.Get("client_id")]
	s.mu.Unlock()
	sum := sha256.Sum256([]byte(f.Get("code_verifier")))
	if !ok || info.clientID != f.Get("client_id") || secret != f.Get("client_secret") ||
		base64.RawURLEncoding.EncodeToString(
			sum[:],
		) != info.challenge || info.redirect != f.Get("redirect_uri") {
		writeJSON(w, 400, map[string]string{"error": "invalid_grant"})
		return
	}
	writeJSON(
		w,
		200,
		map[string]any{
			"access_token": Token,
			"token_type":   "Bearer",
			"scope":        f.Get("scope"),
			"created_at":   1,
		},
	) // #nosec
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Browser approves an authorization at once. For a loopback redirect it
// delivers the redirect to the app's callback and returns no code; for the
// out-of-band flow it returns the code the user would copy.
func (s *Server) Browser(authURL string) (string, error) {
	resp, err := s.Client().Get(authURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		var v struct {
			Code string `json:"code"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
			return "", err
		}
		return v.Code, nil
	}
	loc := resp.Header.Get("Location")
	if loc == "" {
		return "", errors.New(
			"fakemasto: authorize answered " + resp.Status + " without a redirect",
		)
	}
	go func() {
		if r, err := http.Get(loc); err == nil {
			r.Body.Close()
		}
	}()
	return "", nil
}
