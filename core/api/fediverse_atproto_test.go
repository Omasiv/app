package api

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/internal/fakemasto"
	"github.com/webxsid/pressroom/core/internal/fakepds"
	"github.com/webxsid/pressroom/core/schema"
)

type hostRouter func(*http.Request) (*http.Response, error)

func (f hostRouter) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// bothClient serves the fake Mastodon server and the fake PDS from one client.
func bothClient(f *fakemasto.Server, p *fakepds.Server) *http.Client {
	fc, pc := f.Client(), p.Client()
	return &http.Client{
		Transport: hostRouter(func(r *http.Request) (*http.Response, error) {
			if r.URL.Hostname() == fakemasto.Host {
				return fc.Transport.RoundTrip(r)
			}
			return pc.Transport.RoundTrip(r)
		}),
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func TestAtprotoCannotTakeTheFediverseKey(t *testing.T) {
	srv, url := seedFiles(t, contentFiles)
	f, pds := fakemasto.New(), fakepds.New()
	s, err := New(
		t.TempDir(),
		newFakeStore(),
		Options{HTTPClient: bothClient(f, pds), LookupTXT: pds.LookupTXT},
	)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	site, err := s.AddSite(ctx, url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	fx, ax := signInFediverse(t, s, f), signInAtproto(t, s, pds)
	if _, err := s.SaveFediverseSettings(ctx, site.ID, fediverseInput(fx)); err != nil {
		t.Fatal(err)
	}
	in := enableInput(ax)
	in.Key = "fediverse"
	if _, err := s.EnableAtproto(ctx, site.ID, in); err == nil ||
		!strings.Contains(err.Error(), "fediverse") {
		t.Fatalf(
			"enabling atproto with the fediverse key = %v, want a refusal naming fediverse",
			err,
		)
	}
	if onServer(t, srv, "main", schema.AtprotoFile) != "" ||
		len(pds.Records(collPublication)) != 0 {
		t.Fatal("a refused enable left files or records behind")
	}
	// A different key works, and then Update cannot move onto the fediverse key either.
	in.Key = "atproto"
	if _, err := s.EnableAtproto(ctx, site.ID, in); err != nil {
		t.Fatal(err)
	}
	in.Key = "fediverse"
	if _, err := s.UpdateAtproto(ctx, site.ID, in); err == nil {
		t.Fatal("updating atproto onto the fediverse key was accepted")
	}
	if st, _ := s.GetFediverseSettings(site.ID); !st.On || st.Problem != "" {
		t.Fatalf("fediverse settings were broken: %+v", st)
	}
}
