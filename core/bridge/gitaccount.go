package bridge

import (
	"context"
	"errors"
	"strings"

	"github.com/Omasiv/app/core/github"
	"github.com/Omasiv/app/core/gitlab"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

var errNoToken = &repo.Error{Code: repo.CodeInvalid, Err: errors.New("an access token is needed")}

// GitHubAccount reads the account a github.com token belongs to (ADR 0125). Only a token GitHub refuses is auth.
func GitHubAccount(token string) *Reply {
	if token == "" {
		return failureReply(errNoToken)
	}
	u, err := github.Verify(context.Background(), newGitHubHTTP(), githubAPI, token)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.GitAccount{Username: u.Login, Avatar: pictureAddress(u.Avatar)})}
}

// GitLabAccount reads the account a gitlab.com token belongs to (ADR 0125). Only a token GitLab refuses is auth.
func GitLabAccount(token string) *Reply {
	if token == "" {
		return failureReply(errNoToken)
	}
	u, err := gitlab.Verify(context.Background(), newGitLabHTTP(), gitlabBase, token)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.GitAccount{Username: u.Username, Avatar: pictureAddress(u.Avatar)})}
}

// pictureAddress keeps an https address and drops any other.
func pictureAddress(s string) string {
	if strings.HasPrefix(s, "https://") {
		return s
	}
	return ""
}
