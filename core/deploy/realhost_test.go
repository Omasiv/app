package deploy

import (
	"context"
	"os"
	"testing"
	"time"
)

// Opt-in tests against the real hosts (ADR 0012). Each runs only when its token is set, and never
// in CI on every change. They read the account's sites and deploys and check the shapes this
// package assumes; a failure means the assumption is wrong, not the account.
//
//	DEPLOY_NETLIFY_TOKEN=... DEPLOY_VERCEL_TOKEN=... go test ./deploy -run RealHost -v
func realHost(t *testing.T, p Provider, envName string) {
	token := os.Getenv(envName)
	if token == "" {
		t.Skipf("%s not set", envName)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if _, err := p.Verify(ctx, token, ""); err != nil {
		t.Fatalf("%s Verify: %v", p.Name(), err)
	}
	ps, err := p.Projects(ctx, token, "")
	if err != nil {
		t.Fatalf("%s Projects: %v", p.Name(), err)
	}
	if len(ps) == 0 {
		t.Skipf("%s: the token sees no projects", p.Name())
	}
	bs, err := p.Builds(ctx, token, ps[0].ID, 5)
	if err != nil {
		t.Fatalf("%s Builds for %s: %v", p.Name(), ps[0].Name, err)
	}
	t.Logf("%s: %d projects; %s has %d recent builds", p.Name(), len(ps), ps[0].Name, len(bs))
}

func TestRealHostNetlify(t *testing.T) { realHost(t, NewNetlify(""), "DEPLOY_NETLIFY_TOKEN") }
func TestRealHostVercel(t *testing.T)  { realHost(t, NewVercel(""), "DEPLOY_VERCEL_TOKEN") }
