package bridge

import (
	"encoding/json"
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

// A session renews only once, so one that the read renewed must reach the app, also when the read then fails.
func TestStandardSiteStatusReturnsTheSessionItRenewed(t *testing.T) {
	dir, f, meta, creds := bskySite(t)
	in := `{"name":"My site","description":"","url":"https://example.com","collections":[{"name":"posts","publish":"all","url":"/blog/{slug}/"}]}`
	var saved wire.StandardSiteSaved
	mustValue(t, StandardSiteSave(dir, "main", "omasiv", "", "", meta, creds, in, writeName, writeEmail), &saved)
	var st wire.StandardSiteStatus
	meta, creds = saved.Metadata, saved.Credentials
	for _, name := range []string{"My site", ""} {
		f.ExpireToken()
		mustValue(t, StandardSiteStatus(dir, "main", "omasiv", "", "", meta, creds), &st)
		if st.Name != name || st.Credentials == "" || st.Credentials == creds {
			t.Fatalf("name %q, renewed %v", st.Name, st.Credentials != "" && st.Credentials != creds)
		}
		meta, creds = st.Metadata, st.Credentials
		f.DropRecords()
	}
}

// editAndSave changes hello's text into its draft, returning the draft's name.
func editAndSave(t *testing.T, dir, text string) string {
	t.Helper()
	var e wire.Entry
	mustValue(t, Entry(dir, "main", "omasiv", "", "", "posts", "content/posts/hello.md"), &e)
	return savedOf(t, SaveEntry(dir, "main", "omasiv", "", "", "posts", "content/posts/hello.md", e.Base, "{}", "", text, true,
		writeName, writeEmail)).Draft
}

func TestPublishRecordsEntriesOnStandardSite(t *testing.T) {
	dir, _, meta, creds := bskySite(t)
	in := `{"name":"My site","url":"https://example.com","collections":[{"name":"posts","publish":"all","url":"/blog/{slug}/"}]}`
	var saved wire.StandardSiteSaved
	mustValue(t, StandardSiteSave(dir, "main", "omasiv", "", "", meta, creds, in, writeName, writeEmail), &saved)
	meta, creds = saved.Metadata, saved.Credentials
	const hello = "content/posts/hello.md"

	// Signed in: the entry gets its link and its record.
	draft := editAndSave(t, dir, "First.\n")
	r := Publish(dir, "main", "omasiv", "", "", meta, creds, draft, "", "", "", writeName, writeEmail)
	if r.Code != "" {
		t.Fatalf("publish: %s (%s)", r.Code, r.Message)
	}
	var recs wire.PublishRecords
	if err := json.Unmarshal([]byte(r.DetailJSON), &recs); err != nil {
		t.Fatalf("detail %q: %v", r.DetailJSON, err)
	}
	if len(recs.Outcomes) != 1 || recs.Outcomes[0].State != "published" || recs.Outcomes[0].URI == "" || recs.Credentials == "" {
		t.Fatalf("records = %+v", recs)
	}
	meta, creds = recs.Metadata, recs.Credentials
	var e wire.StandardSiteEntry
	mustValue(t, StandardSiteEntry(dir, "main", "omasiv", "", "", "posts", hello), &e)
	if !e.On || !e.Included || e.URI != recs.Outcomes[0].URI || e.Mode != "all" {
		t.Fatalf("entry = %+v", e)
	}

	// Signed out: the entry publishes, and its record waits for a retry.
	draft = editAndSave(t, dir, "Second.\n")
	r = Publish(dir, "main", "omasiv", "", "", "", "", draft, "", "", "", writeName, writeEmail)
	if err := json.Unmarshal([]byte(r.DetailJSON), &recs); r.Code != "" || err != nil || recs.Outcomes[0].State != "signedOut" {
		t.Fatalf("signed out publish: %s %+v", r.Code, recs)
	}
	var chosen wire.StandardSiteChosen
	mustValue(t, StandardSiteChoose(dir, "main", "omasiv", "", "", meta, creds, "posts", hello, "retry", writeName, writeEmail), &chosen)
	if chosen.Outcome.State != "published" {
		t.Fatalf("retry = %+v", chosen)
	}

	// Left out: the choice is on the entry.
	mustValue(t, StandardSiteChoose(dir, "main", "omasiv", "", "", chosen.Metadata, chosen.Credentials, "posts", hello, "exclude", writeName, writeEmail), &chosen)
	mustValue(t, StandardSiteEntry(dir, "main", "omasiv", "", "", "posts", hello), &e)
	if e.Included {
		t.Fatalf("after leaving out = %+v", e)
	}
	if r := StandardSiteChoose(dir, "main", "omasiv", "", "", meta, creds, "posts", hello, "nonsense", writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("unknown change: code %q", r.Code)
	}
}

func TestPublishWithoutStandardSiteHasNoRecords(t *testing.T) {
	dir, _, _, _ := bskySite(t)
	r := Publish(dir, "main", "omasiv", "", "", "", "", editAndSave(t, dir, "Plain.\n"), "", "", "", writeName, writeEmail)
	if r.Code != "" || r.DetailJSON != "" {
		t.Fatalf("publish: code %q detail %q", r.Code, r.DetailJSON)
	}
}
