package bridge

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Omasiv/app/core/deploy"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// DeployStatus reports the newest build of one project on one deploy host (ADR 0103). The shell gives the host ID, the
// project and the host token on each call; the core keeps nothing. Tests point the hosts at a test server through
// newDeployRegistry.

// deployStatusTimeout bounds the one request a status check makes.
const deployStatusTimeout = 30 * time.Second

// deployStatusBuilds is how many recent builds a check reads to find the publish branch's newest one. Preview and branch
// builds share the host's list, so one build is not always the publish branch's.
const deployStatusBuilds = 20

// newDeployRegistry returns the hosts the app reads. Tests replace it to reach a test server.
var newDeployRegistry = func() *deploy.Registry {
	return deploy.NewRegistry(deploy.NewVercel(""), deploy.NewNetlify(""), deploy.NewCloudflare(""))
}

// DeployStatus returns the newest build of project on host that was made from branch, the site's publish branch. Builds
// from other branches (previews) are skipped. A host with no such build gives Known false, not an error.
func DeployStatus(host, token, project, branch string) *Reply {
	p := newDeployRegistry().Get(host)
	if p == nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: fmt.Errorf("unknown deploy host %q", host)})
	}
	if project == "" {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errors.New("the site has no deploy project")})
	}
	if branch == "" {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errors.New("the site has no publish branch")})
	}
	ctx, cancel := context.WithTimeout(context.Background(), deployStatusTimeout)
	defer cancel()
	builds, err := p.Builds(ctx, token, project, deployStatusBuilds)
	if err != nil {
		return failureReply(err)
	}
	out := wire.DeployStatus{Host: host}
	var b deploy.Build
	found := false
	for _, c := range builds {
		if c.Branch == branch {
			b, found = c, true
			break
		}
	}
	if !found {
		out.Message = "No builds of " + branch + " yet."
		return &Reply{Value: encode(out)}
	}
	out.Known = true
	out.BuildID = b.ID
	out.Stage = b.Stage
	out.Status = b.Status
	out.Branch = b.Branch
	out.CommitHash = b.CommitHash
	out.CommitMessage = b.Message
	if !b.Created.IsZero() {
		out.CreatedAt = b.Created.UTC().Format(time.RFC3339)
	}
	out.URL = b.URL
	return &Reply{Value: encode(out)}
}

// DeployAccounts checks a deploy host's token and returns the accounts it reads (ADR 0126). account is an account ID the
// person typed, or "". The core keeps nothing.
func DeployAccounts(host, token, account string) *Reply {
	p, err := deployProvider(host, token)
	if err != nil {
		return failureReply(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), deployStatusTimeout)
	defer cancel()
	as, err := p.Verify(ctx, token, account)
	if err != nil {
		return failureReply(err)
	}
	out := make([]wire.DeployAccount, 0, len(as))
	for _, a := range as {
		out = append(out, wire.DeployAccount{ID: a.ID, Name: a.Name})
	}
	return &Reply{Value: encode(out)}
}

// DeployProjects lists the projects a token can read, by account and then name (ADR 0126). account is as for
// DeployAccounts.
func DeployProjects(host, token, account string) *Reply {
	p, err := deployProvider(host, token)
	if err != nil {
		return failureReply(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), deployStatusTimeout)
	defer cancel()
	ps, err := p.Projects(ctx, token, account)
	if err != nil {
		return failureReply(err)
	}
	out := make([]wire.DeployProject, 0, len(ps))
	for _, q := range ps {
		out = append(out, wire.DeployProject{ID: q.ID, Name: q.Name, Account: q.Account, Kind: q.Kind})
	}
	slices.SortStableFunc(out, func(a, b wire.DeployProject) int {
		return cmp.Or(
			strings.Compare(strings.ToLower(a.Account), strings.ToLower(b.Account)),
			strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)))
	})
	return &Reply{Value: encode(out)}
}

// DeployBuilds lists a project's newest builds on host, every branch included, newest first, at most limit of them
// (ADR 0191). The shell gives the token on each call.
func DeployBuilds(host, token, project string, limit int) *Reply {
	p, err := deployProvider(host, token)
	if err != nil {
		return failureReply(err)
	}
	if project == "" {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errors.New("the site has no deploy project")})
	}
	if limit <= 0 {
		limit = deployStatusBuilds
	}
	ctx, cancel := context.WithTimeout(context.Background(), deployStatusTimeout)
	defer cancel()
	builds, err := p.Builds(ctx, token, project, limit)
	if err != nil {
		return failureReply(err)
	}
	out := make([]wire.DeployBuild, 0, len(builds))
	for _, b := range builds {
		w := wire.DeployBuild{
			ID: b.ID, Trigger: b.Trigger, Branch: b.Branch, CommitHash: b.CommitHash, Message: b.Message,
			Stage: b.Stage, Status: b.Status, URL: b.URL,
		}
		if !b.Created.IsZero() {
			w.Created = b.Created.UTC().Format(time.RFC3339)
		}
		out = append(out, w)
	}
	return &Reply{Value: encode(out)}
}

// DeployOutcome says how a publish of commit to branch ended, as a wire.DeployOutcome (ADR 0259). since is when it was published, RFC
// 3339.
func DeployOutcome(host, token, project, branch, commit, since string) *Reply {
	p, err := deployProvider(host, token)
	if err != nil {
		return failureReply(err)
	}
	at, err := time.Parse(time.RFC3339, since)
	if err != nil || project == "" || branch == "" {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errors.New("a project, a branch and a time are needed")})
	}
	ctx, cancel := context.WithTimeout(context.Background(), deployStatusTimeout)
	defer cancel()
	builds, err := p.Builds(ctx, token, project, deployStatusBuilds)
	if err != nil {
		return failureReply(err)
	}
	b, status := deploy.Outcome(builds, branch, commit, at)
	return &Reply{Value: encode(wire.DeployOutcome{Status: status, BuildID: b.ID, URL: b.URL})}
}

// DeployLog returns the last tail lines of one build's log (ADR 0191). A host that gives no logs is not an error:
// Available is false.
func DeployLog(host, token, project, build string, tail int) *Reply {
	p, err := deployProvider(host, token)
	if err != nil {
		return failureReply(err)
	}
	if project == "" || build == "" {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errors.New("a build's log needs its project and build")})
	}
	ctx, cancel := context.WithTimeout(context.Background(), deployStatusTimeout)
	defer cancel()
	lines, total, err := p.Log(ctx, token, project, build, tail)
	if errors.Is(err, deploy.ErrLogsUnavailable) {
		return &Reply{Value: encode(wire.DeployLog{Lines: []string{}})}
	}
	if err != nil {
		return failureReply(err)
	}
	if lines == nil {
		lines = []string{}
	}
	return &Reply{Value: encode(wire.DeployLog{Available: true, Lines: lines, Total: total})}
}

// deployProvider finds a host for a call that needs a token.
func deployProvider(host, token string) (deploy.Provider, error) {
	p := newDeployRegistry().Get(host)
	if p == nil {
		return nil, &repo.Error{Code: repo.CodeInvalid, Err: fmt.Errorf("unknown deploy host %q", host)}
	}
	if token == "" {
		return nil, errNoToken
	}
	return p, nil
}
