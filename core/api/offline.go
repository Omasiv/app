package api

import (
	"context"
	"errors"
	"net"
	"strings"
	"syscall"
)

// ErrOffline: a call to the host failed because of the network (no
// connection, DNS, refused, unreachable, timed out). Saves never see it, as
// they are local (ADR 0032); a sync or a publish does, and waits.
var ErrOffline = errors.New("no connection to the host")

// offlineError tags a network failure as ErrOffline, keeping the cause.
type offlineError struct{ err error }

func (e *offlineError) Error() string   { return e.err.Error() + " [offline]" }
func (e *offlineError) Unwrap() error   { return e.err }
func (e *offlineError) Is(t error) bool { return t == ErrOffline }

// networkWords are what transport errors say once they have been flattened to
// text on the way up.
var networkWords = []string{
	"no such host", "network is unreachable", "no route to host", "connection refused",
	"connection reset", "i/o timeout", "dial tcp", "tls: handshake timeout", "server misbehaving",
}

// isNetworkError says whether err is the network failing, as opposed to a
// refusal (auth), a conflict or a bug.
func isNetworkError(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) {
		return false
	}
	var ne net.Error
	if errors.As(err, &ne) {
		return true
	}
	for _, errno := range []error{syscall.ECONNREFUSED, syscall.ECONNRESET, syscall.ENETUNREACH, syscall.EHOSTUNREACH, syscall.ENETDOWN, syscall.ETIMEDOUT} {
		if errors.Is(err, errno) {
			return true
		}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	msg := strings.ToLower(err.Error())
	for _, w := range networkWords {
		if strings.Contains(msg, w) {
			return true
		}
	}
	return false
}

// offlineErr tags err as ErrOffline if it is a network failure.
func offlineErr(err error) error {
	if err == nil || errors.Is(err, ErrOffline) || !isNetworkError(err) {
		return err
	}
	return &offlineError{err}
}
