package atproto_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/atproto"
	"github.com/webxsid/pressroom/core/internal/fakepds"
)

// memSessions is the smallest SessionStore: one session, refreshed in place.
type memSessions struct {
	mu sync.Mutex
	s  atproto.Session
}

func (m *memSessions) LoadSession(context.Context, string) (atproto.Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.s, nil
}

func (m *memSessions) LoadActiveSession(ctx context.Context) (atproto.Session, error) {
	return m.LoadSession(ctx, "")
}

func (m *memSessions) RefreshSession(
	ctx context.Context,
	c *atproto.Client,
	_ string,
) (atproto.Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	next, err := c.RefreshSession(ctx, m.s)
	if err == nil {
		m.s = next
	}
	return next, err
}

func (m *memSessions) SaveSession(_ context.Context, s atproto.Session, _ bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.s = s
	return nil
}

func TestAgainstFakePDS(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pds := fakepds.New()
	c := atproto.NewClientWith(pds.Client(), pds.LookupTXT)
	scope := "atproto " + "repo:site.standard.document?action=create"
	s, err := c.LoginWithScope(ctx, "@Alice.Example.com", scope, pds.Browser)
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if s.Identity.DID != fakepds.DID || s.Identity.PDS != fakepds.PDS {
		t.Fatalf("identity = %+v", s.Identity)
	}

	// The session survives the secret/non-secret split the keychain uses.
	creds, err := s.Credentials()
	if err != nil {
		t.Fatal(err)
	}
	s, err = atproto.NewSession(s.Metadata(), creds)
	if err != nil {
		t.Fatal(err)
	}

	store := &memSessions{s: s}
	x := atproto.NewXRPCClient(pds.Client(), store)
	var tids atproto.TIDClock
	rkey := tids.Next(time.Now())
	pds.RotateNonce() // the next call is challenged and retried
	r, err := x.PutRecord(
		ctx,
		s,
		"site.standard.document",
		rkey,
		map[string]any{"$type": "site.standard.document", "title": "Hi"},
	)
	if err != nil || r.URI != atproto.RecordURI(fakepds.DID, "site.standard.document", rkey) {
		t.Fatalf("put: %+v, %v", r, err)
	}
	if _, err := x.PutRecord(ctx, s, "site.standard.document", rkey, map[string]any{"title": "Again"}); err != nil {
		t.Fatal(err)
	}
	if n := len(pds.Records("site.standard.document")); n != 1 {
		t.Fatalf("putRecord twice made %d records", n)
	}
	got, err := x.GetRecord(ctx, s, fakepds.DID, "site.standard.document", rkey)
	var v map[string]any
	_ = json.Unmarshal(got.Value, &v)
	if err != nil || v["title"] != "Again" {
		t.Fatalf("get: %+v, %v", got, err)
	}
	if _, err := x.GetRecord(ctx, s, fakepds.DID, "site.standard.document", "nope"); !errors.Is(
		err,
		atproto.ErrRecordNotFound,
	) {
		t.Fatalf("missing record: %v", err)
	}
	b, err := x.UploadBlob(ctx, s, []byte("\x89PNG..."), "image/png")
	if err != nil || b.MimeType != "image/png" || b.Size != 7 {
		t.Fatalf("blob: %+v, %v", b, err)
	}

	// An expired access token is refreshed and the call retried.
	pds.ExpireAccess()
	if err := x.DeleteRecord(ctx, s, "site.standard.document", rkey); err != nil {
		t.Fatalf("delete after expiry: %v", err)
	}
	if store.s.AccessToken == s.AccessToken {
		t.Fatal("session was not refreshed")
	}
	if len(pds.Records("site.standard.document")) != 0 {
		t.Fatal("not deleted")
	}
}

func TestTIDAndRecordURI(t *testing.T) {
	now := time.Date(2026, 11, 17, 10, 0, 0, 0, time.UTC)
	var tids atproto.TIDClock
	a, b := tids.Next(now), tids.Next(now)
	if len(a) != 13 || a >= b {
		t.Fatalf("tids %q %q", a, b)
	}
	did, coll, rkey, err := atproto.ParseRecordURI(
		"at://" + fakepds.DID + "/site.standard.document/" + a,
	)
	if err != nil || did != fakepds.DID || coll != "site.standard.document" || rkey != a {
		t.Fatalf("parse: %s %s %s %v", did, coll, rkey, err)
	}
	for _, bad := range []string{"https://x", "at://did:plc:x/coll", "at://nodid/c/k", "at://did:plc:x/c/../"} {
		if _, _, _, err := atproto.ParseRecordURI(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}
