package gitsync

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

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

// ErrRepoNotFound: the remote says there is no such repository. Hosts also
// answer this for a private repository the credential may not see.
var ErrRepoNotFound = errors.New("gitsync: repository not found")

// ErrRedirected: the remote redirected to another host, so the credential was
// withheld and the other host refused the request. The repository has moved;
// signing in again would not help.
var ErrRedirected = errors.New(
	"gitsync: the repository redirects to another host, which did not receive the credential",
)

// access is what one network operation uses: the go-git client options that
// carry the credential, and how to report its errors.
type access struct {
	opts    []client.Option
	secrets []string // text that must never appear in an error message
}

// clientOptions asks the credentials func for one operation. The credential
// is sent only to the origin of the repository URL (go-git's WithHTTPAuth), so
// a redirect to another origin does not receive it, and it is never written to
// the clone.
func (o Options) clientOptions(ctx context.Context) (access, error) {
	return credentialOptions(ctx, o.Credentials)
}

func credentialOptions(ctx context.Context, creds CredentialsFunc) (access, error) {
	if creds == nil {
		return access{}, nil
	}
	c, err := creds(ctx)
	if err != nil {
		return access{}, fmt.Errorf("gitsync: credentials: %w", err)
	}
	if c == (Credential{}) {
		return access{}, nil
	}
	a := access{
		opts: []client.Option{
			client.WithHTTPAuth(&xhttp.BasicAuth{Username: c.Username, Password: c.Password}),
		},
	}
	if c.Password != "" {
		a.secrets = []string{
			c.Password,
			base64.StdEncoding.EncodeToString([]byte(c.Username + ":" + c.Password)),
		}
	}
	return a, nil
}

// err reports a network error from an operation that used this access: 401
// and 403 become ErrAuth, and the credential is removed from the message.
// go-git quotes the server's response in its errors, and a server or proxy
// may echo the request it was sent.
func (a access) err(err error) error {
	err = authErr(err)
	if err == nil {
		return nil
	}
	msg := err.Error()
	clean := msg
	for _, secret := range a.secrets {
		clean = strings.ReplaceAll(clean, secret, "[removed]")
	}
	if clean == msg {
		return err
	}
	return &scrubbed{msg: clean, err: err}
}

// scrubbed is an error whose message had a credential removed. errors.Is and
// errors.As still see the original chain.
type scrubbed struct {
	msg string
	err error
}

func (e *scrubbed) Error() string { return e.msg }
func (e *scrubbed) Unwrap() error { return e.err }

// authErr turns go-git's 401 and 403 errors into ErrAuth, keeping the cause.
// A credential withheld because of a redirect to another host is ErrRedirected
// instead: the token is not what is wrong.
func authErr(err error) error {
	if err == nil || errors.Is(err, ErrAuth) || errors.Is(err, ErrRedirected) ||
		errors.Is(err, ErrRepoNotFound) {
		return err
	}
	var dropped *transport.CredentialsDroppedError
	if errors.As(err, &dropped) {
		return fmt.Errorf("%w: %w", ErrRedirected, err)
	}
	if errors.Is(err, transport.ErrAuthenticationRequired) ||
		errors.Is(err, transport.ErrAuthorizationFailed) {
		return fmt.Errorf("%w: %w", ErrAuth, err)
	}
	if errors.Is(err, transport.ErrRepositoryNotFound) && !errors.Is(err, ErrRepoNotFound) {
		return fmt.Errorf("%w: %w", ErrRepoNotFound, err)
	}
	return err
}
