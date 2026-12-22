package bridge

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/wire"
)

// roundTrip answers every request with one body.
type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestStandardSiteTurnsOnChangesChecksAndTurnsOff(t *testing.T) {
	dir, _, meta, creds := bskySite(t)
	var st wire.StandardSiteStatus
	mustValue(t, StandardSiteStatus(dir, "main", "omasiv", "", "", meta, creds), &st)
	if st.On || st.Suggestion.URL != "https://example.com" || len(st.Suggestion.Collections) != 1 ||
		st.Suggestion.Collections[0].Publish != "all" || st.Suggestion.Key != "atproto" {
		t.Fatalf("before = %+v", st)
	}
	in := `{"name":"My site","description":"Notes","url":"https://example.com","collections":[{"name":"posts","publish":"explicit","url":"/blog/{slug}/"}]}`
	r := StandardSiteSave(dir, "main", "omasiv", "", "", meta, creds, in, writeName, writeEmail)
	var saved wire.StandardSiteSaved
	mustValue(t, r, &saved)
	if saved.Settings.Publication == "" || saved.Metadata == "" || saved.Credentials == "" {
		t.Fatalf("saved = %+v", saved)
	}
	mustValue(t, StandardSiteStatus(dir, "main", "omasiv", "", "", saved.Metadata, saved.Credentials), &st)
	if !st.On || !st.SameAccount || st.Name != "My site" || st.Description != "Notes" ||
		st.Settings.Collections[0].Publish != "explicit" {
		t.Fatalf("on = %+v", st)
	}
	// A second save changes it.
	in = strings.Replace(in, `"Notes"`, `"Writing"`, 1)
	mustValue(t, StandardSiteSave(dir, "main", "omasiv", "", "", saved.Metadata, saved.Credentials, in, writeName, writeEmail), &saved)
	mustValue(t, StandardSiteStatus(dir, "main", "omasiv", "", "", saved.Metadata, saved.Credentials), &st)
	if st.Description != "Writing" {
		t.Fatalf("updated = %+v", st)
	}
	// The live check reads the deployed well-known file; no network here.
	prev := newStandardSiteHTTP
	newStandardSiteHTTP = func() *http.Client {
		return &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(st.Settings.Publication)), Request: r}, nil
		})}
	}
	t.Cleanup(func() { newStandardSiteHTTP = prev })
	var live wire.StandardSiteLive
	mustValue(t, StandardSiteCheckLive(dir, "main", "omasiv", "", ""), &live)
	if !live.OK || live.URL != "https://example.com/.well-known/site.standard.publication" {
		t.Fatalf("live = %+v", live)
	}
	if r := StandardSiteDisable(dir, "main", "omasiv", "", "", saved.Metadata, saved.Credentials, writeName, writeEmail); r.Code != "" {
		t.Fatalf("disable: %s (%s)", r.Code, r.Message)
	}
	mustValue(t, StandardSiteStatus(dir, "main", "omasiv", "", "", meta, creds), &st)
	if st.On {
		t.Fatalf("after = %+v", st)
	}
	if r := StandardSiteCheckLive(dir, "main", "omasiv", "", ""); r.Code != "featureOff" {
		t.Fatalf("check when off: code %q", r.Code)
	}
	if r := StandardSiteSave(dir, "main", "omasiv", "", "", "", "", in, writeName, writeEmail); r.Code != "signedOut" {
		t.Fatalf("signed out: code %q", r.Code)
	}
}
