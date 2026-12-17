package fediverse

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// authorize plays the browser: it follows the authorize URL and returns the code the server sent back.
func authorize(t *testing.T, hc *http.Client, authURL string) (code, state string) {
	t.Helper()
	c := *hc
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := c.Get(authURL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	loc, err := url.Parse(resp.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	return loc.Query().Get("code"), loc.Query().Get("state")
}

func TestSignInWithPKCE(t *testing.T) {
	_, srv := newFakeMasto(t)
	ctx := context.Background()
	hc := srv.Client()
	redirect := "http://127.0.0.1:50000/callback"
	app, err := RegisterApp(ctx, hc, srv.URL, redirect)
	if err != nil || app.ClientID == "" {
		t.Fatalf("RegisterApp = %+v, %v", app, err)
	}
	pkce, err := NewPKCE()
	if err != nil {
		t.Fatal(err)
	}
	state, _ := NewState()
	code, gotState := authorize(t, hc, AuthorizeURL(srv.URL, app, redirect, state, pkce))
	if gotState != state {
		t.Fatalf("state = %q, want %q", gotState, state)
	}
	s, err := Exchange(ctx, hc, srv.URL, app, redirect, pkce.Verifier, code)
	if err != nil || s.AccessToken != testToken || s.Instance != srv.URL {
		t.Fatalf("Exchange = %+v, %v", s, err)
	}
}

func TestExchangeRejectsTheWrongVerifier(t *testing.T) {
	_, srv := newFakeMasto(t)
	ctx := context.Background()
	hc := srv.Client()
	redirect := "http://127.0.0.1:50000/callback"
	app, _ := RegisterApp(ctx, hc, srv.URL, redirect)
	pkce, _ := NewPKCE()
	code, _ := authorize(t, hc, AuthorizeURL(srv.URL, app, redirect, "s", pkce))
	if _, err := Exchange(ctx, hc, srv.URL, app, redirect, "not-the-verifier", code); err == nil {
		t.Fatal("exchange with the wrong verifier succeeded")
	}
}

func TestRefusedLoopbackFallsBackToOutOfBand(t *testing.T) {
	f, srv := newFakeMasto(t)
	f.refuseLoopbk = true
	ctx := context.Background()
	hc := srv.Client()
	_, err := RegisterApp(ctx, hc, srv.URL, "http://127.0.0.1:50000/callback")
	if !errors.Is(err, ErrRedirectRefused) {
		t.Fatalf("loopback register = %v, want ErrRedirectRefused", err)
	}
	app, err := RegisterApp(ctx, hc, srv.URL, OutOfBand)
	if err != nil || app.ClientID == "" {
		t.Fatalf("out-of-band register = %+v, %v", app, err)
	}
}

func TestAuthorizeURLCarriesPKCEAndScopes(t *testing.T) {
	u := AuthorizeURL("https://masto.example", App{ClientID: "c"}, OutOfBand, "st", PKCE{Challenge: "ch"})
	for _, want := range []string{"code_challenge=ch", "code_challenge_method=S256", "client_id=c", "state=st", "write%3Amedia"} {
		if !strings.Contains(u, want) {
			t.Fatalf("authorize URL %s lacks %s", u, want)
		}
	}
}
