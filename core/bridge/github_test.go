package bridge

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Omasiv/app/core/wire"
)

// fakeGitHubBridge points the bridge's GitHub calls at a test server that signs in one user.
func fakeGitHubBridge(t *testing.T) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/login/device/code":
			_, _ = w.Write([]byte(`{"device_code":"dev-1","user_code":"ABCD-EFGH","verification_uri":"https://github.com/login/device","expires_in":900,"interval":5}`))
		case "/login/oauth/access_token":
			switch {
			case r.FormValue("device_code") == "dev-1":
				_, _ = w.Write([]byte(`{"access_token":"good","refresh_token":"r1","expires_in":28800,"refresh_token_expires_in":15897600}`))
			case r.FormValue("device_code") == "wait":
				_, _ = w.Write([]byte(`{"error":"authorization_pending"}`))
			case r.FormValue("refresh_token") == "r1":
				_, _ = w.Write([]byte(`{"access_token":"good2","refresh_token":"r2","expires_in":28800}`))
			default:
				_, _ = w.Write([]byte(`{"error":"bad_refresh_token"}`))
			}
		case "/user":
			_, _ = w.Write([]byte(`{"id":7,"login":"alice"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	oldBase, oldAPI, oldHC := githubBase, githubAPI, newGitHubHTTP
	githubBase, githubAPI = srv.URL, srv.URL
	newGitHubHTTP = func() *http.Client { return srv.Client() }
	t.Cleanup(func() { githubBase, githubAPI, newGitHubHTTP = oldBase, oldAPI, oldHC })
}

func TestGitHubSignInStartPollAndRefresh(t *testing.T) {
	fakeGitHubBridge(t)

	var d wire.GitHubDevice
	if r := GitHubStartSignIn("app-id"); r.Code != "" {
		t.Fatalf("start: %s (%s)", r.Code, r.Message)
	} else if err := json.Unmarshal([]byte(r.Value), &d); err != nil || d.DeviceCode != "dev-1" || d.UserCode != "ABCD-EFGH" || d.Interval != 5 {
		t.Fatalf("start value = %s", r.Value)
	}

	var p wire.GitHubPoll
	if r := GitHubPollSignIn("app-id", "wait"); r.Code != "" {
		t.Fatalf("poll: %s (%s)", r.Code, r.Message)
	} else if err := json.Unmarshal([]byte(r.Value), &p); err != nil || p.Status != "pending" || p.Access != "" {
		t.Fatalf("pending value = %s", r.Value)
	}

	if r := GitHubPollSignIn("app-id", d.DeviceCode); r.Code != "" {
		t.Fatalf("poll: %s (%s)", r.Code, r.Message)
	} else if err := json.Unmarshal([]byte(r.Value), &p); err != nil || p.Status != "signedIn" || p.Access != "good" ||
		p.Refresh != "r1" || p.ExpiresIn != 28800 || p.RefreshExpiresIn != 15897600 || p.Login != "alice" || p.UserID != 7 {
		t.Fatalf("poll value = %s", r.Value)
	}

	var rf wire.GitHubPoll
	if r := GitHubRefreshSignIn("app-id", "r1"); r.Code != "" {
		t.Fatalf("refresh: %s (%s)", r.Code, r.Message)
	} else if err := json.Unmarshal([]byte(r.Value), &rf); err != nil || rf.Access != "good2" || rf.Refresh != "r2" {
		t.Fatalf("refresh value = %s", r.Value)
	}
}

func TestGitHubRefreshOfAUsedTokenIsAuth(t *testing.T) {
	fakeGitHubBridge(t)
	if r := GitHubRefreshSignIn("app-id", "used"); r.Code != "auth" {
		t.Fatalf("code = %q (%s), want auth", r.Code, r.Message)
	}
}

func TestGitHubSignInWithoutClientIDIsInvalid(t *testing.T) {
	fakeGitHubBridge(t)
	if r := GitHubStartSignIn(""); r.Code != "invalid" {
		t.Fatalf("code = %q (%s), want invalid", r.Code, r.Message)
	}
}
