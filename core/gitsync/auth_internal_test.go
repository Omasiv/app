package gitsync

import (
	"errors"
	"fmt"
	"testing"

	"github.com/go-git/go-git/v6/plumbing/transport"
)

func TestAuthErr(t *testing.T) {
	other := errors.New("connection refused")
	cases := []struct {
		name string
		in   error
		auth bool
	}{
		{"nil", nil, false},
		{"401", fmt.Errorf("handshake: %w", transport.ErrAuthenticationRequired), true},
		{"403", fmt.Errorf("handshake: %w", transport.ErrAuthorizationFailed), true},
		{"network", other, false},
		{"already ErrAuth", fmt.Errorf("x: %w", ErrAuth), true},
		{
			"credential withheld on a redirect",
			fmt.Errorf(
				"%w: %w",
				transport.ErrAuthenticationRequired,
				&transport.CredentialsDroppedError{},
			),
			false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := authErr(c.in)
			if errors.Is(got, ErrAuth) != c.auth {
				t.Fatalf("authErr(%v) = %v, ErrAuth = %v, want %v", c.in, got, !c.auth, c.auth)
			}
			if c.in != nil && !errors.Is(got, c.in) {
				t.Fatalf("authErr(%v) = %v lost its cause", c.in, got)
			}
			if c.in == nil && got != nil {
				t.Fatalf("authErr(nil) = %v", got)
			}
		})
	}
}
