package bridge

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Omasiv/app/core/wire"
)

// fakeGitLabBridge points the bridge's GitLab calls at a test server that signs in one user.
func fakeGitLabBridge(t *testing.T) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth/authorize_device":
			_, _ = w.Write([]byte(`{"device_code":"dev-1","user_code":"ABCD-EFGH","verification_uri":"https://gitlab.com/device","expires_in":600,"interval":5}`))
		case "/oauth/token":
			switch {
			case r.FormValue("device_code") == "dev-1":
				_, _ = w.Write([]byte(`{"access_token":"good","refresh_token":"r1","expires_in":7200}`))
			case r.FormValue("refresh_token") == "r1":
				_, _ = w.Write([]byte(`{"access_token":"good2","refresh_token":"r2","expires_in":7200}`))
			default:
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
			}
		case "/api/v4/user":
			_, _ = w.Write([]byte(`{"id":42,"username":"alice"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	oldBase, oldHC := gitlabBase, newGitLabHTTP
	gitlabBase = srv.URL
	newGitLabHTTP = func() *http.Client { return srv.Client() }
	t.Cleanup(func() { gitlabBase, newGitLabHTTP = oldBase, oldHC })
}

func TestGitLabSignInStartPollAndRefresh(t *testing.T) {
	fakeGitLabBridge(t)

	var d wire.GitLabDevice
	if r := GitLabStartSignIn("app-id"); r.Code != "" {
		t.Fatalf("start: %s (%s)", r.Code, r.Message)
	} else if err := json.Unmarshal([]byte(r.Value), &d); err != nil || d.DeviceCode != "dev-1" || d.UserCode != "ABCD-EFGH" || d.Interval != 5 {
		t.Fatalf("start value = %s", r.Value)
	}

	var p wire.GitLabPoll
	if r := GitLabPollSignIn("app-id", d.DeviceCode); r.Code != "" {
		t.Fatalf("poll: %s (%s)", r.Code, r.Message)
	} else if err := json.Unmarshal([]byte(r.Value), &p); err != nil || p.Status != "signedIn" || p.Access != "good" ||
		p.Refresh != "r1" || p.Username != "alice" || p.UserID != 42 {
		t.Fatalf("poll value = %s", r.Value)
	}

	var rf wire.GitLabPoll
	if r := GitLabRefreshSignIn("app-id", "r1"); r.Code != "" {
		t.Fatalf("refresh: %s (%s)", r.Code, r.Message)
	} else if err := json.Unmarshal([]byte(r.Value), &rf); err != nil || rf.Access != "good2" || rf.Refresh != "r2" {
		t.Fatalf("refresh value = %s", r.Value)
	}
}

func TestGitLabRefreshOfAUsedTokenIsAuth(t *testing.T) {
	fakeGitLabBridge(t)
	if r := GitLabRefreshSignIn("app-id", "used"); r.Code != "auth" {
		t.Fatalf("refresh of a used token: code %q, want auth", r.Code)
	}
}

func TestGitLabSignInWithoutClientIDIsInvalid(t *testing.T) {
	if r := GitLabStartSignIn(""); r.Code != "invalid" {
		t.Fatalf("start with no client: code %q, want invalid", r.Code)
	}
}
