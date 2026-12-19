package bridge

import (
	"encoding/json"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/internal/fakepds"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

// signInBluesky runs the whole sign-in against the fake PDS: start, the browser approval, and finish.
func signInBluesky(t *testing.T, f *fakepds.Server) (wire.BlueskySignInStart, wire.BlueskySignedIn) {
	t.Helper()
	var start wire.BlueskySignInStart
	mustValue(t, BlueskyBeginSignIn(fakepds.Handle, fakepds.Redirect), &start)
	code, state, iss, err := f.Approve(start.AuthorizeURL)
	if err != nil {
		t.Fatal(err)
	}
	var in wire.BlueskySignedIn
	mustValue(t, BlueskyFinishSignIn(start.Pending, code, state, iss, ""), &in)
	return start, in
}

func TestBlueskySignInReturnsTheAccountThatCanPost(t *testing.T) {
	f := fakepds.New()
	useFakePDS(t, f)
	start, in := signInBluesky(t, f)
	if start.AuthorizeURL == "" || start.Pending == "" {
		t.Fatalf("start = %+v", start)
	}
	if start.DID != fakepds.DID || in.DID != fakepds.DID || in.Metadata == "" || in.Credentials == "" {
		t.Fatalf("start = %+v, signed in = %+v", start, in)
	}

	// The account the sign-in returned posts, with nothing else from the sign-in.
	files := readFiles()
	files[".omasiv/bluesky.yml"] = &fstest.MapFile{Data: []byte(bskyFile)}
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, files))
	r := BlueskyPost(dir, "main", "omasiv", "", "", in.Metadata, in.Credentials, "posts", helloPath, "Hello", true, false, writeName, writeEmail)
	if r.Code != "" {
		t.Fatalf("post with the signed-in account: %s %s", r.Code, r.Message)
	}
}

func TestBlueskySignInRefusesAStateThatDiffers(t *testing.T) {
	f := fakepds.New()
	useFakePDS(t, f)
	var start wire.BlueskySignInStart
	mustValue(t, BlueskyBeginSignIn(fakepds.Handle, fakepds.Redirect), &start)
	code, _, iss, err := f.Approve(start.AuthorizeURL)
	if err != nil {
		t.Fatal(err)
	}
	if r := BlueskyFinishSignIn(start.Pending, code, "forged-state", iss, ""); r.Code == "" {
		t.Fatal("a forged state signed in")
	}
}

func TestBlueskySignInWithAGarbledPendingIsInvalid(t *testing.T) {
	f := fakepds.New()
	useFakePDS(t, f)
	if r := BlueskyFinishSignIn("not a sign-in", "code", "state", "iss", ""); r.Code != "invalid" {
		t.Fatalf("code = %q (%s), want invalid", r.Code, r.Message)
	}
}

func TestBlueskySignInDeclinedByTheUserFails(t *testing.T) {
	f := fakepds.New()
	useFakePDS(t, f)
	var start wire.BlueskySignInStart
	mustValue(t, BlueskyBeginSignIn(fakepds.Handle, fakepds.Redirect), &start)
	if r := BlueskyFinishSignIn(start.Pending, "", "", "", "access_denied"); r.Code == "" {
		t.Fatal("a declined sign-in signed in")
	}
}

func TestBlueskySignInForAnUnknownHandleFails(t *testing.T) {
	f := fakepds.New()
	useFakePDS(t, f)
	if r := BlueskyBeginSignIn("nobody.invalid", fakepds.Redirect); r.Code == "" {
		t.Fatal("an unknown handle began a sign-in")
	}
}

func TestBlueskySignInWithTheAppsAddress(t *testing.T) {
	f := fakepds.New()
	useFakePDS(t, f)
	var start wire.BlueskySignInStart
	mustValue(t, BlueskyBeginSignIn(fakepds.Handle, atproto.AppRedirect), &start)
	if !strings.Contains(start.AuthorizeURL, url.QueryEscape(atproto.HostedClientID)) {
		t.Fatalf("authorize page = %s", start.AuthorizeURL)
	}
	code, state, iss, err := f.Approve(start.AuthorizeURL)
	if err != nil {
		t.Fatal(err)
	}
	var in wire.BlueskySignedIn
	mustValue(t, BlueskyFinishSignIn(start.Pending, code, state, iss, ""), &in)
	if !strings.Contains(in.Metadata, atproto.HostedClientID) {
		t.Errorf("the session does not name the hosted client: %s", in.Metadata)
	}
}

// A request may ask only for scopes the hosted file lists.
func TestBlueskyScopesAreInTheClientFile(t *testing.T) {
	data, err := os.ReadFile("../../site/public/oauth/client-metadata.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Scope string `json:"scope"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	for _, s := range strings.Fields(blueskyScopes) {
		if !slices.Contains(strings.Fields(file.Scope), s) {
			t.Errorf("the file does not list %q", s)
		}
	}
}
