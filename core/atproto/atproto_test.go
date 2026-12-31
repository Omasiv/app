package atproto

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Omasiv/app/core/internal/fakepds"
	"github.com/Omasiv/app/core/repo"
)

// setup returns a fake PDS and a client that reaches it.
func setup(t *testing.T) (*fakepds.Server, *Client) {
	t.Helper()
	f := fakepds.New()
	return f, New(Options{HTTP: &http.Client{Transport: f.Transport()}, LookupTXT: f.LookupTXT})
}

// signIn runs the whole flow against the fake: begin, the browser's approval, then finish.
func signIn(t *testing.T, f *fakepds.Server, c *Client, scope string) Session {
	t.Helper()
	ctx := context.Background()
	id, err := c.ResolveHandle(ctx, fakepds.Handle)
	if err != nil {
		t.Fatalf("ResolveHandle: %v", err)
	}
	p, authURL, err := c.Begin(ctx, id, fakepds.Redirect, scope)
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	cb := approve(t, f, authURL)
	s, err := c.Finish(ctx, p, cb)
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	return s
}

// approve plays the browser and returns the callback the redirect carries.
func approve(t *testing.T, f *fakepds.Server, authURL string) Callback {
	t.Helper()
	code, state, iss, err := f.Approve(authURL)
	if err != nil {
		t.Fatal(err)
	}
	return Callback{Code: code, State: state, Issuer: iss}
}

func TestSignInEndToEnd(t *testing.T) {
	f, c := setup(t)
	s := signIn(t, f, c, ScopesFor(CapabilityBlueskyPosting, CapabilityBlobs))
	if s.Identity.DID != fakepds.DID || s.Identity.PDS != fakepds.PDS || s.AccessToken == "" || s.RefreshToken == "" {
		t.Fatalf("session = %+v", s.Identity)
	}
	if !strings.Contains(s.Scope, "atproto") {
		t.Fatalf("scope = %q", s.Scope)
	}
	if f.Proofs() < 2 {
		t.Fatalf("the fake verified %d DPoP proofs; the flow makes a PAR and a token request", f.Proofs())
	}
}

func TestRecordRoundTripAndDelete(t *testing.T) {
	f, c := setup(t)
	ctx := context.Background()
	s := signIn(t, f, c, "atproto")
	var clock TIDClock
	rkey := clock.Next(time.Now())
	put, s, err := c.PutRecord(ctx, s, "site.standard.document", rkey, map[string]string{"title": "Hello"})
	if err != nil || put.CID == "" {
		t.Fatalf("PutRecord = %+v, %v", put, err)
	}
	got, s, err := c.GetRecord(ctx, s, fakepds.DID, "site.standard.document", rkey)
	if err != nil || !strings.Contains(string(got.Value), `"Hello"`) {
		t.Fatalf("GetRecord = %+v, %v", got, err)
	}
	s, err = c.DeleteRecord(ctx, s, "site.standard.document", rkey)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.GetRecord(ctx, s, fakepds.DID, "site.standard.document", rkey); !errors.Is(err, ErrRecordNotFound) {
		t.Fatalf("GetRecord after delete = %v, want ErrRecordNotFound", err)
	}
	if _, err := c.DeleteRecord(ctx, s, "site.standard.document", rkey); err != nil {
		t.Fatalf("deleting a missing record = %v; it must be fine", err)
	}
}

func TestUploadBlob(t *testing.T) {
	f, c := setup(t)
	s := signIn(t, f, c, "atproto")
	b, _, err := c.UploadBlob(context.Background(), s, []byte("png-bytes"), "image/png")
	if err != nil || b.Ref["$link"] == "" || b.Size != 9 {
		t.Fatalf("UploadBlob = %+v, %v", b, err)
	}
}

// A PDS that rotated its DPoP nonce refuses the stored one once; the client retries with the new one.
func TestXRPCRetriesWithNewDPoPNonce(t *testing.T) {
	f, c := setup(t)
	ctx := context.Background()
	s := signIn(t, f, c, "atproto")
	f.RotateNonce("nonce-2")
	if _, _, err := c.CreateRecord(ctx, s, "site.standard.document", map[string]string{"title": "x"}); err != nil {
		t.Fatalf("CreateRecord after a nonce rotation = %v", err)
	}
}

// An expired access token is refreshed once, and the call goes through with the new token.
func TestXRPCRefreshesAnExpiredToken(t *testing.T) {
	f, c := setup(t)
	ctx := context.Background()
	s := signIn(t, f, c, "atproto")
	before := s.AccessToken
	f.ExpireToken()
	_, updated, err := c.CreateRecord(ctx, s, "site.standard.document", map[string]string{"title": "x"})
	if err != nil {
		t.Fatalf("CreateRecord with an expired token = %v", err)
	}
	if updated.AccessToken == before || updated.RefreshToken == "" {
		t.Fatalf("the session was not refreshed: token unchanged = %t", updated.AccessToken == before)
	}
}

func TestCredentialsRoundTripKeepsTheKey(t *testing.T) {
	f, c := setup(t)
	ctx := context.Background()
	s := signIn(t, f, c, "atproto")
	m := s.Metadata()
	cred, err := s.Credentials()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := Restore(m, cred)
	if err != nil {
		t.Fatalf("Restore = %v", err)
	}
	if _, _, err := c.CreateRecord(ctx, restored, "site.standard.document", map[string]string{"title": "after restore"}); err != nil {
		t.Fatalf("a restored session cannot call the PDS: %v", err)
	}
}

func TestRefusedRefreshIsAnAuthError(t *testing.T) {
	f, c := setup(t)
	s := signIn(t, f, c, "atproto")
	f.RevokeRefresh()
	if _, err := c.Refresh(context.Background(), s); repo.CodeOf(err) != repo.CodeAuth {
		t.Fatalf("Refresh with a revoked refresh token = %v, want an auth error", err)
	}
}

func TestFinishRejectsBadStateAndIssuer(t *testing.T) {
	f, c := setup(t)
	ctx := context.Background()
	id, err := c.ResolveHandle(ctx, fakepds.Handle)
	if err != nil {
		t.Fatal(err)
	}
	p, authURL, err := c.Begin(ctx, id, fakepds.Redirect, "atproto")
	if err != nil {
		t.Fatal(err)
	}
	good := approve(t, f, authURL)
	bad := good
	bad.State = "forged"
	if _, err := c.Finish(ctx, p, bad); err == nil {
		t.Fatal("a callback with the wrong state was accepted")
	}
	other := good
	other.Issuer = "https://elsewhere.example.com"
	if _, err := c.Finish(ctx, p, other); err == nil {
		t.Fatal("a callback from another issuer was accepted (RFC 9207)")
	}
	if _, err := c.Finish(ctx, p, good); err != nil {
		t.Fatalf("the genuine callback = %v", err)
	}
}

func TestBeginRefusesAnEmptyScope(t *testing.T) {
	_, c := setup(t)
	id, _ := c.ResolveHandle(context.Background(), fakepds.Handle)
	if _, _, err := c.Begin(context.Background(), id, fakepds.Redirect, ""); repo.CodeOf(err) != repo.CodeInvalid {
		t.Fatalf("Begin with no scope = %v", err)
	}
}

func TestResolveHandleAndDID(t *testing.T) {
	_, c := setup(t)
	ctx := context.Background()
	id, err := c.ResolveHandle(ctx, "@Alice.Example.com")
	if err != nil || id.DID != fakepds.DID || id.PDS != fakepds.PDS || id.Handle != fakepds.Handle {
		t.Fatalf("ResolveHandle = %+v, %v", id, err)
	}
	byDID, err := c.ResolveDID(ctx, fakepds.DID)
	if err != nil || byDID.PDS != fakepds.PDS || byDID.Handle != "" {
		t.Fatalf("ResolveDID = %+v, %v", byDID, err)
	}
	if _, err := c.ResolveHandle(ctx, "nobody.example.org"); repo.CodeOf(err) != repo.CodeNotFound {
		t.Fatalf("an unknown handle = %v, want not found", err)
	}
	if _, err := c.ResolveDID(ctx, "did:key:zabc"); repo.CodeOf(err) != repo.CodeInvalid {
		t.Fatalf("an unsupported DID method = %v", err)
	}
}

// A phone has no resolver that Go can use, so the DNS question always fails there, and most own domains have no well-known file.
func TestResolveHandleWithoutDNSAsksBluesky(t *testing.T) {
	f, _ := setup(t)
	noDNS := func(context.Context, string) ([]string, error) {
		return nil, errors.New("read udp 127.0.0.1:53: connection refused")
	}
	answer := fakepds.DID
	var asked []string
	c := New(Options{LookupTXT: noDNS, HTTP: &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/xrpc/com.atproto.identity.resolveHandle" {
			return f.Transport().RoundTrip(r)
		}
		asked = append(asked, r.URL.Host+" "+r.URL.Query().Get("handle"))
		rec := httptest.NewRecorder()
		_, _ = rec.WriteString(`{"did":"` + answer + `"}`)
		return rec.Result(), nil
	})}})
	ctx := context.Background()
	id, err := c.ResolveHandle(ctx, fakepds.Handle)
	if err != nil || id.DID != fakepds.DID || id.PDS != fakepds.PDS {
		t.Fatalf("ResolveHandle = %+v, %v", id, err)
	}
	if want := []string{"public.api.bsky.app " + fakepds.Handle}; !slices.Equal(asked, want) {
		t.Errorf("asked %q, want %q", asked, want)
	}
	// Its answer is checked like any other: the account must name the handle.
	if _, err := c.ResolveHandle(ctx, "mallory.example.org"); repo.CodeOf(err) != repo.CodeInvalid {
		t.Errorf("a handle the account does not name = %v, want invalid", err)
	}
	answer = "nonsense"
	if _, err := c.ResolveHandle(ctx, fakepds.Handle); repo.CodeOf(err) != repo.CodeNotFound {
		t.Errorf("an answer without a DID = %v, want not found", err)
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestParseHandleDNSRecords(t *testing.T) {
	cases := []struct {
		name    string
		records []string
		want    string
		ok      bool
	}{
		{"one did", []string{"v=spf1", "did=did:plc:abc"}, "did:plc:abc", true},
		{"none", []string{"v=spf1"}, "", false},
		{"two dids", []string{"did=did:plc:a", "did=did:plc:b"}, "", false},
		{"unsupported method", []string{"did=did:key:z"}, "", false},
	}
	for _, tc := range cases {
		got, err := parseHandleDNSRecords(tc.records)
		if (err == nil) != tc.ok || got != tc.want {
			t.Errorf("%s: got %q, %v", tc.name, got, err)
		}
	}
}

func TestPDSEndpointRules(t *testing.T) {
	for _, bad := range []string{"http://pds.example.com", "https://pds.example.com/path", "https://pds.example.com?q=1", "https://u@pds.example.com"} {
		if validatePDSEndpoint(bad) == nil {
			t.Errorf("PDS %q accepted", bad)
		}
	}
	if err := validatePDSEndpoint("https://pds.example.com"); err != nil {
		t.Errorf("a plain https PDS was refused: %v", err)
	}
}

func TestScopesAndLikes(t *testing.T) {
	got := ScopesFor(CapabilityBlobs, CapabilityBlueskyPosting)
	if !strings.HasPrefix(got, "atproto ") || !strings.Contains(got, "blob:*/*") || !strings.Contains(got, "app.bsky.feed.post") {
		t.Fatalf("ScopesFor = %q", got)
	}
	if ScopesFor() != "atproto" {
		t.Fatalf("no capabilities = %q, want just atproto", ScopesFor())
	}
	if !ScopeAllowsLikes("atproto transition:generic") ||
		!ScopeAllowsLikes("atproto repo:app.bsky.feed.like?action=create&action=delete") ||
		ScopeAllowsLikes("atproto repo:app.bsky.feed.like?action=create") {
		t.Fatal("ScopeAllowsLikes gave the wrong answer")
	}
}

func TestTIDsIncreaseAndParseURIs(t *testing.T) {
	var clock TIDClock
	now := time.Now()
	prev := ""
	for i := 0; i < 50; i++ {
		k := clock.Next(now) // the same instant every time: the clock must still climb
		if len(k) != 13 || k <= prev {
			t.Fatalf("TID %q after %q is not a 13-character, increasing key", k, prev)
		}
		prev = k
	}
	did, coll, rkey, err := ParseRecordURI("at://" + fakepds.DID + "/site.standard.document/" + prev)
	if err != nil || did != fakepds.DID || coll != "site.standard.document" || rkey != prev {
		t.Fatalf("ParseRecordURI = %s %s %s %v", did, coll, rkey, err)
	}
	if _, _, _, err := ParseRecordURI("at://" + fakepds.DID + "/a/b/c/d"); err == nil {
		t.Fatal("a URI with extra segments was accepted")
	}
}

func TestAStableTIDIsAValidKeyThatDoesNotChange(t *testing.T) {
	valid := regexp.MustCompile(`^[234567abcdefghij][234567abcdefghijklmnopqrstuvwxyz]{12}$`)
	seen := map[string]bool{}
	for i := range 1000 {
		seed := fmt.Sprintf("did:plc:abc\x00posts/%d.md", i)
		k := StableTID(seed)
		if !valid.MatchString(k) || k != StableTID(seed) || seen[k] {
			t.Fatalf("StableTID(%q) = %q: not valid, not stable or not its own", seed, k)
		}
		// A key says a time, and one in the future can be refused.
		if now := new(TIDClock).Next(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)); k >= now {
			t.Fatalf("StableTID(%q) = %q is not in the past", seed, k)
		}
		seen[k] = true
	}
}
