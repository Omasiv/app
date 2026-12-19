package subscriptions

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/account"
	"github.com/Omasiv/app/core/filesync"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/reader"
	"github.com/Omasiv/app/core/repo"
)

// twoReaders makes the Reader repository on device A, attaches it to a bare remote, and sets it up on device B.
func twoReaders(t *testing.T) (a, b *repo.Repo) {
	t.Helper()
	srv := testgit.New(t)
	url := srv.InitBare("reader")
	ctx := context.Background()
	dirA, dirB := t.TempDir(), t.TempDir()
	empty, err := reader.EncodeSubscriptions(nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Slot(dirA).Create(map[string][]byte{reader.SubscriptionsFile: empty}, "Start the reader", repo.Signature{Name: "omasiv", When: t0}); err != nil {
		t.Fatal(err)
	}
	if _, err := Slot(dirA).Attach(ctx, url, "acct", repo.Options{}); err != nil {
		t.Fatal(err)
	}
	if _, err := Slot(dirB).Set(ctx, url, Branch, "acct", repo.Options{}); err != nil {
		t.Fatal(err)
	}
	a, err = Open(dirA, repo.Options{})
	if err != nil {
		t.Fatal(err)
	}
	b, err = Open(dirB, repo.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return a, b
}

// subscribe adds one feed to r's subscriptions as one local change.
func subscribe(t *testing.T, r *repo.Repo, url string) {
	t.Helper()
	err := Change(context.Background(), r, "Subscribe", t0, func(cur []reader.Source) ([]reader.Source, error) {
		next, _, err := reader.Subscribe(cur, reader.KindFeed, url, "", "")
		return next, err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func mustSync(t *testing.T, r *repo.Repo) filesync.Result {
	t.Helper()
	res, err := Sync(context.Background(), r, t0)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func urls(t *testing.T, r *repo.Repo) []string {
	t.Helper()
	list, err := Load(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, 0, len(list))
	for _, s := range list {
		out = append(out, s.URL)
	}
	return out
}

func TestSubscriptionCarriesBetweenDevices(t *testing.T) {
	a, b := twoReaders(t)
	subscribe(t, a, "https://a.example/feed.xml")
	if res := mustSync(t, a); !res.Synced || res.Pending != 0 {
		t.Fatalf("a sync = %+v", res)
	}
	if res := mustSync(t, b); !res.Synced {
		t.Fatalf("b sync = %+v", res)
	}
	if got := urls(t, b); len(got) != 1 || got[0] != "https://a.example/feed.xml" {
		t.Fatalf("b has %v", got)
	}
	subscribe(t, b, "https://b.example/feed.xml")
	mustSync(t, b)
	mustSync(t, a)
	if got := urls(t, a); len(got) != 2 {
		t.Fatalf("a has %v, want both feeds", got)
	}
}

func TestClashPushesNothingAndResolveTakesASide(t *testing.T) {
	a, b := twoReaders(t)
	subscribe(t, a, "https://a.example/feed.xml")
	mustSync(t, a)
	mustSync(t, b)

	subscribe(t, a, "https://local.example/feed.xml")
	subscribe(t, b, "https://remote.example/feed.xml")
	mustSync(t, b)

	res := mustSync(t, a)
	if res.Synced || len(res.Conflicts) != 1 || res.Pending != 1 {
		t.Fatalf("a sync = %+v, want one conflict and nothing pushed", res)
	}
	c := res.Conflicts[0]
	if c.Path != reader.SubscriptionsFile || !strings.Contains(c.Local, "local.example") || !strings.Contains(c.Remote, "remote.example") {
		t.Fatalf("conflict = %+v", c)
	}
	if got := urls(t, a); len(got) != 2 {
		t.Fatalf("the local list was changed before resolving: %v", got)
	}

	if _, err := Resolve(context.Background(), a, "stale", []filesync.Choice{{Path: c.Path, Side: filesync.SideLocal}}, t0); !errors.Is(err, filesync.ErrStale) {
		t.Fatalf("stale resolve: err = %v, want ErrStale", err)
	}
	if _, err := Resolve(context.Background(), a, res.Revision, []filesync.Choice{{Path: c.Path, Side: "both"}}, t0); !errors.Is(err, filesync.ErrChoice) {
		t.Fatalf("bad side: err = %v, want ErrChoice", err)
	}
	if _, err := Resolve(context.Background(), a, res.Revision, []filesync.Choice{{Path: "other.md", Side: filesync.SideLocal}}, t0); !errors.Is(err, filesync.ErrChoice) {
		t.Fatalf("a path not in conflict: err = %v, want ErrChoice", err)
	}

	done, err := Resolve(context.Background(), a, res.Revision, []filesync.Choice{{Path: c.Path, Side: filesync.SideRemote}}, t0)
	if err != nil || !done.Synced {
		t.Fatalf("resolve = %+v, %v", done, err)
	}
	// The remote's whole file: the shared feed and its own. This device's own feed is dropped, as a whole-file choice.
	want := []string{"https://a.example/feed.xml", "https://remote.example/feed.xml"}
	if got := urls(t, a); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("after keeping the remote, a has %v, want %v", got, want)
	}
	mustSync(t, b)
	if got := urls(t, b); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("b has %v, want %v", got, want)
	}
}

func TestSyncNeedsARemote(t *testing.T) {
	dir := t.TempDir()
	empty, err := reader.EncodeSubscriptions(nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Slot(dir).Create(map[string][]byte{reader.SubscriptionsFile: empty}, "Start the reader", repo.Signature{Name: "omasiv", When: t0}); err != nil {
		t.Fatal(err)
	}
	r, err := Open(dir, repo.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Sync(context.Background(), r, t0); !errors.Is(err, account.ErrNoRemote) {
		t.Fatalf("device-only sync: err = %v, want ErrNoRemote", err)
	}
}
