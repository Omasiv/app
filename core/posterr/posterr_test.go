package posterr

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"testing"
	"time"
)

func TestWaitReadsWhatEachServiceSends(t *testing.T) {
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		name, header, value string
		want                time.Duration
	}{
		{"seconds", "Retry-After", "90", 90 * time.Second},
		{"a date", "Retry-After", "Sun, 27 Dec 2026 10:02:00 GMT", 2 * time.Minute},
		{"Mastodon", "X-RateLimit-Reset", "2026-12-27T10:05:00.000000Z", 5 * time.Minute},
		{"a PDS", "RateLimit-Reset", fmt.Sprint(now.Add(time.Hour).Unix()), time.Hour},
		{"seconds left", "RateLimit-Reset", "30", 30 * time.Second},
		{"in the past", "X-RateLimit-Reset", "2026-12-27T09:00:00Z", 0},
		{"too long", "Retry-After", "99999999", maxWait},
		{"nonsense", "Retry-After", "soon", 0},
		{"none", "X-Other", "1", 0},
	} {
		h := http.Header{}
		h.Set(c.header, c.value)
		if got := Wait(h, now); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestMakingTellsAPostThatMayBeOut(t *testing.T) {
	post := func(err error) error { return &url.Error{Op: "Post", URL: "https://x.test", Err: err} }
	for _, c := range []struct {
		name             string
		err              error
		maybe, unreached bool
	}{
		{"no connection", post(&net.OpError{Op: "dial", Err: errors.New("refused")}), false, true},
		{"no such host", post(&net.DNSError{Err: "no such host"}), false, true},
		{"closed before the answer", post(io.ErrUnexpectedEOF), true, false},
		{"no answer in time", context.DeadlineExceeded, true, false},
		{"a gateway's error", &Status{Code: 502, Err: errors.New("bad gateway")}, true, false},
		{"refused", &Status{Code: 422, Err: errors.New("too long")}, false, false},
		{"too soon", &Status{Code: 429, Err: errors.New("slow down")}, false, false},
		{"an answer that can't be read", fmt.Errorf("x: %w", ErrAnswer), true, false},
		{"a bad address", &url.Error{Op: "parse", URL: ":", Err: errors.New("missing scheme")}, false, false},
		{"another error", errors.New("write something"), false, false},
	} {
		err := fmt.Errorf("wrapped: %w", Making(c.err))
		var m *MaybeSent
		if got := errors.As(err, &m); got != c.maybe {
			t.Errorf("%s: maybe sent = %v", c.name, got)
		}
		if got := Unreached(err); got != c.unreached {
			t.Errorf("%s: unreached = %v", c.name, got)
		}
	}
	if Making(nil) != nil {
		t.Error("nil is not an error")
	}
	if w, ok := Limited(fmt.Errorf("x: %w", &Status{Code: 429, Wait: time.Minute, Err: errors.New("slow")})); !ok || w != time.Minute {
		t.Errorf("limited = %v %v", w, ok)
	}
}
