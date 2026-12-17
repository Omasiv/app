package repo

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
)

// recorder collects the events an operation emits.
type recorder struct{ evs []Event }

func (r *recorder) OnEvent(e Event) { r.evs = append(r.evs, e) }

func TestProgressWriterParsesGitLines(t *testing.T) {
	rec := &recorder{}
	w := newProgressWriter(rec, "fetch")
	// Split across writes, as the transport delivers it, with \r between updates.
	for _, part := range []string{
		"Enumerating objects: 5, do", "ne.\rCounting objects: 100% (5/5), done.\n",
		"Receiving objects:  45% (9/20)\r",
		"no recognisable text\n",
	} {
		if _, err := w.Write([]byte(part)); err != nil {
			t.Fatal(err)
		}
	}
	want := []Event{
		{Operation: "fetch", Phase: "Enumerating objects", Done: 5},
		{Operation: "fetch", Phase: "Counting objects", Done: 5, Total: 5},
		{Operation: "fetch", Phase: "Receiving objects", Done: 9, Total: 20},
	}
	if !reflect.DeepEqual(rec.evs, want) {
		t.Fatalf("events:\n got %+v\nwant %+v", rec.evs, want)
	}
}

func TestProgressWriterIsNilWithoutSink(t *testing.T) {
	if newProgressWriter(nil, "clone") != nil {
		t.Fatal("a nil sink must give a nil writer, so go-git gets no progress")
	}
}

func TestCloneEmitsStartedAndFinished(t *testing.T) {
	srv := testgit.New(t)
	url := seedRemote(t, srv, "site", map[string]string{"omasiv.yml": siteYAML})
	rec := &recorder{}
	dir := filepath.Join(t.TempDir(), "clone.git")
	if _, err := Clone(context.Background(), url, dir, Options{Events: rec}); err != nil {
		t.Fatal(err)
	}
	if len(rec.evs) < 2 {
		t.Fatalf("want at least started and finished, got %+v", rec.evs)
	}
	first, last := rec.evs[0], rec.evs[len(rec.evs)-1]
	if first.Operation != "clone" || first.Phase != "started" {
		t.Fatalf("first event = %+v, want clone started", first)
	}
	if last.Operation != "clone" || last.Phase != "finished" {
		t.Fatalf("last event = %+v, want clone finished", last)
	}
}

func TestFailedCloneEmitsFailed(t *testing.T) {
	srv := testgit.New(t)
	url := seedRemote(t, srv, "site", map[string]string{"a.md": "A"})
	srv.RequireAuth("user", "pw") // no credential: the clone fails
	rec := &recorder{}
	_, err := Clone(context.Background(), url, filepath.Join(t.TempDir(), "x.git"), Options{Events: rec})
	if CodeOf(err) != CodeAuth {
		t.Fatalf("want CodeAuth, got %v", err)
	}
	last := rec.evs[len(rec.evs)-1]
	if last.Operation != "clone" || last.Phase != "failed" {
		t.Fatalf("last event = %+v, want clone failed", last)
	}
}
