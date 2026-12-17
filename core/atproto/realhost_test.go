package atproto

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestRealAtproto resolves a real handle and checks its PDS publishes OAuth metadata. It is opt-in
// (ADR 0012) and never signs in, since that needs a person at a browser:
//
//	OMASIV_REAL_ATPROTO=1 OMASIV_ATPROTO_HANDLE=<handle> go test ./atproto/ -run RealAtproto -v
func TestRealAtproto(t *testing.T) {
	if os.Getenv("OMASIV_REAL_ATPROTO") != "1" {
		t.Skip("set OMASIV_REAL_ATPROTO=1 and OMASIV_ATPROTO_HANDLE to resolve a real account")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	c := New(Options{})
	id, err := c.ResolveHandle(ctx, os.Getenv("OMASIV_ATPROTO_HANDLE"))
	if err != nil {
		t.Fatalf("ResolveHandle: %v", err)
	}
	t.Logf("resolved to %s on %s", id.DID, id.PDS)
	if _, err := c.discover(ctx, id.PDS); err != nil {
		t.Fatalf("the PDS publishes no usable OAuth metadata: %v", err)
	}
}
