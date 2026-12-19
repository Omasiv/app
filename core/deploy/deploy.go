// Package deploy reads hosting providers' build status and logs for a site (pressroom ADR 0052,
// carried into Omasiv). It is read-only: it never starts a build. Each host is one Provider; the
// status check, the Deploys screen and the Home refresh are host-neutral and use only this package.
//
// Errors use the core's codes (core/repo): a refused token is CodeAuth, an unknown project or
// build is CodeNotFound, and a network failure is CodeNetwork. Shells see them through
// bridge.Reply, as for git.
package deploy

import (
	"context"
	"errors"
	"sort"
	"time"
)

// Stage is the step a build is at, in words, for every host.
const (
	StageQueue  = "queue"
	StageBuild  = "build"
	StageDeploy = "deploy"
)

// Status is that step's state.
const (
	StatusActive  = "active"
	StatusSuccess = "success"
	StatusFailure = "failure"
	StatusCancel  = "canceled"
)

// Trigger is what started a build. Hosts that do not say report TriggerUnknown.
const (
	TriggerPush    = "push"
	TriggerUpload  = "upload"
	TriggerHook    = "hook"
	TriggerUnknown = "unknown"
)

// Account is one account a token can read: a Netlify or Vercel user, or a Cloudflare account.
type Account struct{ ID, Name string }

// KindWorker marks a project that is a Cloudflare Worker.
const KindWorker = "worker"

// Project is one site a host hosts for the token's account.
type Project struct {
	ID      string // the host's id, stored in the site's link
	Name    string
	Account string // the name of the account or team it belongs to, "" when the host does not give one
	Kind    string // KindWorker, or "" for a site
	URL     string // the public address, when known
}

// Build is one build or deploy, newest first in a list.
type Build struct {
	ID         string
	Created    time.Time
	Trigger    string
	Branch     string
	CommitHash string
	Message    string
	Stage      string
	Status     string
	URL        string
}

// ErrLogsUnavailable is returned by a provider whose API does not give build logs to a token.
var ErrLogsUnavailable = errors.New("deploy: this host does not give build logs through its API")

// Provider is one hosting company's API for build status and logs.
type Provider interface {
	// ID is the stable name stored in a site's link and in the secure store. It never changes.
	ID() string
	// Name is the label a person sees, such as "Netlify".
	Name() string
	// Verify checks that the token is accepted, before it is saved, and returns the accounts it reads.
	// account is an account ID the person typed, or "". Only Cloudflare uses it: a token with few
	// permissions cannot list its accounts there.
	Verify(ctx context.Context, token, account string) ([]Account, error)
	// Projects lists the sites the token can see. account is as for Verify.
	Projects(ctx context.Context, token, account string) ([]Project, error)
	// Builds lists a project's newest builds, newest first, at most limit of them.
	Builds(ctx context.Context, token, project string, limit int) ([]Build, error)
	// Log returns the last tail lines of a build's log, and the total count of lines. It returns
	// ErrLogsUnavailable when the host does not give logs.
	Log(ctx context.Context, token, project, build string, tail int) (lines []string, total int, err error)
}

// Registry holds the providers the app knows, by ID.
type Registry struct {
	byID map[string]Provider
}

// NewRegistry registers the providers. Two with the same ID is a programming error.
func NewRegistry(ps ...Provider) *Registry {
	r := &Registry{byID: map[string]Provider{}}
	for _, p := range ps {
		if _, dup := r.byID[p.ID()]; dup {
			panic("deploy: duplicate provider " + p.ID())
		}
		r.byID[p.ID()] = p
	}
	return r
}

// Get returns the provider with the given ID, or nil.
func (r *Registry) Get(id string) Provider { return r.byID[id] }

// IDs lists the registered provider IDs, sorted.
func (r *Registry) IDs() []string {
	ids := make([]string, 0, len(r.byID))
	for id := range r.byID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
