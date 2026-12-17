package bridge

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Omasiv/app/core/wire"
)

// configEndpoint answers the configuration query only with the right token, as a Micropub endpoint does, and posts
// with it. It is the pasted-token sign-in's fake (ADR 0058 in pressroom).
func configEndpoint(t *testing.T) *httptest.Server {
	t.Helper()
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+mpToken {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodGet && r.URL.Query().Get("q") == "config" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprint(w, `{"media-endpoint":"https://example.com/media"}`)
			return
		}
		w.Header().Set("Location", "https://example.com/notes/1")
		w.WriteHeader(http.StatusCreated)
	}))
	t.Cleanup(ts.Close)
	prev := newMicropubHTTP
	newMicropubHTTP = func() *http.Client { return ts.Client() }
	t.Cleanup(func() { newMicropubHTTP = prev })
	return ts
}

func TestMicropubSignInKeepsAWorkingTokensEndpointAndLabel(t *testing.T) {
	ts := configEndpoint(t)
	var in wire.MicropubSignedIn
	mustValue(t, MicropubSignIn(ts.URL, mpToken), &in)
	if in.Endpoint != ts.URL || in.Label == "" {
		t.Fatalf("signed in = %+v", in)
	}
}

func TestMicropubSignInRefusesAWrongToken(t *testing.T) {
	ts := configEndpoint(t)
	r := MicropubSignIn(ts.URL, "not-the-token")
	if r.Code != "signedOut" {
		t.Fatalf("code = %q (%s), want signedOut", r.Code, r.Message)
	}
}

func TestMicropubSignInNeedsAnHTTPSEndpointAndAToken(t *testing.T) {
	ts := configEndpoint(t)
	for _, c := range []struct{ name, endpoint, token string }{
		{"plain http", "http://example.com/micropub", mpToken},
		{"not an address", "micropub", mpToken},
		{"no host", "https:///micropub", mpToken},
		{"empty token", ts.URL, "  "},
	} {
		if r := MicropubSignIn(c.endpoint, c.token); r.Code != "invalid" {
			t.Errorf("%s: code = %q (%s), want invalid", c.name, r.Code, r.Message)
		}
	}
}

func TestMicropubSignInTokenPostsToTheSameEndpoint(t *testing.T) {
	ts := configEndpoint(t)
	var in wire.MicropubSignedIn
	mustValue(t, MicropubSignIn(ts.URL, mpToken), &in)
	// The token the sign-in checked is the one a post uses: the endpoint then accepts a post made with it.
	dir := mpSite(t, in.Endpoint)
	r := MicropubPost(dir, "main", "omasiv", "", "", in.Endpoint, mpToken, "posts", helloPath, "Hello", true, "", writeName, writeEmail)
	if r.Code != "" {
		t.Fatalf("post with the signed-in token: %s %s", r.Code, r.Message)
	}
}
