package bridge

import (
	"context"
	"net/http"

	"github.com/Omasiv/app/core/github"
	"github.com/Omasiv/app/core/wire"
)

// GitHub sign-in (ADR 0096): start, poll, and refresh. The shell holds the device code and the tokens between calls.

// newGitHubHTTP is the HTTP client for GitHub. Nil uses the default. Tests set it to reach a test server.
var newGitHubHTTP = func() *http.Client { return nil }

// githubBase and githubAPI are the GitHub origins. Tests set them to reach a test server.
var (
	githubBase = github.DefaultBase
	githubAPI  = github.DefaultAPI
)

// GitHubStartSignIn asks GitHub for the code the user types on its page.
func GitHubStartSignIn(clientID string) *Reply {
	d, err := github.StartDevice(context.Background(), newGitHubHTTP(), githubBase, clientID)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.GitHubDevice{
		DeviceCode:      d.DeviceCode,
		UserCode:        d.UserCode,
		VerificationURI: d.VerificationURI,
		ExpiresIn:       int64(d.ExpiresIn.Seconds()),
		Interval:        int64(d.Interval.Seconds()),
	})}
}

// GitHubPollSignIn asks once whether the user has approved. On signedIn it reads the account the token belongs to.
func GitHubPollSignIn(clientID, deviceCode string) *Reply {
	ctx := context.Background()
	hc := newGitHubHTTP()
	p, err := github.PollDevice(ctx, hc, githubBase, clientID, deviceCode)
	if err != nil {
		return failureReply(err)
	}
	out := wire.GitHubPoll{Status: p.Status, Interval: int64(p.Interval.Seconds())}
	if p.Status != github.SignedIn {
		return &Reply{Value: encode(out)}
	}
	u, err := github.Verify(ctx, hc, githubAPI, p.Tokens.Access)
	if err != nil {
		return failureReply(err)
	}
	fillGitHubTokens(&out, p.Tokens)
	out.Login, out.UserID = u.Login, u.ID
	return &Reply{Value: encode(out)}
}

// GitHubRefreshSignIn trades a refresh token for a new pair. The shell must save the new pair before it uses it.
// A refresh token GitHub no longer accepts is auth: sign in again.
func GitHubRefreshSignIn(clientID, refresh string) *Reply {
	t, err := github.Refresh(context.Background(), newGitHubHTTP(), githubBase, clientID, refresh)
	if err != nil {
		return failureReply(err)
	}
	out := wire.GitHubPoll{Status: github.SignedIn}
	fillGitHubTokens(&out, t)
	return &Reply{Value: encode(out)}
}

func fillGitHubTokens(out *wire.GitHubPoll, t github.Tokens) {
	out.Access, out.Refresh = t.Access, t.Refresh
	out.ExpiresIn = int64(t.ExpiresIn.Seconds())
	out.RefreshExpiresIn = int64(t.RefreshExpiresIn.Seconds())
}
