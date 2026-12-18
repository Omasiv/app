package explore

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Omasiv/app/core/atproto"
)

type fakeResolver map[string]string // did → pds

func (f fakeResolver) ResolveDID(_ context.Context, did string) (atproto.Identity, error) {
	if p, ok := f[did]; ok {
		return atproto.Identity{DID: did, PDS: p}, nil
	}
	return atproto.Identity{}, errors.New("unknown")
}

func TestDirectoryPage(t *testing.T) {
	pds := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		did := r.URL.Query().Get("repo")
		pub := func(rkey, name string, flag string) string {
			return fmt.Sprintf(
				`{"uri":"at://%s/site.standard.publication/%s","value":{"name":%q,"description":"d","url":"https://%s.example","preferences":%s}}`,
				did,
				rkey,
				name,
				rkey,
				flag,
			)
		}
		switch did {
		case "did:a":
			_, _ = fmt.Fprintf(
				w,
				`{"records":[%s,%s,%s,%s]}`,
				pub("1", "Listed", `{"showInDiscover":true}`),
				pub("2", "Hidden", `{"showInDiscover":false}`),
				pub("3", "NoFlag", `{}`),
				pub("4", " ", `{"showInDiscover":true}`),
			)
		case "did:b":
			_, _ = fmt.Fprintf(w, `{"records":[%s]}`, pub("9", "Other", `{"showInDiscover":true}`))
		}
	}))
	defer pds.Close()
	relay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("collection") != "site.standard.publication" {
			http.Error(w, "bad", 400)
			return
		}
		if r.URL.Query().Get("cursor") == "next" {
			_, _ = fmt.Fprint(w, `{"repos":[]}`)
			return
		}
		_, _ = fmt.Fprint(
			w,
			`{"cursor":"next","repos":[{"did":"did:a"},{"did":"did:gone"},{"did":"did:b"}]}`,
		)
	}))
	defer relay.Close()
	d := &Directory{Relay: relay.URL, Resolver: fakeResolver{"did:a": pds.URL, "did:b": pds.URL}}

	pubs, next, err := d.Page(context.Background(), "")
	if err != nil || next != "next" || len(pubs) != 2 {
		t.Fatalf("page: %+v %q %v", pubs, next, err)
	}
	if pubs[0].Name != "Listed" || pubs[0].Address != "at://did:a/site.standard.publication/1" ||
		pubs[0].SiteURL != "https://1.example" ||
		pubs[1].Name != "Other" {
		t.Fatalf("pubs %+v", pubs)
	}
	if rest, next, err := d.Page(context.Background(), "next"); err != nil || len(rest) != 0 ||
		next != "" {
		t.Fatalf("end: %+v %q %v", rest, next, err)
	}
}

func TestDirectoryRelayDown(t *testing.T) {
	relay := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "no", http.StatusServiceUnavailable) }),
	)
	defer relay.Close()
	if _, _, err := (&Directory{Relay: relay.URL}).Page(context.Background(), ""); err == nil {
		t.Fatal("want error")
	}
}
