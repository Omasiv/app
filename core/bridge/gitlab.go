package bridge

import (
	"context"
	"net/http"

	"github.com/Omasiv/app/core/gitlab"
	"github.com/Omasiv/app/core/wire"
)

// GitLab sign-in (ADR 0082): start, poll, and refresh. The shell holds the device code and the tokens between calls.

// newGitLabHTTP is the HTTP client for GitLab. Nil uses the default. Tests set it to reach a test server.
var newGitLabHTTP = func() *http.Client { return nil }

// gitlabBase is the GitLab origin. Tests set it to reach a test server.
var gitlabBase = gitlab.DefaultBase

// GitLabStartSignIn asks GitLab for the code the user types on its page.
func GitLabStartSignIn(clientID string) *Reply {
	d, err := gitlab.StartDevice(context.Background(), newGitLabHTTP(), gitlabBase, clientID)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.GitLabDevice{
		DeviceCode:      d.DeviceCode,
		UserCode:        d.UserCode,
		VerificationURI: d.VerificationURI,
		ExpiresIn:       int64(d.ExpiresIn.Seconds()),
		Interval:        int64(d.Interval.Seconds()),
	})}
}

// GitLabPollSignIn asks once whether the user has approved. On signedIn it reads the account the token belongs to.
func GitLabPollSignIn(clientID, deviceCode string) *Reply {
	ctx := context.Background()
	hc := newGitLabHTTP()
	status, t, err := gitlab.PollDevice(ctx, hc, gitlabBase, clientID, deviceCode)
	if err != nil {
		return failureReply(err)
	}
	out := wire.GitLabPoll{Status: status}
	if status != gitlab.SignedIn {
		return &Reply{Value: encode(out)}
	}
	u, err := gitlab.Verify(ctx, hc, gitlabBase, t.Access)
	if err != nil {
		return failureReply(err)
	}
	out.Access, out.Refresh, out.ExpiresIn = t.Access, t.Refresh, int64(t.ExpiresIn.Seconds())
	out.Username, out.UserID = u.Username, u.ID
	return &Reply{Value: encode(out)}
}

// GitLabRefreshSignIn trades a refresh token for a new pair. The shell must save the new pair before it uses it.
// A refresh token GitLab no longer accepts is auth: sign in again.
func GitLabRefreshSignIn(clientID, refresh string) *Reply {
	t, err := gitlab.Refresh(context.Background(), newGitLabHTTP(), gitlabBase, clientID, refresh)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.GitLabPoll{
		Status:    gitlab.SignedIn,
		Access:    t.Access,
		Refresh:   t.Refresh,
		ExpiresIn: int64(t.ExpiresIn.Seconds()),
	})}
}
