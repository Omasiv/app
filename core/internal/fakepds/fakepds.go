// Package fakepds is an in-process atproto PDS and OAuth authorization server for tests (ADR 0012).
// It is one account on one PDS, which is also its authorization server. Hosts are served through
// Transport, so the https URLs the validators require hold and nothing touches the network.
package fakepds

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
)

// The one test account.
const (
	Handle   = "alice.example.com"
	DID      = "did:plc:alicetestuserabcdefghijk"
	PDS      = "https://pds.example.com"
	Issuer   = PDS
	Redirect = "http://127.0.0.1:50000/callback"
)

// Server is the fake. Safe for concurrent use.
type Server struct {
	// Timeline is the JSON that app.bsky.feed.getTimeline answers with. "" refuses it, as for a sign-in without the permission.
	Timeline string

	// Threads is the JSON that app.bsky.feed.getPostThread answers with, by the post's address. One that is not here is not found.
	Threads map[string]string
	// Scope is what a sign-in is granted.
	Scope string

	mu sync.Mutex

	nonce      string
	expired    bool // the next XRPC call is refused as ExpiredToken once the token is marked so
	access     map[string]bool
	refreshTok map[string]bool
	pars       map[string]par // request_uri -> the authorization request and its DPoP key
	codes      map[string]par
	records    map[string]json.RawMessage
	blobs      int
	nextTok    int
	// proofs counts DPoP proofs the fake verified, so tests can see the client signed them.
	proofs int
}

type par struct {
	form url.Values
	jwk  map[string]string
}

// New returns a fake with the nonce "nonce-1" and no records.
func New() *Server {
	return &Server{
		Scope: "atproto", nonce: "nonce-1", access: map[string]bool{}, refreshTok: map[string]bool{},
		pars: map[string]par{}, codes: map[string]par{}, records: map[string]json.RawMessage{},
	}
}

// Transport serves every host from the fake.
func (f *Server) Transport() http.RoundTripper { return handlerTransport{f} }

// LookupTXT answers the _atproto record of the test handle, for handle resolution.
func (f *Server) LookupTXT(_ context.Context, name string) ([]string, error) {
	if name == "_atproto."+Handle {
		return []string{"did=" + DID}, nil
	}
	return nil, fmt.Errorf("no record for %s", name)
}

// Proofs is how many DPoP proofs the fake has verified.
func (f *Server) Proofs() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.proofs
}

// Records is how many records the fake holds, across collections.
func (f *Server) Records() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.records)
}

// Record is the record at uri, or nil.
func (f *Server) Record(uri string) json.RawMessage {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.records[uri]
}

// DropRecords removes every record.
func (f *Server) DropRecords() {
	f.mu.Lock()
	defer f.mu.Unlock()
	clear(f.records)
}

// RotateNonce makes the server ask for a new DPoP nonce: the next call with the old one is refused.
func (f *Server) RotateNonce(n string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nonce = n
}

// ExpireToken makes the next resource call fail as an expired token.
func (f *Server) ExpireToken() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.expired = true
}

// RevokeRefresh forgets every refresh token, so a refresh is refused.
func (f *Server) RevokeRefresh() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refreshTok = map[string]bool{}
}

// Approve plays the browser for an authorize URL: it returns the code, state and issuer the redirect carries.
func (f *Server) Approve(authURL string) (code, state, issuer string, err error) {
	u, err := url.Parse(authURL)
	if err != nil {
		return "", "", "", err
	}
	rec := httptest.NewRecorder()
	f.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, u.String(), nil))
	loc, err := url.Parse(rec.Header().Get("Location"))
	if err != nil {
		return "", "", "", fmt.Errorf("no redirect from the authorize page: %w", err)
	}
	q := loc.Query()
	return q.Get("code"), q.Get("state"), q.Get("iss"), nil
}

type handlerTransport struct{ f *Server }

func (h handlerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	h.f.ServeHTTP(rec, r)
	return rec.Result(), nil
}

// ServeHTTP answers the PDS, authorization server and DNS-free hosts of the fake.
func (f *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	writeJSON := func(status int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}
	switch {
	case r.URL.Host == "plc.directory" && r.URL.Path == "/"+DID:
		writeJSON(200, map[string]any{
			"id": DID, "alsoKnownAs": []string{"at://" + Handle},
			"service": []map[string]string{{"id": "#atproto_pds", "type": "AtprotoPersonalDataServer", "serviceEndpoint": PDS}},
		})
	case r.URL.Path == "/.well-known/oauth-protected-resource":
		writeJSON(200, map[string]any{"authorization_servers": []string{Issuer}})
	case r.URL.Path == "/.well-known/oauth-authorization-server":
		writeJSON(200, map[string]any{
			"issuer": Issuer, "authorization_endpoint": PDS + "/oauth/authorize",
			"token_endpoint": PDS + "/oauth/token", "pushed_authorization_request_endpoint": PDS + "/oauth/par",
			"code_challenge_methods_supported": []string{"S256"}, "dpop_signing_alg_values_supported": []string{"ES256"},
		})
	case r.URL.Path == "/oauth/par":
		f.handlePAR(w, r, writeJSON)
	case r.URL.Path == "/oauth/authorize":
		f.handleAuthorize(w, r)
	case r.URL.Path == "/oauth/token":
		f.handleToken(w, r, writeJSON)
	case strings.HasPrefix(r.URL.Path, "/xrpc/"):
		f.handleXRPC(w, r, writeJSON)
	default:
		writeJSON(404, map[string]string{"error": "NotFound"})
	}
}

// verifyProof checks a DPoP proof: its signature under the JWK it carries, the method, the URL, the
// nonce and, when given, the access-token hash. It returns the JWK so a caller can compare keys.
func (f *Server) verifyProof(r *http.Request, nonce, ath string) (map[string]string, bool) {
	parts := strings.Split(r.Header.Get("DPoP"), ".")
	if len(parts) != 3 {
		return nil, false
	}
	var hdr struct {
		JWK map[string]string `json:"jwk"`
	}
	var claims struct {
		HTM, HTU, Nonce, Ath string
	}
	hb, _ := base64.RawURLEncoding.DecodeString(parts[0])
	cb, _ := base64.RawURLEncoding.DecodeString(parts[1])
	sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
	if json.Unmarshal(hb, &hdr) != nil || json.Unmarshal(cb, &claims) != nil || len(sig) != 64 {
		return nil, false
	}
	x, _ := base64.RawURLEncoding.DecodeString(hdr.JWK["x"])
	y, _ := base64.RawURLEncoding.DecodeString(hdr.JWK["y"])
	pub := &ecdsa.PublicKey{Curve: elliptic.P256(), X: new(big.Int).SetBytes(x), Y: new(big.Int).SetBytes(y)}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if !ecdsa.Verify(pub, digest[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
		return nil, false
	}
	target := "https://" + r.URL.Host + r.URL.Path
	if claims.HTM != r.Method || claims.HTU != target || claims.Nonce != nonce {
		return nil, false
	}
	if ath != "" {
		sum := sha256.Sum256([]byte(ath))
		if claims.Ath != base64.RawURLEncoding.EncodeToString(sum[:]) {
			return nil, false
		}
	}
	f.proofs++
	return hdr.JWK, true
}

func (f *Server) handlePAR(w http.ResponseWriter, r *http.Request, writeJSON func(int, any)) {
	_ = r.ParseForm()
	jwk, ok := f.verifyProof(r, f.nonce, "")
	if !ok {
		w.Header().Set("DPoP-Nonce", f.nonce)
		writeJSON(400, map[string]string{"error": "use_dpop_nonce"})
		return
	}
	uri := fmt.Sprintf("urn:ietf:params:oauth:request_uri:%d", len(f.pars)+1)
	f.pars[uri] = par{form: r.PostForm, jwk: jwk}
	w.Header().Set("DPoP-Nonce", f.nonce)
	writeJSON(201, map[string]any{"request_uri": uri, "expires_in": 90})
}

func (f *Server) handleAuthorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	p, ok := f.pars[q.Get("request_uri")]
	if !ok || q.Get("client_id") != p.form.Get("client_id") {
		http.Error(w, "no such request", http.StatusBadRequest)
		return
	}
	code := fmt.Sprintf("code-%d", len(f.codes)+1)
	f.codes[code] = p
	loc, _ := url.Parse(p.form.Get("redirect_uri"))
	lq := loc.Query()
	lq.Set("code", code)
	lq.Set("state", p.form.Get("state"))
	lq.Set("iss", Issuer)
	loc.RawQuery = lq.Encode()
	http.Redirect(w, r, loc.String(), http.StatusFound)
}

func (f *Server) handleToken(w http.ResponseWriter, r *http.Request, writeJSON func(int, any)) {
	_ = r.ParseForm()
	grant := r.PostForm.Get("grant_type")
	var key map[string]string
	var sub string
	switch grant {
	case "authorization_code":
		p, ok := f.codes[r.PostForm.Get("code")]
		if !ok {
			writeJSON(400, map[string]string{"error": "invalid_grant"})
			return
		}
		sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
		if base64.RawURLEncoding.EncodeToString(sum[:]) != p.form.Get("code_challenge") ||
			r.PostForm.Get("redirect_uri") != p.form.Get("redirect_uri") {
			writeJSON(400, map[string]string{"error": "invalid_grant"})
			return
		}
		key, sub = p.jwk, DID
	case "refresh_token":
		if !f.refreshTok[r.PostForm.Get("refresh_token")] {
			writeJSON(400, map[string]string{"error": "invalid_grant"})
			return
		}
		key, sub = nil, DID
	default:
		writeJSON(400, map[string]string{"error": "unsupported_grant_type"})
		return
	}
	jwk, ok := f.verifyProof(r, f.nonce, "")
	if !ok {
		w.Header().Set("DPoP-Nonce", f.nonce)
		writeJSON(400, map[string]string{"error": "use_dpop_nonce"})
		return
	}
	if key != nil && jwk["x"] != key["x"] {
		writeJSON(400, map[string]string{"error": "invalid_dpop_proof"})
		return
	}
	f.nextTok++
	tok := fmt.Sprintf("access-%d", f.nextTok)
	ref := fmt.Sprintf("refresh-%d", f.nextTok)
	f.access[tok], f.refreshTok[ref] = true, true
	w.Header().Set("DPoP-Nonce", f.nonce)
	writeJSON(200, map[string]any{
		"access_token": tok, "refresh_token": ref, "token_type": "DPoP", "scope": f.Scope,
		"sub": sub, "expires_in": 3600,
	})
}

func (f *Server) handleXRPC(w http.ResponseWriter, r *http.Request, writeJSON func(int, any)) {
	auth := r.Header.Get("Authorization")
	tok, _ := strings.CutPrefix(auth, "DPoP ")
	refuse := func(code string) {
		w.Header().Set("DPoP-Nonce", f.nonce)
		w.Header().Set("WWW-Authenticate", `DPoP error="invalid_token"`)
		writeJSON(401, map[string]string{"error": code})
	}
	if _, ok := f.verifyProof(r, f.nonce, tok); !ok {
		w.Header().Set("DPoP-Nonce", f.nonce)
		w.Header().Set("WWW-Authenticate", `DPoP error="use_dpop_nonce"`)
		writeJSON(401, map[string]string{"error": "use_dpop_nonce"})
		return
	}
	if !f.access[tok] {
		refuse("InvalidToken")
		return
	}
	if f.expired {
		f.expired = false
		delete(f.access, tok)
		refuse("ExpiredToken")
		return
	}
	nsid := strings.TrimPrefix(r.URL.Path, "/xrpc/")
	switch nsid {
	case "com.atproto.repo.putRecord", "com.atproto.repo.createRecord":
		var body struct {
			Collection string          `json:"collection"`
			RKey       string          `json:"rkey"`
			Record     json.RawMessage `json:"record"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		rkey := body.RKey
		// A real PDS holds a post's key to the lexicon, which says it is a TID.
		if rkey != "" && body.Collection == "app.bsky.feed.post" && !tid.MatchString(rkey) {
			w.Header().Set("DPoP-Nonce", f.nonce)
			writeJSON(400, map[string]string{"error": "InvalidRequest", "message": "Invalid record key for app.bsky.feed.post"})
			return
		}
		if rkey == "" {
			rkey = fmt.Sprintf("tid%d", len(f.records)+1)
		}
		uri := recordURI(DID, body.Collection, rkey)
		f.records[uri] = body.Record
		w.Header().Set("DPoP-Nonce", f.nonce)
		writeJSON(200, map[string]string{"uri": uri, "cid": "bafy" + rkey})
	case "app.bsky.feed.getTimeline":
		if f.Timeline == "" {
			writeJSON(403, map[string]string{"error": "ScopeMissingError"})
			return
		}
		w.Header().Set("DPoP-Nonce", f.nonce)
		writeJSON(200, json.RawMessage(f.Timeline))
	case "app.bsky.feed.getPostThread":
		w.Header().Set("DPoP-Nonce", f.nonce)
		thread, ok := f.Threads[r.URL.Query().Get("uri")]
		if !ok {
			writeJSON(400, map[string]string{"error": "NotFound"})
			return
		}
		writeJSON(200, json.RawMessage(thread))
	case "com.atproto.repo.getRecord":
		uri := recordURI(r.URL.Query().Get("repo"), r.URL.Query().Get("collection"), r.URL.Query().Get("rkey"))
		v, ok := f.records[uri]
		if !ok {
			writeJSON(400, map[string]string{"error": "RecordNotFound"})
			return
		}
		w.Header().Set("DPoP-Nonce", f.nonce)
		writeJSON(200, map[string]any{"uri": uri, "cid": "bafy", "value": v})
	case "com.atproto.repo.deleteRecord":
		var body struct {
			Collection string `json:"collection"`
			RKey       string `json:"rkey"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		delete(f.records, recordURI(DID, body.Collection, body.RKey))
		w.Header().Set("DPoP-Nonce", f.nonce)
		writeJSON(200, map[string]any{})
	case "com.atproto.repo.uploadBlob":
		data, _ := io.ReadAll(r.Body)
		f.blobs++
		w.Header().Set("DPoP-Nonce", f.nonce)
		writeJSON(200, map[string]any{"blob": map[string]any{
			"$type": "blob", "ref": map[string]string{"$link": fmt.Sprintf("bafkblob%d", f.blobs)},
			"mimeType": r.Header.Get("Content-Type"), "size": len(data),
		}})
	default:
		writeJSON(404, map[string]string{"error": "MethodNotImplemented"})
	}
}

// tid is the syntax of a TID, from atproto's specification.
var tid = regexp.MustCompile(`^[234567abcdefghij][234567abcdefghijklmnopqrstuvwxyz]{12}$`)

// recordURI is at://<did>/<collection>/<rkey>, as the atproto package builds it. The fake keeps its own
// copy because the atproto package's tests import this one.
func recordURI(did, collection, rkey string) string {
	return "at://" + did + "/" + collection + "/" + rkey
}
