package bridge

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Omasiv/app/core/internal/fakepds"
	"github.com/Omasiv/app/core/wire"
)

func TestReaderFollowsWithABlueskyAccount(t *testing.T) {
	f := fakepds.New()
	useFakePDS(t, f)
	_, in := signInBluesky(t, f)
	dataDir := t.TempDir()
	mustValue(t, ReaderRepoCreate(dataDir), &wire.ReaderRepo{})
	var src wire.ReaderSource
	mustValue(t, ReaderAddSource(dataDir, "bluesky-following", "at://"+fakepds.DID, "@alice.example.com", ""), &src)

	// The permission is missing, which a new sign-in gives.
	var got wire.ReaderFollowing
	mustValue(t, ReaderRefreshFollowing(dataDir, src.ID, in.Metadata, in.Credentials), &got)
	if !got.SignIn || got.Outcome.Error == "" {
		t.Fatalf("without the permission: %+v", got)
	}

	f.Timeline = `{"feed":[{"post":{"uri":"at://did:plc:bo/app.bsky.feed.post/1","author":{"did":"did:plc:bo","handle":"bo.example"},"record":{"text":"Hi","createdAt":"2026-12-20T07:00:00Z"}}}]}`
	f.ExpireToken()
	account, secret := got.Account, got.Secret
	mustValue(t, ReaderRefreshFollowing(dataDir, src.ID, account, secret), &got)
	if got.SignIn || got.Outcome.Error != "" || got.Outcome.Added != 1 {
		t.Fatalf("refresh: %+v", got)
	}
	if got.Secret == secret || got.Secret == "" {
		t.Fatal("the renewed session did not come back, so the next refresh would be signed out")
	}
	mustValue(t, ReaderRefreshFollowing(dataDir, src.ID, got.Account, got.Secret), &got)
	if got.Outcome.Error != "" {
		t.Fatalf("with the renewed session: %+v", got)
	}

	// Neither refreshing everything nor naming it asks without the account.
	for _, ids := range []string{"", encode([]string{src.ID})} {
		var outcomes []wire.ReaderOutcome
		mustValue(t, ReaderRefresh(dataDir, ids), &outcomes)
		if len(outcomes) != 0 {
			t.Fatalf("refresh %q: %+v", ids, outcomes)
		}
	}
	if r := ReaderRefreshFollowing(dataDir, "gone", account, secret); r.Code != "notFound" {
		t.Fatalf("an unknown id: %q", r.Code)
	}
}

func TestReaderSendsAFediverseTokenToItsOwnServerOnly(t *testing.T) {
	asked := 0
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Query().Get("max_id") != "" {
			_, _ = fmt.Fprint(w, `[]`)
			return
		}
		_, _ = fmt.Fprint(w, `[{"id":"1","uri":"u1","url":"https://a.example/1","created_at":"2026-12-20T07:00:00Z","account":{"acct":"bo"},"content":"<p>Hi</p>"}]`)
	}))
	t.Cleanup(ts.Close)
	prev := newFediverseHTTP
	newFediverseHTTP = ts.Client
	t.Cleanup(func() { newFediverseHTTP = prev })

	dataDir := t.TempDir()
	mustValue(t, ReaderRepoCreate(dataDir), &wire.ReaderRepo{})
	var src wire.ReaderSource
	mustValue(t, ReaderAddSource(dataDir, "fediverse-following", ts.URL+"/@sid", "@sid", ""), &src)
	for _, wrong := range [][2]string{{"https://other.example", "tok"}, {"", "tok"}, {ts.URL, ""}} {
		if r := ReaderRefreshFollowing(dataDir, src.ID, wrong[0], wrong[1]); r.Code != "invalid" || asked != 0 {
			t.Fatalf("%v: %q after %d requests", wrong, r.Code, asked)
		}
	}
	var got wire.ReaderFollowing
	mustValue(t, ReaderRefreshFollowing(dataDir, src.ID, ts.URL, "old"), &got)
	if !got.SignIn || got.Secret != "" {
		t.Fatalf("a refused token: %+v", got)
	}
	mustValue(t, ReaderRefreshFollowing(dataDir, src.ID, ts.URL, "tok"), &got)
	if got.SignIn || got.Outcome.Added != 1 {
		t.Fatalf("refresh: %+v", got)
	}
}
