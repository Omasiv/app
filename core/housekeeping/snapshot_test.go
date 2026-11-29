package housekeeping

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/internal/testgit"
	"github.com/webxsid/pressroom/core/reader"
)

func gitCLI(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// readerFixture sets up a data dir with a Reader repository setting and a clone holding an
// OPML with two feeds. It returns the dir and the subscribed sources.
func readerFixture(t *testing.T) (string, []reader.Source) {
	t.Helper()
	srv := testgit.New(t)
	url := srv.InitBare("reader")
	var buf bytes.Buffer
	err := reader.WriteOPML(&buf, "Subscriptions", []reader.Source{
		{Kind: reader.KindFeed, URL: "https://a.example/feed", Title: "A"},
		{Kind: reader.KindFeed, URL: "https://b.example/feed", Title: "B"},
	})
	if err != nil {
		t.Fatal(err)
	}
	w := t.TempDir()
	gitCLI(t, w, "clone", url, ".")
	if err := os.WriteFile(filepath.Join(w, "subscriptions.opml"), buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCLI(t, w, "add", ".")
	gitCLI(t, w, "commit", "-m", "seed")
	gitCLI(t, w, "push", "origin", "HEAD:main")

	dataDir := t.TempDir()
	rdir := filepath.Join(dataDir, "reader")
	_, err = gitsync.Clone(context.Background(), filepath.Join(rdir, "repo"), gitsync.Options{
		URL: url, Branch: "main", DraftPrefix: "cms", BlobLimit: 1 << 10,
	})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}
	setting, _ := json.Marshal(map[string]any{"repoURL": url, "branch": "main"})
	if err := os.WriteFile(filepath.Join(rdir, "repo.json"), setting, 0o600); err != nil {
		t.Fatal(err)
	}
	srcs, err := reader.ReadOPML(bytes.NewReader(buf.Bytes()))
	if err != nil || len(srcs) != 2 {
		t.Fatalf("ReadOPML = %v, %v", srcs, err)
	}
	return dataDir, srcs
}

func treeSnapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		out[p] = fmt.Sprintf("%d/%s", info.Size(), info.ModTime())
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestLoadFeeds_readsSubscriptionsAndState(t *testing.T) {
	dataDir, srcs := readerFixture(t)
	st := reader.NewStore(filepath.Join(dataDir, "reader"))
	fetched := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	if err := st.SetState(srcs[0].ID, reader.SourceState{LastFetch: fetched, Failures: 2}); err != nil {
		t.Fatal(err)
	}
	items := []reader.Item{
		{ID: "1", SourceID: srcs[0].ID, Title: "old", Published: fetched.Add(-48 * time.Hour)},
		{ID: "2", SourceID: srcs[0].ID, Title: "new", Published: fetched.Add(-24 * time.Hour)},
	}
	if _, err := st.Merge(srcs[0].ID, items); err != nil {
		t.Fatal(err)
	}
	if err := st.MarkRead(items[1]); err != nil {
		t.Fatal(err)
	}
	wantUnread, err := st.Unread(srcs[0].ID)
	if err != nil {
		t.Fatal(err)
	}

	got, err := LoadFeeds(dataDir)
	if err != nil {
		t.Fatalf("LoadFeeds: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d feeds, want 2", len(got))
	}
	a := got[0]
	if a.Source.URL != "https://a.example/feed" || a.State.Failures != 2 ||
		!a.State.LastFetch.Equal(fetched) {
		t.Fatalf("feed a = %+v", a)
	}
	if !a.Newest.Equal(items[1].Published) || a.Unread != wantUnread {
		t.Fatalf("a.Newest = %v, Unread = %d (want %d)", a.Newest, a.Unread, wantUnread)
	}
}

func TestLoadFeeds_missingStateIsUnknown(t *testing.T) {
	dataDir, _ := readerFixture(t)
	got, err := LoadFeeds(dataDir)
	if err != nil {
		t.Fatalf("LoadFeeds: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d feeds", len(got))
	}
	for _, f := range got {
		if !reflect.DeepEqual(f.State, reader.SourceState{}) || f.Unread != 0 ||
			!f.Newest.IsZero() {
			t.Fatalf("feed %q should be unknown: %+v", f.Source.Title, f)
		}
	}
}

func TestLoadFeeds_noRepo(t *testing.T) {
	got, err := LoadFeeds(t.TempDir())
	if err != nil || len(got) != 0 {
		t.Fatalf("LoadFeeds = %v, %v; want empty, nil", got, err)
	}
}

func TestLoadFeeds_writesNothing(t *testing.T) {
	dataDir, srcs := readerFixture(t)
	st := reader.NewStore(filepath.Join(dataDir, "reader"))
	if _, err := st.Merge(srcs[0].ID, []reader.Item{
		{ID: "1", SourceID: srcs[0].ID, Published: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
	}); err != nil {
		t.Fatal(err)
	}
	before := treeSnapshot(t, dataDir)
	if _, err := LoadFeeds(dataDir); err != nil {
		t.Fatal(err)
	}
	if after := treeSnapshot(t, dataDir); !reflect.DeepEqual(before, after) {
		t.Fatal("LoadFeeds changed the data dir")
	}
}
