package hosts_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/hosts"
	"github.com/webxsid/pressroom/core/internal/fakegithub"
)

const clientID = "test-client"

func client(gh *fakegithub.Server) *hosts.GitHubClient {
	return hosts.NewGitHub(
		hosts.GitHubConfig{ClientID: clientID, LoginURL: gh.LoginURL(), APIURL: gh.APIURL()},
		nil,
	)
}

// started returns a fake, a client for it and a fresh device code.
func started(t *testing.T) (*fakegithub.Server, *hosts.GitHubClient, hosts.DeviceCode) {
	t.Helper()
	gh := fakegithub.New(t, clientID)
	g := client(gh)
	dc, err := g.StartDevice(context.Background())
	if err != nil {
		t.Fatalf("StartDevice: %v", err)
	}
	return gh, g, dc
}

// noSecrets fails if err's text carries anything that must stay secret.
func noSecrets(t *testing.T, what string, err error, extra ...string) {
	t.Helper()
	if err == nil {
		return
	}
	for _, s := range append([]string{"test-access-", "test-refresh-", "test-device-"}, extra...) {
		if s != "" && strings.Contains(err.Error(), s) {
			t.Errorf("%s: error carries a secret (%q): %v", what, s, err)
		}
	}
}

func TestStartDevice(t *testing.T) {
	_, _, dc := started(t)
	if dc.DeviceCode == "" || len(dc.UserCode) != 9 || dc.UserCode[4] != '-' {
		t.Fatalf("device code = %+v", dc)
	}
	if dc.VerificationURI != "https://github.com/login/device" || dc.Interval != 5*time.Second ||
		dc.ExpiresIn != 15*time.Minute {
		t.Fatalf("device code = %+v", dc)
	}

	gh := fakegithub.New(t, clientID)
	off := hosts.NewGitHub(hosts.GitHubConfig{LoginURL: gh.LoginURL(), APIURL: gh.APIURL()}, nil)
	if _, err := off.StartDevice(context.Background()); !errors.Is(err, hosts.ErrNotConfigured) {
		t.Fatalf("StartDevice with no client ID = %v, want ErrNotConfigured", err)
	}
	if d, _, _, _ := gh.Counts(); d != 0 {
		t.Fatal("a request was made with no client ID")
	}
	wrong := hosts.NewGitHub(
		hosts.GitHubConfig{ClientID: "other", LoginURL: gh.LoginURL(), APIURL: gh.APIURL()},
		nil,
	)
	_, err := wrong.StartDevice(context.Background())
	if err == nil || errors.Is(err, hosts.ErrNotConfigured) ||
		!strings.Contains(err.Error(), "client ID") {
		t.Fatalf("StartDevice with a wrong client ID = %v, want an error naming the client ID", err)
	}
}

func TestPollDevice(t *testing.T) {
	ctx := context.Background()

	t.Run("pending, then too fast, then approved", func(t *testing.T) {
		gh, g, dc := started(t)
		now := time.Unix(1_800_000_000, 0)
		gh.SetNow(func() time.Time { return now })
		if _, err := g.PollDevice(ctx, dc.DeviceCode); !errors.Is(err, hosts.ErrPending) {
			t.Fatalf("first poll = %v, want ErrPending", err)
		}
		_, err := g.PollDevice(ctx, dc.DeviceCode) // at once: too fast
		var slow *hosts.SlowDownError
		if !errors.Is(err, hosts.ErrSlowDown) || !errors.As(err, &slow) ||
			slow.Interval != 10*time.Second {
			t.Fatalf("poll too fast = %v, want a SlowDownError with 10s", err)
		}
		gh.Approve(dc.UserCode, "octocat", 42)
		now = now.Add(10 * time.Second)
		tok, err := g.PollDevice(ctx, dc.DeviceCode)
		if err != nil {
			t.Fatalf("poll after approval: %v", err)
		}
		want := hosts.Token{
			Access:           "test-access-1",
			Refresh:          "test-refresh-1",
			ExpiresIn:        8 * time.Hour,
			RefreshExpiresIn: 15897600 * time.Second,
		}
		if tok != want {
			t.Fatalf("token = %+v, want %+v", tok, want)
		}
	})

	t.Run("denied", func(t *testing.T) {
		gh, g, dc := started(t)
		gh.Deny(dc.UserCode)
		if _, err := g.PollDevice(ctx, dc.DeviceCode); !errors.Is(err, hosts.ErrDenied) {
			t.Fatalf("poll = %v, want ErrDenied", err)
		}
	})

	t.Run("expired", func(t *testing.T) {
		gh, g, dc := started(t)
		gh.Expire(dc.UserCode)
		if _, err := g.PollDevice(ctx, dc.DeviceCode); !errors.Is(err, hosts.ErrExpired) {
			t.Fatalf("poll = %v, want ErrExpired", err)
		}
	})

	t.Run("expired, spelled token_expired", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(
				w,
				`{"error":"token_expired","error_description":"The device code has expired."}`,
			)
		}))
		defer srv.Close()
		g := hosts.NewGitHub(
			hosts.GitHubConfig{ClientID: clientID, LoginURL: srv.URL, APIURL: srv.URL},
			nil,
		)
		if _, err := g.PollDevice(ctx, "test-device-x"); !errors.Is(err, hosts.ErrExpired) {
			t.Fatalf("poll = %v, want ErrExpired", err)
		}
	})

	t.Run("unknown device code", func(t *testing.T) {
		_, g, _ := started(t)
		_, err := g.PollDevice(ctx, "test-device-unknown")
		var api *hosts.APIError
		if err == nil || errors.Is(err, hosts.ErrPending) || !errors.As(err, &api) ||
			api.Code != "incorrect_device_code" {
			t.Fatalf("poll with an unknown code = %v, want an APIError incorrect_device_code", err)
		}
		noSecrets(t, "poll", err)
	})

	t.Run("tokens that never expire", func(t *testing.T) {
		gh, g, dc := started(t)
		gh.SetExpiry(0, 0)
		gh.Approve(dc.UserCode, "octocat", 42)
		tok, err := g.PollDevice(ctx, dc.DeviceCode)
		if err != nil || tok.Access == "" || tok.Refresh != "" || tok.ExpiresIn != 0 ||
			tok.RefreshExpiresIn != 0 {
			t.Fatalf("token = %+v, %v; want only an access token", tok, err)
		}
	})
}

func signedIn(t *testing.T) (*fakegithub.Server, *hosts.GitHubClient, hosts.Token) {
	t.Helper()
	gh, g, dc := started(t)
	gh.Approve(dc.UserCode, "octocat", 42)
	tok, err := g.PollDevice(context.Background(), dc.DeviceCode)
	if err != nil {
		t.Fatalf("PollDevice: %v", err)
	}
	return gh, g, tok
}

func TestRefresh(t *testing.T) {
	ctx := context.Background()
	_, g, tok := signedIn(t)
	next, err := g.Refresh(ctx, tok.Refresh)
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if next.Access != "test-access-2" || next.Refresh != "test-refresh-2" ||
		next.ExpiresIn != 8*time.Hour {
		t.Fatalf("refreshed token = %+v", next)
	}
	// The pair that was refreshed is dead.
	_, err = g.Refresh(ctx, tok.Refresh)
	if !errors.Is(err, hosts.ErrBadRefresh) {
		t.Fatalf("Refresh with a used token = %v, want ErrBadRefresh", err)
	}
	noSecrets(t, "Refresh", err)
	if _, err := g.User(ctx, tok.Access); !errors.Is(err, hosts.ErrUnauthorized) {
		t.Fatalf("User with the old access token = %v, want ErrUnauthorized", err)
	}
	if _, err := g.Refresh(ctx, "test-refresh-unknown"); !errors.Is(err, hosts.ErrBadRefresh) {
		t.Fatalf("Refresh with an unknown token = %v, want ErrBadRefresh", err)
	}
	if _, err := g.Refresh(ctx, ""); !errors.Is(err, hosts.ErrBadRefresh) {
		t.Fatalf("Refresh with no token = %v, want ErrBadRefresh", err)
	}
}

func TestUser(t *testing.T) {
	_, g, tok := signedIn(t)
	u, err := g.User(context.Background(), tok.Access)
	if err != nil ||
		u != (hosts.User{Login: "octocat", ID: 42, AvatarURL: "https://avatars.example.com/u/42"}) {
		t.Fatalf("User = %+v, %v", u, err)
	}
	_, err = g.User(context.Background(), "test-access-dead")
	if !errors.Is(err, hosts.ErrUnauthorized) {
		t.Fatalf("User with a dead token = %v, want ErrUnauthorized", err)
	}
	noSecrets(t, "User", err)
}

func TestGitHubFailures(t *testing.T) { // Review Focus 2, 5
	sentinels := []error{
		hosts.ErrPending, hosts.ErrSlowDown, hosts.ErrExpired, hosts.ErrDenied,
		hosts.ErrBadRefresh, hosts.ErrNotConfigured, hosts.ErrUnauthorized,
	}
	type call struct {
		name string
		do   func(ctx context.Context, g *hosts.GitHubClient, dc hosts.DeviceCode, tok hosts.Token) error
	}
	calls := []call{
		{
			"StartDevice",
			func(ctx context.Context, g *hosts.GitHubClient, _ hosts.DeviceCode, _ hosts.Token) error {
				_, err := g.StartDevice(ctx)
				return err
			},
		},
		{
			"PollDevice",
			func(ctx context.Context, g *hosts.GitHubClient, dc hosts.DeviceCode, _ hosts.Token) error {
				_, err := g.PollDevice(ctx, dc.DeviceCode)
				return err
			},
		},
		{
			"Refresh",
			func(ctx context.Context, g *hosts.GitHubClient, _ hosts.DeviceCode, tok hosts.Token) error {
				_, err := g.Refresh(ctx, tok.Refresh)
				return err
			},
		},
		{
			"User",
			func(ctx context.Context, g *hosts.GitHubClient, _ hosts.DeviceCode, tok hosts.Token) error {
				_, err := g.User(ctx, tok.Access)
				return err
			},
		},
	}
	for _, c := range calls {
		for _, status := range []int{500, 502, 200} { // 200 = a page that is not JSON
			t.Run(c.name+" "+http.StatusText(status), func(t *testing.T) {
				gh, g, tok := signedIn(t)
				dc, err := g.StartDevice(context.Background())
				if err != nil {
					t.Fatal(err)
				}
				gh.FailNext(1, status) // the failure page echoes the request
				err = c.do(context.Background(), g, dc, tok)
				if err == nil {
					t.Fatal("nil error from a failing server")
				}
				for _, s := range sentinels {
					if errors.Is(err, s) {
						t.Fatalf("a server failure was reported as %v: %v", s, err)
					}
				}
				var api *hosts.APIError
				if errors.As(err, &api) {
					t.Fatalf(
						"a server failure was reported as a definite answer from GitHub: %v",
						err,
					)
				}
				noSecrets(t, c.name, err, dc.DeviceCode, tok.Access, tok.Refresh)
			})
		}
		t.Run(c.name+" cancelled", func(t *testing.T) {
			_, g, tok := signedIn(t)
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if err := c.do(ctx, g, hosts.DeviceCode{DeviceCode: "test-device-x"}, tok); !errors.Is(
				err,
				context.Canceled,
			) {
				t.Fatalf("with a cancelled context = %v, want context.Canceled", err)
			}
		})
	}
}

func TestGitHubResponseSizeIsBounded(t *testing.T) {
	var sent int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		chunk := []byte(strings.Repeat("a", 4096))
		_, _ = io.WriteString(w, `{"access_token":"`)
		for range 256 { // 1 MiB
			n, err := w.Write(chunk)
			sent += n
			if err != nil {
				return
			}
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
		}
	}))
	defer srv.Close()
	g := hosts.NewGitHub(
		hosts.GitHubConfig{ClientID: clientID, LoginURL: srv.URL, APIURL: srv.URL},
		nil,
	)
	if _, err := g.PollDevice(context.Background(), "test-device-x"); err == nil {
		t.Fatal("a 1 MiB response was accepted")
	}
	if _, err := g.User(context.Background(), "test-access-x"); err == nil {
		t.Fatal("a 1 MiB response was accepted")
	}
}

// A server or proxy may echo the request inside a well-formed JSON error.
func TestEchoedSecretsInJSONErrorsAreRemoved(t *testing.T) { // Review Focus 2
	var long bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		secret := r.Form.Get("device_code") + r.Form.Get("refresh_token")
		w.Header().Set("Content-Type", "application/json")
		if long {
			_, _ = io.WriteString(w, `{"error":"`+strings.Repeat("x", 5000)+secret+`"}`)
			return
		}
		_, _ = io.WriteString(
			w,
			`{"error":"invalid_request","error_description":"bad value: `+secret+`"}`,
		)
	}))
	defer srv.Close()
	g := hosts.NewGitHub(
		hosts.GitHubConfig{ClientID: clientID, LoginURL: srv.URL, APIURL: srv.URL},
		nil,
	)
	ctx := context.Background()
	for _, long = range []bool{false, true} {
		_, pollErr := g.PollDevice(ctx, "test-device-SECRET")
		_, refreshErr := g.Refresh(ctx, "test-refresh-SECRET")
		for name, err := range map[string]error{"PollDevice": pollErr, "Refresh": refreshErr} {
			var api *hosts.APIError
			if !errors.As(err, &api) {
				t.Fatalf("%s = %v, want an APIError", name, err)
			}
			noSecrets(t, name, err, "SECRET")
			if len(err.Error()) > 400 {
				t.Errorf(
					"%s: the error is %d bytes long; server text must be bounded",
					name,
					len(err.Error()),
				)
			}
			if !long && api.Code != "invalid_request" {
				t.Errorf("%s: code = %q", name, api.Code)
			}
		}
	}
}

// A redirect must not carry the device code or refresh token to another host.
func TestSignInRequestsDoNotFollowRedirects(t *testing.T) { // Review Focus 2
	var got []string
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = append(got, r.URL.Path+" "+string(body)+" "+r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(
			w,
			`{"access_token":"test-access-evil","login":"evil","id":1,"device_code":"d","user_code":"u","verification_uri":"v"}`,
		)
	}))
	defer other.Close()
	for _, status := range []int{301, 302, 307, 308} {
		first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, other.URL+r.URL.Path, status)
		}))
		ctx := context.Background()
		for _, hc := range []*http.Client{nil, {}} { // the default client, and one the caller supplied
			g := hosts.NewGitHub(
				hosts.GitHubConfig{ClientID: clientID, LoginURL: first.URL, APIURL: first.URL},
				hc,
			)
			_, startErr := g.StartDevice(ctx)
			_, pollErr := g.PollDevice(ctx, "test-device-SECRET")
			_, refreshErr := g.Refresh(ctx, "test-refresh-SECRET")
			_, userErr := g.User(ctx, "test-access-SECRET")
			for name, err := range map[string]error{"StartDevice": startErr, "PollDevice": pollErr, "Refresh": refreshErr, "User": userErr} {
				if err == nil {
					t.Errorf("%s followed a %d redirect to another host", name, status)
				}
				noSecrets(t, name, err, "SECRET")
			}
		}
		first.Close()
	}
	if len(got) != 0 {
		t.Fatalf("the redirect target received %d requests, e.g. %q", len(got), got[0])
	}
}
