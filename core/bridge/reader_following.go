package bridge

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/reader"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/subscriptions"
	"github.com/Omasiv/app/core/wire"
)

// errTimelineScope is a Bluesky sign-in from before the app asked to read the timeline, or one that did not allow it.
var errTimelineScope = &repo.Error{Code: repo.CodeAuth, Err: errors.New("this sign-in does not allow reading who you follow")}

// ReaderRefreshFollowing fetches a source that is read with the user's own account (ADR 0157), and returns a wire.ReaderFollowing. For
// Bluesky, account and secret are the metadata and credentials of its session. For the fediverse they are the server's address and the
// token. An account that is not the source's is "invalid", and nothing is sent.
func ReaderRefreshFollowing(dataDir, sourceID, account, secret string) *Reply {
	r, err := subscriptions.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	ctx := context.Background()
	sources, err := subscriptions.Load(ctx, r)
	if err != nil {
		return failureReply(err)
	}
	for _, s := range sources {
		if s.ID != sourceID {
			continue
		}
		var sess *atproto.Session
		if s.Kind == reader.KindBlueskyFollowing {
			if sess, err = restoreAccount(account, secret); err != nil || sess == nil {
				return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errors.New("the Bluesky session can't be read")})
			}
			account = sess.Identity.DID
		}
		if secret == "" || !reader.IsFollowingOf(s, account) {
			return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errors.New("the account is not this feed's")})
		}
		ask := askFediverse(account, secret)
		if sess != nil {
			ask = askBluesky(sess)
		}
		o := reader.RefreshFollowing(ctx, reader.NewStore(dataDir), readerFetcher(true), s, ask, time.Now())
		out := wire.ReaderFollowing{Outcome: readerOutcomeWire(o), SignIn: repo.CodeOf(o.Err) == repo.CodeAuth}
		out.Account, out.Secret = accountStrings(sess)
		return &Reply{Value: encode(out)}
	}
	return failureReply(&repo.Error{Code: repo.CodeNotFound, Err: reader.ErrNoSource})
}

func askFediverse(server, token string) reader.Ask {
	return fediverseProvider(server, token).Home
}

// askBluesky asks with sess, and keeps in it what a request changed.
func askBluesky(sess *atproto.Session) reader.Ask {
	c := newATProto()
	return func(ctx context.Context, q url.Values, out any) error {
		next, err := c.Do(ctx, *sess, atproto.Request{Method: http.MethodGet, NSID: "app.bsky.feed.getTimeline", Query: q}, out)
		*sess = next
		var refused *atproto.XRPCError
		if errors.As(err, &refused) {
			switch refused.Status {
			case http.StatusForbidden:
				return errTimelineScope
			case http.StatusUnauthorized:
				return atproto.ErrSessionRefused
			}
		}
		return err
	}
}
