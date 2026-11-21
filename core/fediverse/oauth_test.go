package fediverse

import (
	"context"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/internal/fakemasto"
)

func TestSignInPKCE(t *testing.T) {
	f := fakemasto.New()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	l, err := Begin(ctx, f.Client(), "masto.example.com")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Cancel()
	if l.NeedsCode() {
		t.Fatal("loopback should work")
	}
	if _, err := f.Browser(l.AuthURL()); err != nil {
		t.Fatal(err)
	}
	s, err := l.Wait(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if s.AccessToken != fakemasto.Token || s.Instance != fakemasto.URL || s.App.ClientID == "" ||
		s.App.ClientSecret == "" {
		t.Fatalf("session = %+v", s)
	}
	if f.Registered() != 1 {
		t.Fatalf("registered %d apps, want 1", f.Registered())
	}
}

func TestSignInFallsBackToCode(t *testing.T) {
	f := fakemasto.New()
	f.RefuseLoopback = true
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	l, err := Begin(ctx, f.Client(), "https://masto.example.com/")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Cancel()
	if !l.NeedsCode() {
		t.Fatal("expected the code flow")
	}
	code, err := f.Browser(l.AuthURL())
	if err != nil || code == "" {
		t.Fatalf("code = %q, %v", code, err)
	}
	if err := l.Submit(ctx, code); err != nil {
		t.Fatal(err)
	}
	s, err := l.Wait(ctx)
	if err != nil || s.AccessToken != fakemasto.Token {
		t.Fatalf("session = %+v, %v", s, err)
	}
}

func TestWrongStateIsIgnoredAndTheRealCallbackStillWorks(t *testing.T) {
	f := fakemasto.New()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	l, err := Begin(ctx, f.Client(), "masto.example.com")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Cancel()
	u, _ := url.Parse(l.AuthURL())
	// A stray request (another tab, another local program) must not end the sign-in.
	r, err := http.Get(u.Query().Get("redirect_uri") + "?code=whatever&state=wrong")
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != http.StatusBadRequest {
		t.Fatalf("wrong state answered %d, want 400", r.StatusCode)
	}
	if _, err := f.Browser(l.AuthURL()); err != nil {
		t.Fatal(err)
	}
	s, err := l.Wait(ctx)
	if err != nil || s.AccessToken != fakemasto.Token {
		t.Fatalf("the real callback after a stray one: %+v, %v", s, err)
	}
}

func TestCancelEndsWait(t *testing.T) {
	f := fakemasto.New()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	l, err := Begin(ctx, f.Client(), "masto.example.com")
	if err != nil {
		t.Fatal(err)
	}
	l.Cancel()
	if _, err := l.Wait(ctx); err == nil {
		t.Fatal("Wait after Cancel must fail")
	}
}

func TestExpiredSignInFreesTheCallback(t *testing.T) {
	f := fakemasto.New()
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	l, err := Begin(ctx, f.Client(), "masto.example.com")
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(l.AuthURL())
	cb := u.Query().Get("redirect_uri")
	time.Sleep(500 * time.Millisecond)
	if r, err := http.Get(cb + "?code=x&state=y"); err == nil {
		r.Body.Close()
		t.Fatal("the callback listener is still open after the sign-in timed out")
	}
	select {
	case <-l.Done():
	default:
		t.Fatal("Done is not closed after the timeout")
	}
}
