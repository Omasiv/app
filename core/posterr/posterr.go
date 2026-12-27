// Package posterr says what a failed cross-post means for the Outbox (ADR 0253): refused by the service, never
// reached, or maybe made. The service clients return these; the Outbox decides by them whether a post may be sent again.
package posterr

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// maxWait bounds the wait a service can ask for, so that a wrong header does not hold an account for days.
const maxWait = 24 * time.Hour

// Status is a service's answer that is not a success.
type Status struct {
	Code int
	// Wait is how long the service asks to wait before the next request; 0 when it does not say.
	Wait time.Duration
	Err  error
}

func (s *Status) Error() string { return s.Err.Error() }
func (s *Status) Unwrap() error { return s.Err }

// MaybeSent is a post that may have been made: the request left, and no usable answer came. Sending it again could make
// a second post.
type MaybeSent struct{ Err error }

func (m *MaybeSent) Error() string { return m.Err.Error() }
func (m *MaybeSent) Unwrap() error { return m.Err }

// ErrAnswer marks a success whose body could not be read.
var ErrAnswer = errors.New("the answer could not be read")

// FromResponse is err, the caller's words for a refused request, with the answer's code and the wait it asks for.
func FromResponse(resp *http.Response, now time.Time, err error) error {
	return &Status{Code: resp.StatusCode, Wait: Wait(resp.Header, now), Err: err}
}

// Wait reads how long an answer asks to wait: Retry-After (seconds or a date), else the reset time of a used-up limit,
// as Mastodon (a date) and a PDS (Unix seconds) send it. 0 when there is none.
func Wait(h http.Header, now time.Time) time.Duration {
	if v := strings.TrimSpace(h.Get("Retry-After")); v != "" {
		if n, err := strconv.ParseInt(v, 10, 32); err == nil {
			return bound(time.Duration(n) * time.Second)
		}
		if t, err := http.ParseTime(v); err == nil {
			return bound(t.Sub(now))
		}
	}
	for _, name := range []string{"X-RateLimit-Reset", "RateLimit-Reset"} {
		v := strings.TrimSpace(h.Get(name))
		if v == "" {
			continue
		}
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			return bound(t.Sub(now))
		}
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			// Unix seconds, or for some servers the seconds left.
			if n > 1_000_000_000 {
				return bound(time.Unix(n, 0).Sub(now))
			}
			return bound(time.Duration(min(n, int64(maxWait/time.Second))) * time.Second)
		}
	}
	return 0
}

func bound(d time.Duration) time.Duration { return min(max(d, 0), maxWait) }

// Limited says whether the service refused err's request for coming too soon, and the wait it asks for.
func Limited(err error) (time.Duration, bool) {
	var s *Status
	if errors.As(err, &s) && s.Code == http.StatusTooManyRequests {
		return s.Wait, true
	}
	return 0, false
}

// Making wraps the error of the request that makes a post: MaybeSent when the post may be out, err itself otherwise.
func Making(err error) error {
	if err == nil {
		return nil
	}
	var s *Status
	switch {
	case errors.As(err, &s):
		if s.Code >= 500 {
			return &MaybeSent{Err: err} // a gateway can fail after the service took the post
		}
		return err
	case errors.Is(err, ErrAnswer):
		return &MaybeSent{Err: err}
	case transport(err) && !unsent(err):
		return &MaybeSent{Err: err}
	}
	return err
}

// Unreached says whether err is a request that got no answer. With no MaybeSent in it, sending again is safe.
func Unreached(err error) bool {
	var m *MaybeSent
	var s *Status
	return !errors.As(err, &m) && !errors.As(err, &s) && transport(err)
}

// transport: the request failed on the way, not by the service's answer.
func transport(err error) bool {
	var u *url.Error
	var n net.Error
	if errors.As(err, &u) && u.Op == "parse" {
		return false // a bad address, which no request was made to
	}
	return errors.As(err, &u) || errors.As(err, &n) ||
		errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)
}

// unsent: the connection was never made, so nothing was sent.
func unsent(err error) bool {
	var d *net.DNSError
	var o *net.OpError
	return errors.As(err, &d) || (errors.As(err, &o) && o.Op == "dial")
}
