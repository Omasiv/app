package bluesky

import (
	"context"
	"errors"
	"testing"

	"github.com/Omasiv/app/core/internal/fakepds"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/schema"
)

// unposted is the blog with no Bluesky settings yet.
func unposted() map[string]string {
	files := base()
	delete(files, schemaBlueskyFile)
	return files
}

func TestSettingsTurnOnWithTheSessionAccount(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, unposted()))
	_, client, sess := signedIn(t)
	target := Target{Site: s, Client: client, Session: sess}

	st, err := SiteStatus(snap(t, s))
	if err != nil || st.On || st.Suggestion.Collections["posts"].Post != schema.PostOff {
		t.Fatalf("before = %+v (%v)", st, err)
	}

	got, err := Save(context.Background(), target, snap(t, s), SettingsInput{
		URL:         "https://example.com/",
		Collections: map[string]schema.BlueskyCollection{"posts": {Post: schema.PostExplicit, URL: "/blog/{slug}/", LinkCard: true}},
	}, author)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if got.DID != fakepds.DID || got.Key != schema.DefaultBlueskyKey || got.Collections["posts"].Post != schema.PostExplicit {
		t.Fatalf("saved = %+v", got)
	}
	after, err := SiteStatus(snap(t, s))
	if err != nil || !after.On || after.Settings.DID != fakepds.DID {
		t.Fatalf("after = %+v (%v)", after, err)
	}
}

func TestSettingsNeedASession(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, unposted()))
	_, err := Save(context.Background(), Target{Site: s}, snap(t, s), SettingsInput{URL: "https://example.com/"}, author)
	if !errors.Is(err, ErrSignedOut) {
		t.Fatalf("signed out = %v, want ErrSignedOut", err)
	}
}

func TestSettingsRejectWhatTheSiteCannotHold(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, unposted()))
	_, client, sess := signedIn(t)
	target := Target{Site: s, Client: client, Session: sess}

	bad := SettingsInput{URL: "https://example.com/",
		Collections: map[string]schema.BlueskyCollection{"posts": {Post: schema.PostExplicit, URL: "/blog/{slug}/", Template: "{nope}"}}}
	if _, err := Save(context.Background(), target, snap(t, s), bad, author); !errors.Is(err, ErrSettings) {
		t.Fatalf("bad template = %v, want ErrSettings", err)
	}
	noURL := SettingsInput{Collections: map[string]schema.BlueskyCollection{}}
	if _, err := Save(context.Background(), target, snap(t, s), noURL, author); !errors.Is(err, ErrSettings) {
		t.Fatalf("no address = %v, want ErrSettings", err)
	}
}

func TestKeyCannotChangeOnceOn(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, base()))
	_, client, sess := signedIn(t)
	target := Target{Site: s, Client: client, Session: sess}
	_, err := Save(context.Background(), target, snap(t, s), SettingsInput{Key: "other"}, author)
	if !errors.Is(err, ErrSettings) {
		t.Fatalf("key change = %v, want ErrSettings", err)
	}
}

func TestDisableTurnsCrossPostingOff(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, base()))
	_, client, sess := signedIn(t)
	target := Target{Site: s, Client: client, Session: sess}

	if err := Disable(context.Background(), target, snap(t, s), author); err != nil {
		t.Fatalf("Disable: %v", err)
	}
	if st, _ := SiteStatus(snap(t, s)); st.On {
		t.Fatal("still on after disable")
	}
	if err := Disable(context.Background(), target, snap(t, s), author); !errors.Is(err, ErrOff) {
		t.Fatalf("disabling again = %v, want ErrOff", err)
	}
}
