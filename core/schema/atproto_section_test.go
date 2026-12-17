package schema

import (
	"strings"
	"testing"
	"testing/fstest"
)

const atprotoOK = "did: " + bskyDID + "\npublication: at://" + bskyDID + "/site.standard.publication/3kpub\nurl: https://example.com\ncollections:\n  posts:\n    publish: all\n    url: /blog/{slug}/\n"

func TestLoadReadsTheAtprotoSection(t *testing.T) {
	site := bskySite("")
	site[".omasiv/atproto.yml"] = &fstest.MapFile{Data: []byte(atprotoOK)}
	s, err := Load(site)
	if err != nil {
		t.Fatal(err)
	}
	if s.Atproto == nil || s.Atproto.Key != "atproto" || s.Atproto.URL != "https://example.com" {
		t.Fatalf("atproto = %+v, error %q", s.Atproto, s.AtprotoError)
	}
	if got := s.CrossKeys()["atproto"]; got != "atproto" {
		t.Fatalf("CrossKeys = %v", s.CrossKeys())
	}
}

func TestInvalidAtprotoIsReportedNotFatal(t *testing.T) {
	site := bskySite("")
	site[".omasiv/atproto.yml"] = &fstest.MapFile{Data: []byte(strings.Replace(atprotoOK, "https://", "http://", 1))}
	s, err := Load(site)
	if err != nil {
		t.Fatalf("an invalid atproto file stopped the load: %v", err)
	}
	if s.Atproto != nil || s.AtprotoError == "" {
		t.Fatalf("atproto = %+v, error %q", s.Atproto, s.AtprotoError)
	}
}

func TestOneOfTwoFeaturesSharingAKeyIsDropped(t *testing.T) {
	site := bskySite("did: " + bskyDID + "\nurl: https://example.com\nkey: atproto\n")
	site[".omasiv/atproto.yml"] = &fstest.MapFile{Data: []byte(atprotoOK)}
	s, err := Load(site)
	if err != nil {
		t.Fatal(err)
	}
	// atproto claims its key first; bluesky is the one refused.
	if s.Atproto == nil || s.Bluesky != nil || !strings.Contains(s.BlueskyError, `"atproto" is already`) {
		t.Fatalf("atproto %v, bluesky %+v, error %q", s.Atproto != nil, s.Bluesky, s.BlueskyError)
	}
}
