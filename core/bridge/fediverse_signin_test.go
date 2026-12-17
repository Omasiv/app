package bridge

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/Omasiv/app/core/wire"
)

const (
	signRedirect = "https://example.com/callback"
	signRefused  = "https://refuse.example/cb"
)

// signInServer is a Mastodon-style OAuth server. It registers the app "cid", refuses the redirect signRefused, and
// exchanges "good-code" for a token only when the verifier matches the challenge the authorize URL carried.
func signInServer(t *testing.T) (*httptest.Server, *string) {
	t.Helper()
	var challenge string
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/apps", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			RedirectURIs string `json:"redirect_uris"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.RedirectURIs == signRefused {
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		}
		_, _ = fmt.Fprint(w, `{"client_id":"cid","client_secret":"csec"}`)
	})
	mux.HandleFunc("/oauth/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
		if r.PostForm.Get("client_id") != "cid" || r.PostForm.Get("client_secret") != "csec" ||
			r.PostForm.Get("code") != "good-code" || base64.RawURLEncoding.EncodeToString(sum[:]) != challenge {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = fmt.Fprint(w, `{"access_token":"tok-abc"}`)
	})
	mux.HandleFunc("/api/v1/accounts/verify_credentials", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok-abc" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = fmt.Fprint(w, `{"id":"1","acct":"sid","display_name":"Sid","avatar":""}`)
	})
	ts := httptest.NewTLSServer(mux)
	t.Cleanup(ts.Close)
	prev := newFediverseHTTP
	newFediverseHTTP = func() *http.Client {
		c := ts.Client()
		c.Timeout = 10 * time.Second
		return c
	}
	t.Cleanup(func() { newFediverseHTTP = prev })
	return ts, &challenge
}

// beginSign starts a sign-in on ts and tells the server the challenge the authorize URL carries.
func beginSign(t *testing.T, ts *httptest.Server, challenge *string) wire.FediverseSignInStart {
	t.Helper()
	var st wire.FediverseSignInStart
	mustValue(t, FediverseBeginSignIn(ts.URL, signRedirect), &st)
	u, err := url.Parse(st.AuthorizeURL)
	if err != nil {
		t.Fatal(err)
	}
	*challenge = u.Query().Get("code_challenge")
	return st
}

func TestSignInStartsWithAnAuthorizeURLForTheApp(t *testing.T) {
	ts, challenge := signInServer(t)
	st := beginSign(t, ts, challenge)
	u, err := url.Parse(st.AuthorizeURL)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if st.ClientID != "cid" || st.ClientSecret != "csec" || st.Instance != ts.URL || st.Verifier == "" || st.State == "" {
		t.Fatalf("start = %+v", st)
	}
	if q.Get("client_id") != "cid" || q.Get("state") != st.State || q.Get("redirect_uri") != signRedirect ||
		q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" {
		t.Fatalf("authorize URL = %s", st.AuthorizeURL)
	}
}

func TestSignInFinishesWithTheAccountsToken(t *testing.T) {
	ts, challenge := signInServer(t)
	st := beginSign(t, ts, challenge)
	var in wire.FediverseSignedIn
	mustValue(t, FediverseFinishSignIn(ts.URL, st.ClientID, st.ClientSecret, signRedirect, st.Verifier, st.State, st.State, "good-code"), &in)
	if in.AccessToken != "tok-abc" || in.Acct != "sid" || in.Instance != ts.URL || in.DisplayName != "Sid" {
		t.Fatalf("signed in = %+v", in)
	}
}

func TestSignInRefusesAReturnedStateThatDiffers(t *testing.T) {
	ts, challenge := signInServer(t)
	st := beginSign(t, ts, challenge)
	r := FediverseFinishSignIn(ts.URL, st.ClientID, st.ClientSecret, signRedirect, st.Verifier, st.State, "someone-else", "good-code")
	if r.Code != "invalid" {
		t.Fatalf("code = %q (%s), want invalid", r.Code, r.Message)
	}
}

func TestSignInOutOfBandNeedsNoReturnedState(t *testing.T) {
	ts, challenge := signInServer(t)
	st := beginSign(t, ts, challenge)
	var in wire.FediverseSignedIn
	mustValue(t, FediverseFinishSignIn(ts.URL, st.ClientID, st.ClientSecret, signRedirect, st.Verifier, st.State, "", "good-code"), &in)
	if in.AccessToken != "tok-abc" {
		t.Fatalf("signed in = %+v", in)
	}
}

func TestSignInWithAWrongVerifierOrCodeFails(t *testing.T) {
	ts, challenge := signInServer(t)
	st := beginSign(t, ts, challenge)
	if r := FediverseFinishSignIn(ts.URL, st.ClientID, st.ClientSecret, signRedirect, "not-the-verifier", st.State, st.State, "good-code"); r.Code == "" {
		t.Fatal("a wrong verifier signed in")
	}
	if r := FediverseFinishSignIn(ts.URL, st.ClientID, st.ClientSecret, signRedirect, st.Verifier, st.State, st.State, "bad-code"); r.Code == "" {
		t.Fatal("a wrong code signed in")
	}
}

func TestSignInRedirectRefusedAsksForOutOfBand(t *testing.T) {
	ts, _ := signInServer(t)
	r := FediverseBeginSignIn(ts.URL, signRefused)
	if r.Code != wire.CodeRedirectRefused {
		t.Fatalf("code = %q (%s), want redirectRefused", r.Code, r.Message)
	}
}
