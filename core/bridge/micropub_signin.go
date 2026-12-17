package bridge

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/Omasiv/app/core/micropub"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// errMicropubEndpoint is the refusal for an endpoint that is not an https address.
var errMicropubEndpoint = errors.New("the Micropub endpoint must be an https address")

// errMicropubToken is the refusal for an empty token.
var errMicropubToken = errors.New("paste the access token the endpoint gave you")

// MicropubSignIn checks a pasted access token against a Micropub endpoint, with the query the endpoint answers for its
// configuration, and returns the endpoint and the account's label (ADR 0058 in pressroom: sign-in is a pasted token).
// The token is checked before the shell keeps it: a refused token is signedOut, and nothing is kept by the core.
func MicropubSignIn(endpoint, token string) *Reply {
	ep := strings.TrimSpace(endpoint)
	u, err := url.Parse(ep)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errMicropubEndpoint})
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errMicropubToken})
	}
	client := micropub.NewClient(ep, token, newMicropubHTTP())
	if _, err := client.Config(context.Background()); err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.MicropubSignedIn{Endpoint: ep, Label: u.Host})}
}
