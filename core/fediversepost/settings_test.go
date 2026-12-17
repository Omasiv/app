package fediversepost

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/schema"
)

func plain() map[string]string {
	return map[string]string{
		"omasiv.yml":             blogYAML,
		"content/posts/hello.md": hello,
	}
}

func postsOn(url string) schema.FediverseCollection {
	return schema.FediverseCollection{Post: schema.PostExplicit, URL: "/blog/{slug}/", Template: "{title} {url}"}
}

func TestSaveWritesTheSettingsOnceAndNotAgainWhenUnchanged(t *testing.T) {
	srv := testgit.New(t)
	url := seed(t, srv, plain())
	s := open(t, url)
	f := newFake(acct)
	in := SettingsInput{Acct: acct, Instance: "https://masto.example.com", URL: "https://example.com/",
		Collections: map[string]schema.FediverseCollection{"posts": postsOn(url)}}

	saved, err := SaveSettings(context.Background(), SettingsTarget{Site: s, Provider: f}, snap(t, s), in, author)
	if err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}
	if saved.Key != schema.DefaultFediverseKey || saved.URL != "https://example.com" || saved.Collections["posts"].Visibility != schema.VisibilityPublic {
		t.Fatalf("saved = %+v", saved)
	}
	if !strings.Contains(mainFile(t, s, schema.FediverseFile), "acct: "+acct) {
		t.Fatal("the settings file is not on the publish branch")
	}

	// The same settings again commit nothing: the revision the site reads does not move.
	s = open(t, url)
	before := snap(t, s).Rev
	if _, err := SaveSettings(context.Background(), SettingsTarget{Site: s, Provider: f}, snap(t, s), in, author); err != nil {
		t.Fatal(err)
	}
	if snap(t, s).Rev != before {
		t.Fatal("an unchanged save committed")
	}
}

func TestSaveRefusesAnotherAccountAndAClashingKey(t *testing.T) {
	srv := testgit.New(t)
	url := seed(t, srv, plain())
	s := open(t, url)
	ctx := context.Background()
	in := SettingsInput{Acct: acct, Instance: "https://masto.example.com", URL: "https://example.com",
		Collections: map[string]schema.FediverseCollection{"posts": postsOn(url)}}

	if _, err := SaveSettings(ctx, SettingsTarget{Site: s, Provider: newFake("bob@other.example")}, snap(t, s), in, author); !errors.Is(err, ErrWrongAccount) {
		t.Fatalf("another account = %v", err)
	}

	clash := in
	clash.Key = schema.DefaultBlueskyKey
	clash.Acct = acct
	// Bluesky's settings name the same key: the fediverse must not take it.
	files := plain()
	files[".omasiv/bluesky.yml"] = "did: " + fakeDID + "\nurl: https://example.com\n"
	s2 := open(t, seed(t, srv, files))
	if _, err := SaveSettings(ctx, SettingsTarget{Site: s2, Provider: newFake(acct)}, snap(t, s2), clash, author); err == nil ||
		!strings.Contains(err.Error(), "already the bluesky key") {
		t.Fatalf("a clashing key = %v", err)
	}
}

const fakeDID = "did:plc:abcdefghijklmnopqrstuvwx"

func TestTheKeyIsFixedOnceOn(t *testing.T) {
	srv := testgit.New(t)
	files := base() // fediverse is on, with the default key
	s := open(t, seed(t, srv, files))
	in := SettingsInput{Key: "other", Collections: map[string]schema.FediverseCollection{"posts": postsOn("")}}
	if _, err := SaveSettings(context.Background(), SettingsTarget{Site: s, Provider: newFake(acct)}, snap(t, s), in, author); err == nil ||
		!strings.Contains(err.Error(), "can't be changed") {
		t.Fatalf("a key change = %v", err)
	}
}

func TestDisableRemovesTheSettingsAndLeavesTheEntries(t *testing.T) {
	srv := testgit.New(t)
	url := seed(t, srv, base())
	s := open(t, url)
	ctx := context.Background()
	if err := DisableSettings(ctx, SettingsTarget{Site: s}, snap(t, s), author); err != nil {
		t.Fatalf("Disable: %v", err)
	}
	sn := snap(t, s)
	if st, _ := SiteStatus(sn); st.On {
		t.Fatal("the site is still on")
	}
	if !strings.Contains(mainFile(t, s, "content/posts/hello.md"), "Hello body") {
		t.Fatal("the entry was touched")
	}
	if err := DisableSettings(ctx, SettingsTarget{Site: s}, sn, author); !errors.Is(err, ErrSettingsOff) {
		t.Fatalf("second disable = %v", err)
	}
}

func TestSiteStatusSuggestsEveryCollectionOff(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, plain()))
	st, err := SiteStatus(snap(t, s))
	if err != nil {
		t.Fatal(err)
	}
	c := st.Suggestion.Collections["posts"]
	if st.On || c.Post != schema.PostOff || c.URL != "/posts/{slug}/" || st.Suggestion.Key != schema.DefaultFediverseKey {
		t.Fatalf("status = %+v", st)
	}
}
