package gitlab

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/repo"
)

// fakeGitLab answers the device, token and user endpoints. answers maps a device_code or refresh_token value to the
// status and body the token endpoint gives.
func fakeGitLab(t *testing.T, tokenAnswers map[string]tokenAnswer) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth/authorize_device":
			if r.FormValue("client_id") != "app-id" || r.FormValue("scope") != Scopes {
				http.Error(w, "bad form", http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte(`{"device_code":"dev-1","user_code":"ABCD-EFGH","verification_uri":"https://gitlab.com/device","expires_in":600,"interval":5}`))
		case "/oauth/token":
			key := r.FormValue("device_code")
			if key == "" {
				key = r.FormValue("refresh_token")
			}
			a, ok := tokenAnswers[key]
			if !ok {
				http.Error(w, "unknown", http.StatusBadRequest)
				return
			}
			w.WriteHeader(a.status)
			_, _ = w.Write([]byte(a.body))
		case "/api/v4/user":
			if r.Header.Get("Authorization") != "Bearer good" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"id":42,"username":"alice"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

type tokenAnswer struct {
	status int
	body   string
}

func answer(status int, body string) tokenAnswer { return tokenAnswer{status, body} }

func TestStartDeviceSendsTheClientAndScopes(t *testing.T) {
	srv := fakeGitLab(t, nil)
	d, err := StartDevice(context.Background(), nil, srv.URL, "app-id")
	if err != nil || d.DeviceCode != "dev-1" || d.UserCode != "ABCD-EFGH" || d.Interval.Seconds() != 5 {
		t.Fatalf("StartDevice = %+v, %v", d, err)
	}
}

func TestPollDeviceReportsEachStatus(t *testing.T) {
	srv := fakeGitLab(t, map[string]tokenAnswer{
		"p":  answer(400, `{"error":"authorization_pending"}`),
		"s":  answer(400, `{"error":"slow_down"}`),
		"d":  answer(400, `{"error":"access_denied"}`),
		"e":  answer(400, `{"error":"expired_token"}`),
		"ok": answer(200, `{"access_token":"good","refresh_token":"r1","expires_in":7200}`),
	})
	cases := map[string]string{"p": Pending, "s": SlowDown, "d": Denied, "e": Expired, "ok": SignedIn}
	for code, want := range cases {
		status, tok, err := PollDevice(context.Background(), nil, srv.URL, "app-id", code)
		if err != nil || status != want {
			t.Fatalf("PollDevice(%s) = %q, %v; want %q", code, status, err, want)
		}
		if want == SignedIn && (tok.Access != "good" || tok.Refresh != "r1") {
			t.Fatalf("tokens = %+v", tok)
		}
	}
}

func TestRefreshReturnsTheRotatedPair(t *testing.T) {
	srv := fakeGitLab(t, map[string]tokenAnswer{"r1": answer(200, `{"access_token":"good","refresh_token":"r2","expires_in":7200}`)})
	tok, err := Refresh(context.Background(), nil, srv.URL, "app-id", "r1")
	if err != nil || tok.Access != "good" || tok.Refresh != "r2" {
		t.Fatalf("Refresh = %+v, %v", tok, err)
	}
}

func TestRefusedRefreshIsAuth(t *testing.T) {
	srv := fakeGitLab(t, map[string]tokenAnswer{"old": answer(400, `{"error":"invalid_grant"}`)})
	_, err := Refresh(context.Background(), nil, srv.URL, "app-id", "old")
	if !errors.Is(err, ErrBadRefresh) || repo.CodeOf(err) != repo.CodeAuth {
		t.Fatalf("Refresh of a used token = %v, want ErrBadRefresh", err)
	}
}

func TestVerifyReturnsTheAccountAndRefusesABadToken(t *testing.T) {
	srv := fakeGitLab(t, nil)
	u, err := Verify(context.Background(), nil, srv.URL, "good")
	if err != nil || u.ID != 42 || u.Username != "alice" {
		t.Fatalf("Verify = %+v, %v", u, err)
	}
	if _, err := Verify(context.Background(), nil, srv.URL, "bad"); repo.CodeOf(err) != repo.CodeAuth {
		t.Fatalf("Verify with a bad token = %v, want auth", err)
	}
}

func TestErrorsNameTheStatusNotTheBody(t *testing.T) {
	srv := fakeGitLab(t, map[string]tokenAnswer{"x": answer(500, `{"access_token":"leaked-secret"}`)})
	_, _, err := PollDevice(context.Background(), nil, srv.URL, "app-id", "x")
	if err == nil || strings.Contains(err.Error(), "leaked-secret") || !strings.Contains(err.Error(), "500") {
		t.Fatalf("error = %v; want the status and no body", err)
	}
}

func TestNoClientIDIsRefusedBeforeAnyCall(t *testing.T) {
	if _, err := StartDevice(context.Background(), nil, "http://127.0.0.1:1", ""); !errors.Is(err, ErrNoClient) {
		t.Fatalf("StartDevice with no client = %v", err)
	}
}
