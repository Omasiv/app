package subscriptions

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Omasiv/app/core/account"
	"github.com/Omasiv/app/core/reader"
	"github.com/Omasiv/app/core/repo"
)

var t0 = time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)

func newReaderRepo(t *testing.T) (string, *repo.Repo) {
	t.Helper()
	dir := t.TempDir()
	empty, err := reader.EncodeSubscriptions(nil) // the canonical form, as the set-up writes it
	if err != nil {
		t.Fatal(err)
	}
	seed := map[string][]byte{reader.SubscriptionsFile: empty}
	if _, err := Slot(dir).Create(seed, "Start the reader", repo.Signature{Name: "omasiv", When: t0}); err != nil {
		t.Fatal(err)
	}
	r, err := Open(dir, repo.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return dir, r
}

func tip(t *testing.T, r *repo.Repo) string {
	t.Helper()
	tips, err := r.Refs("refs/heads/main")
	if err != nil {
		t.Fatal(err)
	}
	return tips["refs/heads/main"].String()
}

func TestAChangeIsOneCommitAndTheTipHasIt(t *testing.T) {
	_, r := newReaderRepo(t)
	before := tip(t, r)
	err := Change(context.Background(), r, "Subscribe", t0, func(cur []reader.Source) ([]reader.Source, error) {
		next, _, err := reader.Subscribe(cur, reader.KindFeed, "https://a.example/feed.xml", "A", "")
		return next, err
	})
	if err != nil {
		t.Fatal(err)
	}
	if tip(t, r) == before {
		t.Fatal("the change made no commit")
	}
	list, err := Load(context.Background(), r)
	if err != nil || len(list) != 1 || list[0].URL != "https://a.example/feed.xml" {
		t.Fatalf("loaded = %+v, %v", list, err)
	}
}

func TestAChangeThatLeavesTheFileAloneMakesNoCommit(t *testing.T) {
	_, r := newReaderRepo(t)
	before := tip(t, r)
	err := Change(context.Background(), r, "Nothing", t0, func(cur []reader.Source) ([]reader.Source, error) { return cur, nil })
	if err != nil || tip(t, r) != before {
		t.Fatalf("no-op change: err = %v, tip moved = %v", err, tip(t, r) != before)
	}
}

func TestDuplicateAndUnknownAreRefusedWithoutCommitting(t *testing.T) {
	_, r := newReaderRepo(t)
	add := func(cur []reader.Source) ([]reader.Source, error) {
		next, _, err := reader.Subscribe(cur, reader.KindFeed, "https://a.example/feed.xml", "", "")
		return next, err
	}
	if err := Change(context.Background(), r, "Subscribe", t0, add); err != nil {
		t.Fatal(err)
	}
	before := tip(t, r)
	if err := Change(context.Background(), r, "Again", t0, add); !errors.Is(err, reader.ErrDuplicate) {
		t.Fatalf("duplicate: err = %v, want ErrDuplicate", err)
	}
	if err := Change(context.Background(), r, "Options", t0, func(cur []reader.Source) ([]reader.Source, error) {
		return reader.ChangeSources(cur, []string{"nope"}, reader.SourceChange{})
	}); !errors.Is(err, reader.ErrNoSource) {
		t.Fatalf("unknown id: err = %v, want ErrNoSource", err)
	}
	if tip(t, r) != before {
		t.Fatal("a refused change committed")
	}
}

func TestOpenNeedsAReaderRepository(t *testing.T) {
	if _, err := Open(t.TempDir(), repo.Options{}); !errors.Is(err, account.ErrNotSet) {
		t.Fatalf("err = %v, want account.ErrNotSet", err)
	}
}
