package api

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/internal/fakepds"
	"github.com/webxsid/pressroom/core/internal/testgit"
	"github.com/webxsid/pressroom/core/schema"
)

// atprotoSite is the content site on a Service signed in to the fake PDS.
func atprotoSite(
	t *testing.T,
) (*testgit.Server, *fakepds.Server, *Service, SiteSummary, AtprotoIdentity) {
	t.Helper()
	srv, url := seedFiles(t, contentFiles)
	pds := fakepds.New()
	s := atprotoService(t, pds, t.TempDir(), newFakeStore())
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	return srv, pds, s, site, signInAtproto(t, s, pds)
}

func enableInput(x AtprotoIdentity) AtprotoSettingsInput {
	return AtprotoSettingsInput{
		IdentityID: x.ID, URL: "https://blog.example.com/", Name: "My blog",
		Collections: map[string]schema.AtprotoCollection{
			"posts": {Publish: schema.PublishAll, URL: "/posts/{slug}/"},
		},
	}
}

func TestEnableAtproto(t *testing.T) {
	srv, pds, s, site, x := atprotoSite(t)
	ctx := context.Background()
	st, err := s.AtprotoStatus(context.Background(), site.ID)
	if err != nil || st.Settings != nil ||
		st.Suggestion.Collections["posts"].URL != "/posts/{slug}/" {
		t.Fatalf("status off: %+v, %v", st, err)
	}
	st, err = s.EnableAtproto(ctx, site.ID, enableInput(x))
	if err != nil {
		t.Fatal(err)
	}
	a := st.Settings
	if a == nil || a.DID != fakepds.DID || a.URL != "https://blog.example.com" ||
		st.IdentityID != x.ID {
		t.Fatalf("settings = %+v", st)
	}
	var rec map[string]any
	_ = json.Unmarshal(pds.Record(a.Publication), &rec)
	if rec["name"] != "My blog" || rec["url"] != "https://blog.example.com" {
		t.Fatalf("publication record = %v", rec)
	}
	pushHeld(t, s, site.ID)
	if got := onServer(t, srv, "main", a.WellKnown); got != a.Publication {
		t.Fatalf("well-known file = %q", got)
	}
	if !strings.Contains(onServer(t, srv, "main", schema.AtprotoFile), "did: "+fakepds.DID) {
		t.Fatal("settings not committed")
	}
	if err := s.RemoveAtproto(x.ID); !errors.Is(err, ErrAtprotoInUse) {
		t.Fatalf("remove while used: %v", err)
	}
	if _, err := s.EnableAtproto(ctx, site.ID, enableInput(x)); err == nil {
		t.Fatal("enabled twice")
	}

	in := enableInput(x)
	in.Name = "Renamed"
	if _, err := s.UpdateAtproto(ctx, site.ID, in); err != nil {
		t.Fatal(err)
	}
	_ = json.Unmarshal(pds.Record(a.Publication), &rec)
	if rec["name"] != "Renamed" || len(pds.Records(collPublication)) != 1 {
		t.Fatalf("after update: %v", rec)
	}

	live, err := s.CheckAtprotoLive(ctx, site.ID)
	if err != nil || live.OK ||
		live.URL != "https://blog.example.com/.well-known/site.standard.publication" {
		t.Fatalf("live = %+v, %v", live, err)
	}

	if err := s.DisableAtproto(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	pushHeld(t, s, site.ID)
	if onServer(t, srv, "main", schema.AtprotoFile) != "" ||
		onServer(t, srv, "main", a.WellKnown) != "" ||
		len(pds.Records(collPublication)) != 0 {
		t.Fatal("not turned off")
	}
	if err := s.RemoveAtproto(x.ID); err != nil {
		t.Fatalf("remove after turning off: %v", err)
	}
}

func TestEnableAtprotoRejectsBadInput(t *testing.T) {
	_, pds, s, site, x := atprotoSite(t)
	in := enableInput(x)
	in.Collections["nope"] = schema.AtprotoCollection{Publish: "all", URL: "/x/{slug}/"}
	if _, err := s.EnableAtproto(context.Background(), site.ID, in); !errors.Is(
		err,
		schema.ErrConfig,
	) {
		t.Fatalf("err = %v", err)
	}
	if n := pds.Calls("com.atproto.repo.putRecord"); n != 0 {
		t.Fatalf("bad input reached the PDS (%d calls)", n)
	}
	pds.FailNext("com.atproto.repo.putRecord", 1)
	if _, err := s.EnableAtproto(context.Background(), site.ID, enableInput(x)); err == nil {
		t.Fatal("PDS failure ignored")
	}
	if st, _ := s.AtprotoStatus(context.Background(), site.ID); st.Settings != nil {
		t.Fatal("settings committed without a record")
	}
}
