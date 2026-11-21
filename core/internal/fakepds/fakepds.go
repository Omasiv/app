// Package fakepds is an in-process atproto PDS and OAuth authorization
// server for tests (hard rule 7): handle and DID resolution, PAR, a browser
// that approves at once, DPoP-checked token and refresh, and the repo calls
// the app makes. Every host is served through Client's transport; nothing
// touches the network except the app's own 127.0.0.1 OAuth callback.
package fakepds

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
)

const (
	// Handle and DID of the one test user.
	Handle = "alice.example.com"
	DID    = "did:plc:alicetestuserabcdefghijk"
	// PDS is the user's PDS, which is also its authorization server.
	PDS = "https://pds.example.com"
)

// Server is the fake. Safe for concurrent use.
type Server struct {
	mu       sync.Mutex
	codes    map[string]string // code -> DPoP key thumbprint-ish (the proof's jwk), unused but checked present
	requests map[string]url.Values
	access   map[string]bool
	refresh  map[string]bool
	nonce    string
	records  map[string]record // at-uri -> record
	blobs    map[string][]byte
	calls    map[string]int
	fail     map[string]int // nsid -> failures left
	// TokenTTL is the access token lifetime reported (seconds).
	TokenTTL int
}

type record struct {
	cid   string
	value json.RawMessage
}

// New returns an empty fake.
func New() *Server {
	return &Server{
		codes: map[string]string{}, requests: map[string]url.Values{}, access: map[string]bool{}, refresh: map[string]bool{},
		nonce: "nonce-1", records: map[string]record{}, blobs: map[string][]byte{}, calls: map[string]int{}, fail: map[string]int{},
		TokenTTL: 3600,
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
			return rec.Result(), nil
		}),
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// LookupTXT answers the handle's _atproto TXT record.
func (s *Server) LookupTXT(_ context.Context, name string) ([]string, error) {
	if name == "_atproto."+Handle {
		return []string{"did=" + DID}, nil
	}
	return nil, fmt.Errorf("no TXT for %s", name)
}

// Browser approves the authorization at once: it follows the authorization
// URL and delivers the redirect to the app's loopback callback.
func (s *Server) Browser(authURL string) error {
	c := s.Client()
	resp, err := c.Get(authURL)
	if err != nil {
		return err
	}
	resp.Body.Close()
	loc := resp.Header.Get("Location")
	if loc == "" {
		return fmt.Errorf("fakepds: authorize answered %d without a redirect", resp.StatusCode)
	}
	go func() {
		if r, err := http.Get(loc); err == nil {
			r.Body.Close()
		}
	}()
	return nil
}

// Calls counts requests to an XRPC method (e.g. "com.atproto.repo.putRecord").
func (s *Server) Calls(nsid string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls[nsid]
}

// FailNext makes the next n calls to nsid answer 502.
func (s *Server) FailNext(nsid string, n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fail[nsid] = n
}

// ExpireAccess makes every current access token invalid.
func (s *Server) ExpireAccess() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.access = map[string]bool{}
}

// RotateNonce changes the DPoP nonce, so the next request is challenged.
func (s *Server) RotateNonce() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nonce = "nonce-" + token()[:8]
}

// Record returns a stored record's value, or nil.
func (s *Server) Record(uri string) json.RawMessage {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.records[uri].value
}

// Records lists stored record URIs in a collection.
func (s *Server) Records(collection string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for u := range s.records {
		if strings.Contains(u, "/"+collection+"/") {
			out = append(out, u)
		}
	}
	return out
}

func token() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	host := r.URL.Hostname()
	switch {
	case host == Handle && r.URL.Path == "/.well-known/atproto-did":
		_, _ = io.WriteString(w, DID)
	case host == "plc.directory" && r.URL.Path == "/"+DID:
		writeJSON(w, 200, map[string]any{
			"id": DID, "alsoKnownAs": []string{"at://" + Handle},
			"service": []map[string]string{
				{"id": "#atproto_pds", "type": "AtprotoPersonalDataServer", "serviceEndpoint": PDS},
			},
		})
	case "https://"+host == PDS:
		s.servePDS(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) servePDS(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/.well-known/oauth-protected-resource":
		writeJSON(w, 200, map[string]any{"resource": PDS, "authorization_servers": []string{PDS}})
	case "/.well-known/oauth-authorization-server":
		writeJSON(w, 200, map[string]any{
			"issuer": PDS, "authorization_endpoint": PDS + "/oauth/authorize", "token_endpoint": PDS + "/oauth/token",
			"pushed_authorization_request_endpoint": PDS + "/oauth/par", "code_challenge_methods_supported": []string{"S256"},
			"dpop_signing_alg_values_supported": []string{
				"ES256",
			}, "require_pushed_authorization_requests": true,
		})
	case "/oauth/par":
		s.par(w, r)
	case "/oauth/authorize":
		s.authorize(w, r)
	case "/oauth/token":
		s.token(w, r)
	default:
		if nsid, ok := strings.CutPrefix(r.URL.Path, "/xrpc/"); ok {
			s.xrpc(w, r, nsid)
			return
		}
		http.NotFound(w, r)
	}
}

// dpopOK challenges a request whose DPoP proof does not carry the current
// nonce (the proof is a JWT; only its presence and nonce claim are checked).
func (s *Server) dpopOK(w http.ResponseWriter, r *http.Request, resource bool) bool {
	proof := r.Header.Get("DPoP")
	parts := strings.Split(proof, ".")
	if len(parts) != 3 {
		writeJSON(w, 400, map[string]string{"error": "invalid_dpop_proof"})
		return false
	}
	claims := decodeSegment(parts[1])
	if claims["nonce"] != s.nonce {
		w.Header().Set("DPoP-Nonce", s.nonce)
		if resource {
			w.Header().Set("WWW-Authenticate", `DPoP error="use_dpop_nonce"`)
			writeJSON(w, 401, map[string]string{"error": "use_dpop_nonce"})
		} else {
			writeJSON(w, 400, map[string]string{"error": "use_dpop_nonce"})
		}
		return false
	}
	return true
}

func (s *Server) par(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.dpopOK(w, r, false) {
		return
	}
	_ = r.ParseForm()
	for _, k := range []string{"client_id", "redirect_uri", "code_challenge", "state", "scope"} {
		if r.PostForm.Get(k) == "" {
			writeJSON(
				w,
				400,
				map[string]string{"error": "invalid_request", "error_description": "missing " + k},
			)
			return
		}
	}
	uri := "urn:ietf:params:oauth:request_uri:" + token()
	s.requests[uri] = r.PostForm
	w.Header().Set("DPoP-Nonce", s.nonce)
	writeJSON(w, 201, map[string]any{"request_uri": uri, "expires_in": 60})
}

func (s *Server) authorize(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	req, ok := s.requests[r.URL.Query().Get("request_uri")]
	if !ok {
		http.Error(w, "unknown request", 400)
		return
	}
	code := "code-" + token()
	s.codes[code] = req.Get("code_challenge")
	q := url.Values{"code": {code}, "state": {req.Get("state")}, "iss": {PDS}}
	http.Redirect(w, r, req.Get("redirect_uri")+"?"+q.Encode(), http.StatusFound)
}

func (s *Server) token(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.dpopOK(w, r, false) {
		return
	}
	_ = r.ParseForm()
	switch r.PostForm.Get("grant_type") {
	case "authorization_code":
		challenge, ok := s.codes[r.PostForm.Get("code")]
		sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
		if !ok || challenge != base64URL(sum[:]) {
			writeJSON(w, 400, map[string]string{"error": "invalid_grant"})
			return
		}
		delete(s.codes, r.PostForm.Get("code"))
	case "refresh_token":
		if !s.refresh[r.PostForm.Get("refresh_token")] {
			writeJSON(w, 400, map[string]string{"error": "invalid_grant"})
			return
		}
		delete(s.refresh, r.PostForm.Get("refresh_token"))
	default:
		writeJSON(w, 400, map[string]string{"error": "unsupported_grant_type"})
		return
	}
	access, refresh := "at-"+token(), "rt-"+token()
	s.access[access], s.refresh[refresh] = true, true
	w.Header().Set("DPoP-Nonce", s.nonce)
	writeJSON(w, 200, map[string]any{
		"access_token": access, "refresh_token": refresh, "token_type": "DPoP", "sub": DID,
		"scope": "atproto transition:generic", "expires_in": s.TokenTTL,
	})
}

func (s *Server) xrpc(w http.ResponseWriter, r *http.Request, nsid string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls[nsid]++
	if n := s.fail[nsid]; n > 0 {
		s.fail[nsid] = n - 1
		writeJSON(w, 502, map[string]string{"error": "UpstreamFailure", "message": "fake failure"})
		return
	}
	// Public reads need no session, as on a real PDS and AppView.
	if r.Header.Get("Authorization") == "" &&
		(nsid == "com.atproto.repo.getRecord" || nsid == "app.bsky.feed.getPosts") {
		s.publicRead(w, r, nsid)
		return
	}
	if !s.dpopOK(w, r, true) {
		return
	}
	if !s.access[strings.TrimPrefix(r.Header.Get("Authorization"), "DPoP ")] {
		w.Header().Set("WWW-Authenticate", `DPoP error="invalid_token"`)
		writeJSON(w, 401, map[string]string{"error": "InvalidToken", "message": "bad token"})
		return
	}
	switch nsid {
	case "com.atproto.repo.putRecord", "com.atproto.repo.createRecord":
		var in struct {
			Repo, Collection, Rkey string
			Record                 json.RawMessage
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		if in.Repo != DID {
			writeJSON(w, 400, map[string]string{"error": "InvalidRequest", "message": "wrong repo"})
			return
		}
		if in.Rkey == "" {
			in.Rkey = fmt.Sprintf("auto%d", len(s.records)+1)
		}
		uri := "at://" + DID + "/" + in.Collection + "/" + in.Rkey
		sum := sha256.Sum256(in.Record)
		cid := "bafy" + hex.EncodeToString(sum[:8])
		s.records[uri] = record{cid: cid, value: in.Record}
		writeJSON(w, 200, map[string]string{"uri": uri, "cid": cid})
	case "com.atproto.repo.getRecord":
		q := r.URL.Query()
		uri := "at://" + q.Get("repo") + "/" + q.Get("collection") + "/" + q.Get("rkey")
		rec, ok := s.records[uri]
		if !ok {
			writeJSON(w, 400, map[string]string{"error": "RecordNotFound", "message": "not found"})
			return
		}
		writeJSON(w, 200, map[string]any{"uri": uri, "cid": rec.cid, "value": rec.value})
	case "com.atproto.repo.deleteRecord":
		var in struct{ Repo, Collection, Rkey string }
		_ = json.NewDecoder(r.Body).Decode(&in)
		delete(s.records, "at://"+in.Repo+"/"+in.Collection+"/"+in.Rkey)
		writeJSON(w, 200, map[string]any{})
	case "com.atproto.repo.uploadBlob":
		data, _ := io.ReadAll(r.Body)
		sum := sha256.Sum256(data)
		ref := "bafkrei" + hex.EncodeToString(sum[:10])
		s.blobs[ref] = bytes.Clone(data)
		writeJSON(w, 200, map[string]any{"blob": map[string]any{
			"$type": "blob", "ref": map[string]string{"$link": ref}, "mimeType": r.Header.Get("Content-Type"), "size": len(data),
		}})
	default:
		writeJSON(w, 400, map[string]string{"error": "MethodNotImplemented", "message": nsid})
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func base64URL(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func decodeSegment(seg string) map[string]any {
	b, err := base64.RawURLEncoding.DecodeString(seg)
	if err != nil {
		return nil
	}
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	return m
}

// publicRead answers the unauthenticated reads: a record, or posts by URI (the AppView's getPosts,
// built from the stored app.bsky.feed.post records).
func (s *Server) publicRead(w http.ResponseWriter, r *http.Request, nsid string) {
	q := r.URL.Query()
	if nsid == "com.atproto.repo.getRecord" {
		uri := "at://" + q.Get("repo") + "/" + q.Get("collection") + "/" + q.Get("rkey")
		rec, ok := s.records[uri]
		if !ok {
			writeJSON(w, 400, map[string]string{"error": "RecordNotFound", "message": "not found"})
			return
		}
		writeJSON(w, 200, map[string]any{"uri": uri, "cid": rec.cid, "value": rec.value})
		return
	}
	posts := []map[string]any{}
	for _, uri := range q["uris"] {
		if rec, ok := s.records[uri]; ok {
			posts = append(posts, map[string]any{"uri": uri, "cid": rec.cid, "record": rec.value})
		}
	}
	writeJSON(w, 200, map[string]any{"posts": posts})
}
