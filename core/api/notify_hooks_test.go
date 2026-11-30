package api

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/omasiv/app/core/schema"
)

func TestOutboxReportsWhatARunSentOnce(t *testing.T) {
	_, _, _, s, site := crossSite(t, schema.BlueskyPostOff, schema.FediversePostExplicit)
	got := make(chan OutboxRunSummary, 4)
	s.onOutboxFinished = func(sum OutboxRunSummary) { got <- sum }

	if _, err := s.EnqueueCrosspost(context.Background(), site.ID, items("fediverse", helloRef, crlfRef)); err != nil {
		t.Fatal(err)
	}
	settle(t, s, site.ID)
	select {
	case sum := <-got:
		if sum.SiteID != site.ID || sum.Posted != 2 || sum.Failed != 0 {
			t.Fatalf("summary = %+v", sum)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the finished run was not reported")
	}
	// nothing is left to send, so a second look reports nothing
	select {
	case sum := <-got:
		t.Fatalf("a run with nothing sent was reported: %+v", sum)
	case <-time.After(100 * time.Millisecond):
	}
}

func TestSyncFailureIsNewsOnceUntilItClears(t *testing.T) {
	s := &Service{syncErrs: map[string]syncFailure{}}
	boom := errors.New("host said no")
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"first failure is news", boom, true},
		{"the same failure again is not", boom, false},
		{"offline is never news", ErrOffline, false},
		{"offline after a failure stays quiet", ErrOffline, false},
		{"a failure after offline is news", boom, true},
		{"success clears it", nil, false},
		{"a failure after success is news again", boom, true},
	}
	for _, c := range cases {
		if got := s.noteSync("site", c.err); got != c.want {
			t.Errorf("%s: news = %v, want %v", c.name, got, c.want)
		}
	}
}
