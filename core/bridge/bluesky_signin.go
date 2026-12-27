package bridge

import (
	"context"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// Bluesky sign-in (ADR 0051): the atproto OAuth flow with a proof key (ADR 0017), in two calls with the browser between
// them. The shell keeps the sign-in's pending state from the first call until the second, and the core keeps nothing.

// blueskyScopes is what the app asks for: the publication and its documents, posts, images (the blob
// scope), the timeline of who the user follows, and a post's replies and likes.
var blueskyScopes = atproto.ScopesFor(
	atproto.CapabilityStandardSitePublication,
	atproto.CapabilityStandardSiteDocuments,
	atproto.CapabilityBlueskyPosting,
	atproto.CapabilityBlobs,
	atproto.CapabilityBlueskyTimeline,
	atproto.CapabilityBlueskyReactions,
	atproto.CapabilityBlueskyThreads,
)

// BlueskyBeginSignIn resolves the handle, pushes the sign-in request to the account's server, and returns the page the
// user approves it on. redirect is the shell's loopback address the callback arrives on.
func BlueskyBeginSignIn(handle, redirect string) *Reply {
	ctx := context.Background()
	c := newATProto()
	id, err := c.ResolveHandle(ctx, handle)
	if err != nil {
		return failureReply(err)
	}
	p, authURL, err := c.Begin(ctx, id, redirect, blueskyScopes)
	if err != nil {
		return failureReply(err)
	}
	pending, err := p.Marshal()
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.BlueskySignInStart{
		Handle: id.Handle, DID: id.DID, AuthorizeURL: authURL, Pending: string(pending),
	})}
}

// BlueskyFinishSignIn exchanges the callback's code for the account's session. pending is what BlueskyBeginSignIn
// returned. callbackError is the error the callback carried, when the user declined or the server failed.
func BlueskyFinishSignIn(pending, code, state, issuer, callbackError string) *Reply {
	p, err := atproto.ParsePending([]byte(pending))
	if err != nil {
		return failureReply(err)
	}
	sess, err := newATProto().Finish(context.Background(), p, atproto.Callback{
		Code: code, State: state, Issuer: issuer, Error: callbackError,
	})
	if err != nil {
		return failureReply(err)
	}
	meta, creds := accountStrings(&sess)
	id := sess.Metadata().Identity
	if id.DID == "" {
		return failureReply(repo.ErrInvalid)
	}
	return &Reply{Value: encode(wire.BlueskySignedIn{DID: id.DID, Handle: id.Handle, Metadata: meta, Credentials: creds})}
}
