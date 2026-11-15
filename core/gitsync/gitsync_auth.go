package gitsync

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-git/go-git/v6/plumbing/client"
	"github.com/go-git/go-git/v6/plumbing/transport"
	xhttp "github.com/go-git/go-git/v6/plumbing/transport/http"
)

// ErrAuth: the remote refused the credential, or wanted one and got none.
var ErrAuth = errors.New("gitsync: authentication failed")

// Credential is a user name and password (or token) for HTTP basic auth.
// The zero value means anonymous.
type Credential struct{ Username, Password string }

// CredentialsFunc returns the credential for a repository. It is called once
// for each network operation, so it can read a keychain at call time. An error
// stops the operation; it is never retried anonymously.
type CredentialsFunc func(ctx context.Context) (Credential, error)

// clientOptions asks the credentials func and returns the go-git client
// options for one operation: none when anonymous. The credential is sent only
// to the origin of the repository URL (go-git's WithHTTPAuth), so a redirect
// to another origin does not receive it, and it is never written to the clone.
func (o Options) clientOptions(ctx context.Context) ([]client.Option, error) {
	return credentialOptions(ctx, o.Credentials)
}

func credentialOptions(ctx context.Context, creds CredentialsFunc) ([]client.Option, error) {
	if creds == nil {
		return nil, nil
	}
	c, err := creds(ctx)
	if err != nil {
		return nil, fmt.Errorf("gitsync: credentials: %w", err)
	}
	if c == (Credential{}) {
		return nil, nil
	}
	return []client.Option{client.WithHTTPAuth(&xhttp.BasicAuth{Username: c.Username, Password: c.Password})}, nil
}

// authErr turns go-git's 401 and 403 errors into ErrAuth, keeping the cause.
func authErr(err error) error {
	if err == nil || errors.Is(err, ErrAuth) {
		return err
	}
	if errors.Is(err, transport.ErrAuthenticationRequired) || errors.Is(err, transport.ErrAuthorizationFailed) {
		return fmt.Errorf("%w: %w", ErrAuth, err)
	}
	return err
}
