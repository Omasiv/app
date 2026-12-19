package reader

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRefreshAppliesFirstPostLimitAfterFailureAndOnLaterChanges(t *testing.T) {
	fail := true
	items := 22
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if fail {
			fail = false
			http.Error(w, "try again", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = fmt.Fprint(w, `<rss version="2.0"><channel><title>Notes</title>`)
		for i := items; i > 0; i-- {
			date := time.Date(2026, 11, i, 12, 0, 0, 0, time.UTC).Format(time.RFC1123Z)
			_, _ = fmt.Fprintf(
				w,
				`<item><title>Post %02d</title><guid>post-%02d</guid><link>https://example.test/%02d</link><pubDate>%s</pubDate></item>`,
				i,
				i,
				i,
				date,
			)
		}
		_, _ = fmt.Fprint(w, `</channel></rss>`)
	}))
	defer srv.Close()

	st := NewStore(t.TempDir())
	source := NewSource(KindFeed, srv.URL, "Notes")
	fetcher := &Fetcher{Client: srv.Client()}
	now := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)

	if out := Refresh(context.Background(), st, fetcher, []Source{source}, 1, now); out[0].Err == nil {
		t.Fatal("first refresh succeeded, want temporary failure")
	}
	if state, _ := st.State(source.ID); !state.LastFetch.IsZero() {
		t.Fatalf("failed fetch set LastFetch = %v", state.LastFetch)
	}

	if out := Refresh(context.Background(), st, fetcher, []Source{source}, 1, now.Add(time.Minute)); out[0].Err != nil {
		t.Fatalf("first successful refresh = %v", out[0].Err)
	}
	stored, err := st.Items(source.ID)
	if err != nil || len(stored) != FirstPosts {
		t.Fatalf("first successful refresh stored %d posts, err %v", len(stored), err)
	}

	items++
	if out := Refresh(context.Background(), st, fetcher, []Source{source}, 1, now.Add(2*time.Minute)); out[0].Err != nil {
		t.Fatalf("changed refresh = %v", out[0].Err)
	}
	stored, err = st.Items(source.ID)
	if err != nil || len(stored) != FirstPosts+1 {
		t.Fatalf("changed refresh stored %d posts, err %v", len(stored), err)
	}
	for _, item := range stored {
		if strings.HasSuffix(item.URL, "/01") || strings.HasSuffix(item.URL, "/02") {
			t.Errorf("old back-catalogue post returned after feed changed: %s", item.URL)
		}
	}
}

func TestRefresh_recordsFailingSince(t *testing.T) {
	fail := true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if fail {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = fmt.Fprint(w, `<rss version="2.0"><channel><title>Notes</title>`+
			`<item><title>One</title><guid>one</guid><link>https://example.test/1</link>`+
			`<pubDate>Mon, 02 Nov 2026 12:00:00 +0000</pubDate></item></channel></rss>`)
	}))
	defer srv.Close()

	st := NewStore(t.TempDir())
	source := NewSource(KindFeed, srv.URL, "Notes")
	fetcher := &Fetcher{Client: srv.Client()}
	t1 := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)
	t2 := t1.Add(time.Hour)

	Refresh(context.Background(), st, fetcher, []Source{source}, 1, t1)
	Refresh(context.Background(), st, fetcher, []Source{source}, 1, t2)
	state, err := st.State(source.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !state.FailingSince.Equal(t1) || state.Failures != 2 {
		t.Fatalf(
			"after two failures: FailingSince = %v, Failures = %d",
			state.FailingSince,
			state.Failures,
		)
	}

	fail = false
	recovered := Refresh(context.Background(), st, fetcher, []Source{source}, 1, t2.Add(time.Hour))
	if out := recovered; out[0].Err != nil {
		t.Fatalf("refresh after recovery = %v", out[0].Err)
	}
	state, _ = st.State(source.ID)
	if !state.FailingSince.IsZero() || state.Failures != 0 || state.LastError != "" {
		t.Fatalf("after success: %+v", state)
	}
}

// A failed fetch whose failure can't be recorded must say so: the outcome carries both errors, not just the fetch one.
func TestRefresh_reportsAFailureToRecordAFailedFetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "down", http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	dir := t.TempDir()
	st := NewStore(dir)
	source := NewSource(KindFeed, srv.URL, "Notes")
	// The state file must exist and be readable, so the read succeeds; then the directory is made read-only, so the
	// write that records the failure fails.
	if err := os.WriteFile(filepath.Join(dir, "state.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })

	out := Refresh(context.Background(), st, &Fetcher{Client: srv.Client()}, []Source{source}, 1, time.Now())
	if out[0].Err == nil {
		t.Fatal("expected an error")
	}
	var se *StatusError
	if !errors.As(out[0].Err, &se) || se.Code != http.StatusServiceUnavailable {
		t.Fatalf("fetch error lost: %v", out[0].Err)
	}
	if !strings.Contains(out[0].Err.Error(), "could not record") {
		t.Fatalf("write failure not reported: %v", out[0].Err)
	}
}
