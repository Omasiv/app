package fediverse

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Scopes is what the app asks for (ADR 0054).
const Scopes = "profile read:accounts read:statuses write:statuses write:media"

// ClientName is the app's name on the user's server.
const ClientName = "pressroom"

const (
	outOfBand   = "urn:ietf:wg:oauth:2.0:oob"
	signInLimit = 10 * time.Minute
)

// App is the client the app registered on one instance.
type App struct{ ClientID, ClientSecret string }

// Session is a signed-in account's credentials. It lives only in the secrets store.
type Session struct {
	Instance    string
	App         App
	AccessToken string
}

// Login is a sign-in waiting for the user in the browser.
type Login struct {
	hc       *http.Client
	instance string
	app      App
	redirect string
	verifier string
	state    string
	authURL  string
	oob      bool
	ln       net.Listener
	srv      *http.Server
	ctx      context.Context
	cancel   context.CancelFunc
	done     chan loginResult
	once     sync.Once
}

type loginResult struct {
	s   Session
	err error
}

type httpError struct{ status int }

func (e httpError) Error() string {
	return fmt.Sprintf("the server answered %d", e.status)
}

// Begin registers the app on the instance and prepares a browser sign-in.
// The callback is a loopback listener; a server that refuses a loopback
// redirect gets the out-of-band flow (NeedsCode), where the user pastes the code.
func Begin(ctx context.Context, hc *http.Client, instance string) (*Login, error) {
	inst, err := NormalizeInstance(instance)
	if err != nil {
		return nil, err
	}
	if hc == nil {
		hc = &http.Client{Timeout: 20 * time.Second}
	}
	lctx, cancel := context.WithTimeout(ctx, signInLimit)
	l := &Login{
		hc:       hc,
		instance: inst,
		ctx:      lctx,
		cancel:   cancel,
		done:     make(chan loginResult, 1),
		verifier: randToken(32),
		state:    randToken(16),
	}
	fail := func(err error) (*Login, error) { l.Cancel(); return nil, err }

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fail(fmt.Errorf("start the sign-in callback: %w", err))
	}
	l.ln = ln
	l.redirect = "http://" + ln.Addr().String() + "/callback"
	app, err := l.register(lctx, l.redirect)
	var re httpError
	if errors.As(err, &re) && (re.status == 400 || re.status == 422) {
		_ = ln.Close()
		l.ln = nil
		l.oob = true
		l.redirect = outOfBand
		app, err = l.register(lctx, outOfBand)
	}
	if err != nil {
		return fail(err)
	}
	l.app = app
	sum := sha256.Sum256([]byte(l.verifier))
	q := url.Values{
		"response_type": {"code"}, "client_id": {app.ClientID}, "redirect_uri": {l.redirect},
		"scope": {Scopes}, "state": {l.state},
		"code_challenge": {
			base64.RawURLEncoding.EncodeToString(sum[:]),
		}, "code_challenge_method": {"S256"},
	}
	l.authURL = inst + "/oauth/authorize?" + q.Encode()
	if !l.oob {
		mux := http.NewServeMux()
		mux.HandleFunc("/callback", l.callback)
		l.srv = &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
		go func() { _ = l.srv.Serve(ln) }()
	}
	// A sign-in nobody finishes still ends: the timeout frees the callback.
	go func() {
		<-lctx.Done()
		l.Cancel()
	}()
	return l, nil
}

// Done is closed when the sign-in ends: finished, cancelled or timed out.
func (l *Login) Done() <-chan struct{} { return l.ctx.Done() }

// AuthURL is the page to open in the browser.
func (l *Login) AuthURL() string { return l.authURL }

// NeedsCode: the server refused a loopback redirect; the user pastes the code it shows, via Submit.
func (l *Login) NeedsCode() bool { return l.oob }

// Submit finishes an out-of-band sign-in with the code the user pasted.
func (l *Login) Submit(ctx context.Context, code string) error {
	if !l.oob {
		return errors.New("this sign-in does not use a pasted code")
	}
	code = strings.TrimSpace(code)
	if code == "" {
		return errors.New("paste the code the server showed")
	}
	s, err := l.exchange(ctx, code)
	if err != nil {
		return err
	}
	l.finish(loginResult{s: s})
	return nil
}

// Wait blocks until the sign-in completes, fails or is cancelled.
func (l *Login) Wait(ctx context.Context) (Session, error) {
	select {
	case r := <-l.done:
		l.Cancel()
		return r.s, r.err
	case <-ctx.Done():
		return Session{}, ctx.Err()
	case <-l.ctx.Done():
		select {
		case r := <-l.done:
			return r.s, r.err
		default:
		}
		return Session{}, errors.New("the sign-in was cancelled or timed out")
	}
}

// Cancel abandons the sign-in and frees the callback.
func (l *Login) Cancel() {
	l.once.Do(func() {
		l.cancel()
		if l.srv != nil {
			// Let the "signed in" page finish before the listener goes.
			go func() {
				c, stop := context.WithTimeout(context.Background(), 2*time.Second)
				defer stop()
				_ = l.srv.Shutdown(c)
			}()
		} else if l.ln != nil {
			_ = l.ln.Close()
		}
	})
}

func (l *Login) finish(r loginResult) {
	select {
	case l.done <- r:
	default:
	}
}

func (l *Login) callback(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("state") != l.state {
		// Not ours (a stray tab or another local program): refuse it but keep waiting for the real answer.
		http.Error(
			w,
			"This sign-in link does not match. Start again in the app.",
			http.StatusBadRequest,
		)
		return
	}
	if e := q.Get("error"); e != "" {
		http.Error(w, "Sign-in was declined. You can close this tab.", http.StatusBadRequest)
		l.finish(loginResult{err: fmt.Errorf("the server declined the sign-in: %s", e)})
		return
	}
	s, err := l.exchange(r.Context(), q.Get("code"))
	if err != nil {
		http.Error(w, "Sign-in failed. You can close this tab.", http.StatusBadGateway)
		l.finish(loginResult{err: err})
		return
	}
	_, _ = io.WriteString(w, "Signed in. You can close this tab and go back to the app.")
	l.finish(loginResult{s: s})
}

func (l *Login) register(ctx context.Context, redirect string) (App, error) {
	var v struct {
		ClientID     string `json:"client_id"`
		ClientSecret string `json:"client_secret"`
	}
	body, _ := json.Marshal(
		map[string]string{"client_name": ClientName, "redirect_uris": redirect, "scopes": Scopes},
	)
	if err := l.post(ctx, "/api/v1/apps", "application/json", bytes.NewReader(body), &v); err != nil {
		return App{}, err
	}
	if v.ClientID == "" || v.ClientSecret == "" {
		return App{}, errors.New("the server did not register the app")
	}
	return App{ClientID: v.ClientID, ClientSecret: v.ClientSecret}, nil
}

func (l *Login) exchange(ctx context.Context, code string) (Session, error) {
	if code == "" {
		return Session{}, errors.New("the server sent no sign-in code")
	}
	form := url.Values{
		"grant_type": {
			"authorization_code",
		}, "code": {code}, "client_id": {l.app.ClientID}, "client_secret": {l.app.ClientSecret},
		"redirect_uri": {l.redirect}, "code_verifier": {l.verifier}, "scope": {Scopes},
	}
	var v struct {
		AccessToken string `json:"access_token"`
	}
	if err := l.post(ctx, "/oauth/token", "application/x-www-form-urlencoded", strings.NewReader(form.Encode()), &v); err != nil {
		return Session{}, err
	}
	if v.AccessToken == "" {
		return Session{}, errors.New("the server sent no access token")
	}
	return Session{Instance: l.instance, App: l.app, AccessToken: v.AccessToken}, nil
}

// post sends one request; error text never includes the request body (it holds secrets).
func (l *Login) post(ctx context.Context, path, contentType string, body io.Reader, out any) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, l.instance+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", "application/json")
	resp, err := l.hc.Do(req)
	if err != nil {
		return fmt.Errorf("reach the server: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return httpError{status: resp.StatusCode}
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out)
}

func randToken(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
