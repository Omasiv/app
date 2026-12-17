package fediverse

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeMasto is an in-process Mastodon-API server (ADR 0012: no network in unit tests). It keeps the
// state the provider relies on: the token, idempotency keys, uploaded media, and sign-in codes.
type fakeMasto struct {
	t            *testing.T
	mu           sync.Mutex
	token        string
	refuseLoopbk bool
	apps         int
	codes        map[string]codeGrant
	posts        map[string]string // idempotency key -> post ID
	media        map[string]int    // media ID -> GETs seen while processing
	nextID       int
	lastPostBody map[string]any
	lastPostHdrs http.Header
	repliesByID  map[string]bool
}

type codeGrant struct{ challenge, redirect string }

const testToken = "token-alice"

func newFakeMasto(t *testing.T) (*fakeMasto, *httptest.Server) {
	t.Helper()
	f := &fakeMasto{
		t: t, token: testToken,
		codes: map[string]codeGrant{}, posts: map[string]string{},
		media: map[string]int{}, repliesByID: map[string]bool{"42": true},
	}
	srv := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(srv.Close)
	return f, srv
}

func (f *fakeMasto) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	writeJSON := func(status int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}
	authed := r.Header.Get("Authorization") == "Bearer "+f.token
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/api/v2/instance":
		writeJSON(200, map[string]any{"configuration": map[string]any{"statuses": map[string]any{
			"max_characters": 500, "characters_reserved_per_url": 23,
		}}})
	case r.URL.Path == "/api/v1/accounts/verify_credentials":
		if !authed {
			writeJSON(401, map[string]string{"error": "The access token is invalid"})
			return
		}
		writeJSON(200, map[string]any{"id": "1001", "acct": "alice", "display_name": "Alice", "avatar": "https://a/x.png"})
	case r.Method == http.MethodPost && r.URL.Path == "/api/v1/apps":
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		if f.refuseLoopbk && strings.HasPrefix(body["redirect_uris"], "http://127.0.0.1") {
			writeJSON(422, map[string]string{"error": "redirect_uri is not a valid URI"})
			return
		}
		f.apps++
		writeJSON(200, map[string]any{"client_id": fmt.Sprintf("client-%d", f.apps), "client_secret": "app-secret"})
	case r.Method == http.MethodGet && r.URL.Path == "/oauth/authorize":
		q := r.URL.Query()
		code := fmt.Sprintf("code-%d", len(f.codes)+1)
		f.codes[code] = codeGrant{challenge: q.Get("code_challenge"), redirect: q.Get("redirect_uri")}
		http.Redirect(w, r, q.Get("redirect_uri")+"?code="+code+"&state="+q.Get("state"), http.StatusFound)
	case r.Method == http.MethodPost && r.URL.Path == "/oauth/token":
		_ = r.ParseForm()
		g, ok := f.codes[r.PostForm.Get("code")]
		sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
		if !ok || g.redirect != r.PostForm.Get("redirect_uri") ||
			base64.RawURLEncoding.EncodeToString(sum[:]) != g.challenge {
			writeJSON(400, map[string]string{"error": "invalid_grant"})
			return
		}
		writeJSON(200, map[string]string{"access_token": f.token})
	case r.Method == http.MethodPost && r.URL.Path == "/api/v2/media":
		if !authed {
			writeJSON(401, map[string]string{"error": "invalid"})
			return
		}
		if _, _, err := r.FormFile("file"); err != nil {
			writeJSON(422, map[string]string{"error": "no file"})
			return
		}
		f.nextID++
		id := fmt.Sprintf("m%d", f.nextID)
		f.media[id] = 0
		writeJSON(202, map[string]any{"id": id, "url": nil})
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/v1/media/"):
		id := strings.TrimPrefix(r.URL.Path, "/api/v1/media/")
		f.media[id]++
		if f.media[id] < 2 {
			writeJSON(202, map[string]any{"id": id, "url": nil})
			return
		}
		writeJSON(200, map[string]any{"id": id, "url": "https://files/" + id})
	case r.Method == http.MethodPost && r.URL.Path == "/api/v1/statuses":
		if !authed {
			writeJSON(401, map[string]string{"error": "invalid"})
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.lastPostBody, f.lastPostHdrs = body, r.Header.Clone()
		if ids, ok := body["media_ids"].([]any); ok {
			for _, id := range ids {
				if _, known := f.media[id.(string)]; !known {
					writeJSON(422, map[string]string{"error": "unknown media"})
					return
				}
			}
		}
		key := r.Header.Get("Idempotency-Key")
		if id, seen := f.posts[key]; key != "" && seen {
			writeJSON(200, map[string]string{"id": id, "url": "https://masto.example/@alice/" + id})
			return
		}
		f.nextID++
		id := fmt.Sprintf("p%d", f.nextID)
		if key != "" {
			f.posts[key] = id
		}
		writeJSON(200, map[string]string{"id": id, "url": "https://masto.example/@alice/" + id})
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/v1/statuses/"):
		rest := strings.TrimPrefix(r.URL.Path, "/api/v1/statuses/")
		id, isContext := strings.CutSuffix(rest, "/context")
		if !f.repliesByID[id] {
			writeJSON(404, map[string]string{"error": "Record not found"})
			return
		}
		if isContext {
			writeJSON(200, map[string]any{"ancestors": []any{}, "descendants": []any{map[string]any{
				"id": "r1", "url": "https://other.example/@bob/r1", "content": "<p>Nice</p>",
				"created_at": "2026-12-17T10:00:00Z",
				"account":    map[string]any{"id": "2", "acct": "bob@other.example", "display_name": "Bob", "avatar": ""},
			}}})
			return
		}
		writeJSON(200, map[string]any{"id": id, "replies_count": 1, "favourites_count": 3, "reblogs_count": 2})
	default:
		_, _ = io.Copy(io.Discard, r.Body)
		writeJSON(404, map[string]string{"error": "no route"})
	}
}

func (f *fakeMasto) revoke() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.token = "revoked"
}
