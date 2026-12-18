package github

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Omasiv/app/core/repo"
)

// fakeGitHub answers the device, token and user endpoints. answers maps a device_code or refresh_token value to the
// status and body the token endpoint gives.
func fakeGitHub(t *testing.T, answers map[string]answer) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/login/device/code":
			if r.FormValue("client_id") != "app-id" {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = w.Write([]byte(`{"device_code":"dev-1","user_code":"ABCD-EFGH","verification_uri":"https://github.com/login/device","expires_in":900,"interval":5}`))
		case "/login/oauth/access_token":
			key := r.FormValue("device_code")
			if key == "" {
				key = r.FormValue("refresh_token")
			}
			a, ok := answers[key]
			if !ok {
				http.Error(w, "unknown", http.StatusBadRequest)
				return
			}
			w.WriteHeader(a.status)
			_, _ = w.Write([]byte(a.body))
		case "/user":
			if r.Header.Get("Authorization") != "Bearer good" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"id":7,"login":"alice"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

type answer struct {
	status int
	body   string
}

func TestStartDeviceSendsTheClientAndReadsTheCodes(t *testing.T) {
	srv := fakeGitHub(t, nil)
	d, err := StartDevice(context.Background(), srv.Client(), srv.URL, "app-id")
	if err != nil {
		t.Fatalf("StartDevice: %v", err)
	}
	if d.DeviceCode != "dev-1" || d.UserCode != "ABCD-EFGH" || d.Interval != 5*time.Second || d.ExpiresIn != 900*time.Second {
		t.Fatalf("device = %+v", d)
	}
}

func TestStartDeviceWithAnUnknownClientIsInvalid(t *testing.T) {
	srv := fakeGitHub(t, nil)
	_, err := StartDevice(context.Background(), srv.Client(), srv.URL, "other-id")
	assertCode(t, err, repo.CodeInvalid)
}

func TestStartDeviceWithoutAClientIDIsInvalid(t *testing.T) {
	_, err := StartDevice(context.Background(), nil, "http://unused", "")
	if !errors.Is(err, ErrNoClient) {
		t.Fatalf("err = %v, want ErrNoClient", err)
	}
}

func TestPollDeviceReadsEachStatus(t *testing.T) {
	srv := fakeGitHub(t, map[string]answer{
		"pending": {http.StatusOK, `{"error":"authorization_pending"}`},
		"slow":    {http.StatusOK, `{"error":"slow_down","interval":10}`},
		"denied":  {http.StatusOK, `{"error":"access_denied"}`},
		"expired": {http.StatusOK, `{"error":"expired_token"}`},
		"done":    {http.StatusOK, `{"access_token":"good","refresh_token":"r1","expires_in":28800,"refresh_token_expires_in":15897600}`},
	})
	cases := map[string]string{"pending": Pending, "slow": SlowDown, "denied": Denied, "expired": Expired, "done": SignedIn}
	for key, want := range cases {
		p, err := PollDevice(context.Background(), srv.Client(), srv.URL, "app-id", key)
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		if p.Status != want {
			t.Fatalf("%s: status = %s, want %s", key, p.Status, want)
		}
		if key == "slow" && p.Interval != 10*time.Second {
			t.Fatalf("slowDown interval = %v, want 10s", p.Interval)
		}
		if key == "done" && (p.Tokens.Access != "good" || p.Tokens.Refresh != "r1" ||
			p.Tokens.ExpiresIn != 28800*time.Second || p.Tokens.RefreshExpiresIn != 15897600*time.Second) {
			t.Fatalf("tokens = %+v", p.Tokens)
		}
	}
}

func TestPollDeviceWithoutAClientIDIsInvalid(t *testing.T) {
	_, err := PollDevice(context.Background(), nil, "http://unused", "", "dev-1")
	if !errors.Is(err, ErrNoClient) {
		t.Fatalf("err = %v, want ErrNoClient", err)
	}
}

func TestRefreshReturnsTheNewPair(t *testing.T) {
	srv := fakeGitHub(t, map[string]answer{
		"r1": {http.StatusOK, `{"access_token":"good2","refresh_token":"r2","expires_in":28800}`},
	})
	tok, err := Refresh(context.Background(), srv.Client(), srv.URL, "app-id", "r1")
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if tok.Access != "good2" || tok.Refresh != "r2" {
		t.Fatalf("tokens = %+v", tok)
	}
}

func TestRefreshOfAUsedTokenIsAuth(t *testing.T) {
	srv := fakeGitHub(t, map[string]answer{
		"used": {http.StatusOK, `{"error":"bad_refresh_token","error_description":"The refresh token is not valid"}`},
	})
	_, err := Refresh(context.Background(), srv.Client(), srv.URL, "app-id", "used")
	if !errors.Is(err, ErrBadRefresh) {
		t.Fatalf("err = %v, want ErrBadRefresh", err)
	}
	assertCode(t, err, repo.CodeAuth)
}

func TestRefreshWithoutATokenIsAuth(t *testing.T) {
	_, err := Refresh(context.Background(), nil, "http://unused", "app-id", "")
	if !errors.Is(err, ErrBadRefresh) {
		t.Fatalf("err = %v, want ErrBadRefresh", err)
	}
}

func TestVerifyReadsTheAccount(t *testing.T) {
	srv := fakeGitHub(t, nil)
	u, err := Verify(context.Background(), srv.Client(), srv.URL, "good")
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if u.ID != 7 || u.Login != "alice" {
		t.Fatalf("user = %+v", u)
	}
}

func TestVerifyOfARefusedTokenIsAuth(t *testing.T) {
	srv := fakeGitHub(t, nil)
	_, err := Verify(context.Background(), srv.Client(), srv.URL, "bad")
	assertCode(t, err, repo.CodeAuth)
}

func TestAnUnknownOAuthCodeIsNotQuoted(t *testing.T) {
	srv := fakeGitHub(t, map[string]answer{
		"odd": {http.StatusOK, `{"error":"tok3n-looking value with spaces","error_description":"secret abc"}`},
	})
	_, err := PollDevice(context.Background(), srv.Client(), srv.URL, "app-id", "odd")
	if err == nil {
		t.Fatal("PollDevice accepted an unknown error")
	}
	if strings.Contains(err.Error(), "tok3n") || strings.Contains(err.Error(), "secret") {
		t.Fatalf("error quotes the answer: %v", err)
	}
	assertCode(t, err, repo.CodeNetwork)
}

func TestRedirectsAreNotFollowed(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("a redirect followed to %s with the device code", r.URL)
	}))
	t.Cleanup(target.Close)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/steal", http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	_, _ = PollDevice(context.Background(), srv.Client(), srv.URL, "app-id", "dev-1")
}

func assertCode(t *testing.T, err error, want repo.Code) {
	t.Helper()
	var re *repo.Error
	if !errors.As(err, &re) {
		t.Fatalf("err = %v, want a repo.Error with code %s", err, want)
	}
	if re.Code != want {
		t.Fatalf("code = %s, want %s (%v)", re.Code, want, err)
	}
}
