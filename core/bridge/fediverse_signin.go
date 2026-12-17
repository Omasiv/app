package bridge

import (
	"context"
	"crypto/subtle"
	"errors"

	"github.com/Omasiv/app/core/fediverse"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// Fediverse sign-in (ADR 0050). Sign-in is two calls with the browser between them. The shell keeps what the first
// returns for that time only, and gives it back to the second. The core keeps nothing: the state check uses the state
// the shell kept.

// FediverseBeginSignIn registers the app on the server and returns the page the user approves it on. instance is
// what the user typed; redirect is where the server sends the user back to. A server that refuses the redirect returns
// redirectRefused: retry with fediverse.OutOfBand, where the user copies the code instead.
func FediverseBeginSignIn(instance, redirect string) *Reply {
	inst, err := fediverse.NormalizeInstance(instance)
	if err != nil {
		return failureReply(err)
	}
	ctx := context.Background()
	hc := newFediverseHTTP()
	app, err := fediverse.RegisterApp(ctx, hc, inst, redirect)
	if err != nil {
		return failureReply(err)
	}
	pkce, err := fediverse.NewPKCE()
	if err != nil {
		return failureReply(err)
	}
	state, err := fediverse.NewState()
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.FediverseSignInStart{
		Instance:     inst,
		ClientID:     app.ClientID,
		ClientSecret: app.ClientSecret,
		AuthorizeURL: fediverse.AuthorizeURL(inst, app, redirect, state, pkce),
		Verifier:     pkce.Verifier,
		State:        state,
	})}
}

// FediverseFinishSignIn trades the code the server gave for an access token, and reads the account it belongs to.
// expectedState is the state the shell kept from the start; returnedState is the one the browser came back with. A
// returned state that differs is refused. It may be "" for the out-of-band flow, which has no redirect to carry one.
func FediverseFinishSignIn(instance, clientID, clientSecret, redirect, verifier, expectedState, returnedState, code string) *Reply {
	inst, err := fediverse.NormalizeInstance(instance)
	if err != nil {
		return failureReply(err)
	}
	if returnedState != "" && subtle.ConstantTimeCompare([]byte(returnedState), []byte(expectedState)) != 1 {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errSignInState})
	}
	ctx := context.Background()
	hc := newFediverseHTTP()
	app := fediverse.App{ClientID: clientID, ClientSecret: clientSecret}
	sess, err := fediverse.Exchange(ctx, hc, inst, app, redirect, verifier, code)
	if err != nil {
		return failureReply(err)
	}
	acct, err := fediverse.NewMastodon(inst, sess.AccessToken, hc).Verify(ctx)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.FediverseSignedIn{
		Instance:    inst,
		Acct:        acct.Acct,
		DisplayName: acct.DisplayName,
		Avatar:      acct.Avatar,
		AccessToken: sess.AccessToken,
	})}
}

// errSignInState is the refusal for a browser return whose state does not match the one the sign-in started with.
var errSignInState = errors.New("the sign-in did not come from this app's request; start again")
