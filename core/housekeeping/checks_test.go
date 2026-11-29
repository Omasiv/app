package housekeeping

import (
	"reflect"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/reader"
)

var now = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

func ago(d time.Duration) time.Time { return now.Add(-d) }

const day = 24 * time.Hour

func feed(id, title, url string) Feed {
	return Feed{
		Source: reader.Source{ID: id, Kind: "rss", URL: url, Title: title},
		State:  reader.SourceState{LastFetch: ago(time.Hour)},
	}
}

func findOne(t *testing.T, r Report, id string, kind Kind) Finding {
	t.Helper()
	for _, f := range r.Findings {
		if f.SourceID == id && f.Kind == kind {
			return f
		}
	}
	t.Fatalf("no %s finding for %s in %+v", kind, id, r.Findings)
	return Finding{}
}

func TestAnalyze_failing(t *testing.T) {
	tests := []struct {
		name      string
		since     time.Duration
		wantFind  bool
		failures  int
		status    int
		errorText string
	}{
		{"failing 20 days", 20 * day, true, 7, 503, "HTTP 503"},
		{"failing 5 days", 5 * day, false, 2, 500, "boom"},
		{"failing exactly 14 days", 14 * day, true, 3, 0, "timeout"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := feed("a", "A", "https://a.example/feed")
			since := ago(tc.since)
			f.State.FailingSince = since
			f.State.Failures = tc.failures
			f.State.ErrorStatus = tc.status
			f.State.LastError = tc.errorText
			f.State.LastFetch = ago(time.Hour)

			r := Analyze([]Feed{f}, DefaultParams(), now)
			if !tc.wantFind {
				for _, got := range r.Findings {
					if got.Kind == KindFailing {
						t.Fatalf("unexpected failing finding %+v", got)
					}
				}
				return
			}
			got := findOne(t, r, "a", KindFailing)
			if got.Evidence.FailingSince == nil || !got.Evidence.FailingSince.Equal(since) {
				t.Fatalf("FailingSince = %v, want %v", got.Evidence.FailingSince, since)
			}
			if got.Evidence.Failures != tc.failures || got.Evidence.Status != tc.status ||
				got.Evidence.Error != tc.errorText {
				t.Fatalf("evidence = %+v", got.Evidence)
			}
			if got.URL != "https://a.example/feed" || got.Title != "A" {
				t.Fatalf("finding = %+v", got)
			}
		})
	}
}

func TestAnalyze_moved(t *testing.T) {
	f := feed("m", "Moved", "https://old.example/feed")
	f.State.MovedTo = "https://new.example/feed"
	r := Analyze([]Feed{f}, DefaultParams(), now)
	got := findOne(t, r, "m", KindMoved)
	if got.URL != "https://old.example/feed" ||
		got.Evidence.MovedTo != "https://new.example/feed" {
		t.Fatalf("moved finding = %+v", got)
	}
}

func TestAnalyze_duplicateByAddress(t *testing.T) {
	a := feed("a", "One", "http://www.example.com/blog/")
	b := feed("b", "Two", "https://example.com/blog?utm_source=rss")
	c := feed("c", "Other", "https://example.com/other")
	r := Analyze([]Feed{a, b, c}, DefaultParams(), now)

	got1 := findOne(t, r, "a", KindDuplicate).Evidence.DuplicateOf
	if !reflect.DeepEqual(got1, []string{"b"}) {
		t.Fatalf("a DuplicateOf = %v", got1)
	}
	got2 := findOne(t, r, "b", KindDuplicate).Evidence.DuplicateOf
	if !reflect.DeepEqual(got2, []string{"a"}) {
		t.Fatalf("b DuplicateOf = %v", got2)
	}
	for _, f := range r.Findings {
		if f.SourceID == "c" {
			t.Fatalf("c should not be a duplicate: %+v", f)
		}
	}
}

func TestAnalyze_duplicateBySiteAndTitle(t *testing.T) {
	a := feed("a", "Field Notes", "https://example.com/feed.xml")
	a.Source.SiteURL = "https://example.com"
	b := feed("b", "field notes", "https://example.com/rss")
	b.Source.SiteURL = "https://example.com"
	c := feed("c", "Field Notes", "https://other.example/feed")
	r := Analyze([]Feed{a, b, c}, DefaultParams(), now)

	got3 := findOne(t, r, "a", KindDuplicate).Evidence.DuplicateOf
	if !reflect.DeepEqual(got3, []string{"b"}) {
		t.Fatalf("a DuplicateOf = %v", got3)
	}
	for _, f := range r.Findings {
		if f.SourceID == "c" && f.Kind == KindDuplicate {
			t.Fatalf("c has no shared site and should not be a duplicate")
		}
	}
}

func TestAnalyze_stale(t *testing.T) {
	old := feed("old", "Old", "https://old.example/feed")
	old.State.LastFetch = ago(time.Hour)
	old.Newest = ago(400 * day)

	fresh := feed("fresh", "Fresh", "https://fresh.example/feed")
	fresh.Newest = ago(30 * day)

	failing := feed("bad", "Bad", "https://bad.example/feed")
	failing.Newest = ago(400 * day)
	failing.State.LastError = "HTTP 410"
	failing.State.ErrorStatus = 410
	failing.State.FailingSince = ago(20 * day)
	failing.State.Failures = 4

	r := Analyze([]Feed{old, fresh, failing}, DefaultParams(), now)

	got := findOne(t, r, "old", KindStale)
	if got.Evidence.NewestPost == nil || !got.Evidence.NewestPost.Equal(old.Newest) {
		t.Fatalf("NewestPost = %v, want %v", got.Evidence.NewestPost, old.Newest)
	}
	for _, f := range r.Findings {
		if f.SourceID == "fresh" && f.Kind == KindStale {
			t.Fatalf("fresh feed reported stale")
		}
		if f.SourceID == "bad" && f.Kind == KindStale {
			t.Fatalf("failing feed also reported stale: %+v", f)
		}
	}
	findOne(t, r, "bad", KindFailing)
}

func TestAnalyze_neverFetchedIsQuiet(t *testing.T) {
	never := Feed{Source: reader.Source{
		ID: "n", Kind: "rss", URL: "https://new.example/feed", Title: "New",
	}}
	r := Analyze([]Feed{never}, DefaultParams(), now)
	if len(r.Findings) != 0 {
		t.Fatalf("never-fetched source reported: %+v", r.Findings)
	}
	if !r.OldestFetch.IsZero() {
		t.Fatalf("OldestFetch = %v, want zero", r.OldestFetch)
	}
}

func TestAnalyze_pausedFlagged(t *testing.T) {
	f := feed("p", "Paused", "https://p.example/feed")
	f.Source.Paused = true
	f.Newest = ago(400 * day)
	r := Analyze([]Feed{f}, DefaultParams(), now)
	got := findOne(t, r, "p", KindStale)
	if !got.Evidence.Paused {
		t.Fatalf("paused source finding not flagged: %+v", got)
	}
}

func TestAnalyze_oldestFetch(t *testing.T) {
	a := feed("a", "A", "https://a.example/feed")
	a.State.LastFetch = ago(3 * day)
	b := feed("b", "B", "https://b.example/feed")
	b.State.LastFetch = ago(day)
	c := Feed{
		Source: reader.Source{ID: "c", Kind: "rss", URL: "https://c.example/feed", Title: "C"},
	}
	r := Analyze([]Feed{b, c, a}, DefaultParams(), now)
	if !r.OldestFetch.Equal(ago(3 * day)) {
		t.Fatalf("OldestFetch = %v, want %v", r.OldestFetch, ago(3*day))
	}
	if !r.GeneratedAt.Equal(now) {
		t.Fatalf("GeneratedAt = %v", r.GeneratedAt)
	}
}

func TestAnalyze_stableOrder(t *testing.T) {
	bad := feed("z", "Zed", "https://z.example/feed")
	bad.State.LastError = "x"
	bad.State.FailingSince = ago(30 * day)
	moved := feed("a", "Alpha", "https://a.example/feed")
	moved.State.MovedTo = "https://a2.example/feed"
	r := Analyze([]Feed{bad, moved}, DefaultParams(), now)
	if len(r.Findings) != 2 || r.Findings[0].Kind != KindFailing ||
		r.Findings[1].Kind != KindMoved {
		t.Fatalf("order = %+v", r.Findings)
	}
}

func TestAnalyze_duplicateEvidence(t *testing.T) {
	a := feed("a", "One", "https://example.com/blog")
	a.Unread = 3
	a.Newest = ago(2 * day)
	b := feed("b", "Two", "https://www.example.com/blog/")
	b.Unread = 0
	r := Analyze([]Feed{a, b}, DefaultParams(), now)

	ea := findOne(t, r, "a", KindDuplicate).Evidence
	if ea.Unread != 3 || ea.NewestPost == nil || !ea.NewestPost.Equal(a.Newest) {
		t.Fatalf("a evidence = %+v", ea)
	}
	eb := findOne(t, r, "b", KindDuplicate).Evidence
	if eb.Unread != 0 || eb.NewestPost != nil {
		t.Fatalf("b evidence = %+v", eb)
	}
}
