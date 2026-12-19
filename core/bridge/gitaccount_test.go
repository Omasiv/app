package bridge

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/wire"
)

// fakeAccountHosts points both hosts' account calls at a test server that answers with one status and body, and returns
// the number of requests it has had.
func fakeAccountHosts(t *testing.T, status int, body string) *int {
	t.Helper()
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n++
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	oldAPI, oldGH, oldBase, oldGL := githubAPI, newGitHubHTTP, gitlabBase, newGitLabHTTP
	githubAPI, gitlabBase = srv.URL, srv.URL
	client := func() *http.Client { return srv.Client() }
	newGitHubHTTP, newGitLabHTTP = client, client
	t.Cleanup(func() { githubAPI, newGitHubHTTP, gitlabBase, newGitLabHTTP = oldAPI, oldGH, oldBase, oldGL })
	return &n
}

// accountCalls are the two hosts' calls. They give the same answers.
var accountCalls = map[string]func(string) *Reply{"GitHub": GitHubAccount, "GitLab": GitLabAccount}

func TestAnAccountIsItsUserAndPicture(t *testing.T) {
	for name, call := range accountCalls {
		for picture, want := range map[string]string{
			"https://example.com/a.png": "https://example.com/a.png",
			"http://example.com/a.png":  "",
			"":                          "",
		} {
			fakeAccountHosts(t, http.StatusOK, `{"id":7,"login":"alice","username":"alice","avatar_url":"`+picture+`"}`)
			r := call("good")
			var a wire.GitAccount
			if r.Code != "" || json.Unmarshal([]byte(r.Value), &a) != nil || a.Username != "alice" || a.Avatar != want {
				t.Errorf("%s with picture %q = %s %s, want alice and %q", name, picture, r.Code, r.Value, want)
			}
		}
	}
}

func TestOnlyARefusedTokenIsAuth(t *testing.T) {
	for name, call := range accountCalls {
		for status, auth := range map[int]bool{
			http.StatusUnauthorized: true,
			// A host that limits requests answers 403 or 429: the sign-in still works.
			http.StatusForbidden:       false,
			http.StatusTooManyRequests: false,
			http.StatusBadGateway:      false,
		} {
			fakeAccountHosts(t, status, `{}`)
			r := call("secret-token")
			if r.Code == "" || (r.Code == "auth") != auth {
				t.Errorf("%s answering %d = %q, want auth %v", name, status, r.Code, auth)
			}
			if strings.Contains(r.Message, "secret-token") {
				t.Errorf("%s: the message holds the token", name)
			}
		}
	}
}

func TestAnAccountNeedsAToken(t *testing.T) {
	for name, call := range accountCalls {
		n := fakeAccountHosts(t, http.StatusOK, `{}`)
		if r := call(""); r.Code != "invalid" || *n != 0 {
			t.Errorf("%s with no token = %q after %d requests, want invalid and none", name, r.Code, *n)
		}
	}
}
