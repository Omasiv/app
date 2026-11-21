package api

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/webxsid/pressroom/core/hosts"
)

// A deploy provider is one hosting company's API for build status and logs (ADR 0052). Everything the app does
// with deploys (the status check, the Deploys page, Home and Overview) goes through this interface, so a new
// host is one adapter plus an entry in newDeployProviders.
type deployProvider interface {
	ID() string   // the stable name stored in a site's link and in the keychain
	Name() string // "Cloudflare"
	// AccountLabel and AccountHelp say what the optional account field is; "" = the host has no such thing.
	AccountLabel() string
	AccountHelp() string
	// TokenHelp says which permissions the token needs.
	TokenHelp() string
	// Verify checks a token (and the account, when given) before it is saved.
	Verify(ctx context.Context, token, account string) error
	// Accounts are the accounts to list projects of: the saved one, else those the token can see.
	Accounts(ctx context.Context, token, saved string) ([]deployAccount, error)
	Projects(ctx context.Context, token string, a deployAccount) ([]DeployHostProject, error)
	// Normalize checks a link a site is about to get and fills its defaults.
	Normalize(l *DeployHostLink) error
	// Builds lists the project's newest builds, newest first. Stage and Status follow hosts.DeployBuild.
	Builds(ctx context.Context, token string, l DeployHostLink) ([]hosts.DeployBuild, error)
	// Log reads the last tail lines of a build's log and how many lines it has in all.
	Log(
		ctx context.Context,
		token string,
		l DeployHostLink,
		build string,
		tail int,
	) ([]string, int, error)
	CheckName(l DeployHostLink) string // the check's name in the deploy panel: "Cloudflare Workers"
	Label(l DeployHostLink) string     // "Cloudflare Worker"
	URL(l DeployHostLink, build string) string
	// Err words a failed call for a person.
	Err(err error) error
}

type deployAccount struct{ ID, Name string }

func newDeployProviders(cf *hosts.CloudflareClient) map[string]deployProvider {
	return map[string]deployProvider{DeployHostCloudflare: cloudflareProvider{cf: cf}}
}

// deployProvider looks a provider up by its ID.
func (s *Service) deployProvider(id string) (deployProvider, error) {
	p, ok := s.deployProviders[id]
	if !ok {
		return nil, fmt.Errorf("api: unknown deploy host %q", id)
	}
	return p, nil
}

// deployProviderIDs lists the providers in a fixed order.
func (s *Service) deployProviderIDs() []string {
	ids := make([]string, 0, len(s.deployProviders))
	for id := range s.deployProviders {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// ---- Cloudflare: Pages projects and Workers (Workers Builds) ----

// DeployHostCloudflare names the Cloudflare connection (Pages projects and Workers). The name predates Workers
// support and stays so links and tokens saved earlier keep working.
const DeployHostCloudflare = "cloudflare-pages"

type cloudflareProvider struct{ cf *hosts.CloudflareClient }

func (cloudflareProvider) ID() string           { return DeployHostCloudflare }
func (cloudflareProvider) Name() string         { return "Cloudflare" }
func (cloudflareProvider) AccountLabel() string { return "Account ID" }
func (cloudflareProvider) AccountHelp() string {
	return "A token with only Pages: Read can't list accounts. Paste the account ID (the first part of your dashboard URL, dash.cloudflare.com/<id>)."
}

func (cloudflareProvider) TokenHelp() string {
	return "The token needs Pages: Read, and for Workers also Workers Scripts: Read and Workers Builds Configuration: Read."
}

func (p cloudflareProvider) Err(err error) error {
	switch {
	case errors.Is(err, hosts.ErrUnauthorized):
		return fmt.Errorf(
			"%w: Cloudflare refused the token; check it and its Pages permission",
			ErrAuth,
		)
	case errors.Is(err, hosts.ErrForbidden):
		return errors.New(
			"Cloudflare doesn't let this token read Pages; give it the Pages Read permission",
		)
	case errors.Is(err, hosts.ErrRateLimited):
		return errors.New("Cloudflare's API limit is used up for now; try again in a while")
	case errors.Is(err, hosts.ErrNotFound):
		return fmt.Errorf(
			"%w: Cloudflare doesn't show that project or deployment to this token",
			ErrNotFound,
		)
	}
	return err
}

func (p cloudflareProvider) Verify(ctx context.Context, token, account string) error {
	// A token with only "Pages: Read" can't list accounts, so an account ID is checked by listing its projects.
	if account != "" {
		_, err := p.cf.Projects(ctx, token, account)
		return p.Err(err)
	}
	accounts, err := p.cf.Accounts(ctx, token)
	if err != nil {
		return p.Err(err)
	}
	if len(accounts) == 0 {
		return errors.New(
			"this token can't list your Cloudflare accounts (that needs Account Settings: Read); enter the account ID too, from the Cloudflare dashboard's URL",
		)
	}
	return nil
}

func (p cloudflareProvider) Accounts(
	ctx context.Context,
	token, saved string,
) ([]deployAccount, error) {
	if saved != "" {
		return []deployAccount{{ID: saved, Name: saved}}, nil
	}
	as, err := p.cf.Accounts(ctx, token)
	if err != nil {
		return nil, p.Err(err)
	}
	out := make([]deployAccount, 0, len(as))
	for _, a := range as {
		out = append(out, deployAccount{ID: a.ID, Name: a.Name})
	}
	return out, nil
}

func (p cloudflareProvider) Projects(
	ctx context.Context,
	token string,
	a deployAccount,
) ([]DeployHostProject, error) {
	ps, err := p.cf.Projects(ctx, token, a.ID)
	if err != nil {
		return nil, p.Err(err)
	}
	out := []DeployHostProject{}
	for _, pr := range ps {
		out = append(
			out,
			DeployHostProject{
				AccountID:   a.ID,
				AccountName: a.Name,
				Project:     pr.Name,
				Domain:      pr.Subdomain,
				Source:      pr.Source,
				Kind:        "pages",
			},
		)
	}
	// Workers need other permissions; a token without them still lists its Pages projects.
	if ws, err := p.cf.Workers(ctx, token, a.ID); err == nil {
		for _, w := range ws {
			out = append(
				out,
				DeployHostProject{
					AccountID:   a.ID,
					AccountName: a.Name,
					Project:     w.Name,
					Tag:         w.Tag,
					Kind:        "worker",
				},
			)
		}
	}
	return out, nil
}

func (cloudflareProvider) Normalize(l *DeployHostLink) error {
	if l.Kind == "" {
		l.Kind = "pages"
	}
	if l.AccountID == "" || l.Project == "" || (l.Kind != "pages" && l.Kind != "worker") {
		return errors.New("choose a Cloudflare Pages project or Worker")
	}
	return nil
}

var cloudflareStage = map[string]string{
	"queued":     "queue",
	"initialize": "start-up",
	"clone_repo": "clone",
	"build":      "build",
	"deploy":     "deploy",
}

func (p cloudflareProvider) Builds(
	ctx context.Context,
	token string,
	l DeployHostLink,
) ([]hosts.DeployBuild, error) {
	var ds []hosts.DeployBuild
	var err error
	if l.Kind == "worker" {
		ds, err = p.cf.WorkerBuilds(ctx, token, l.AccountID, l.Tag)
	} else {
		ds, err = p.cf.Deployments(ctx, token, l.AccountID, l.Project, 30)
	}
	if err != nil {
		return nil, p.Err(err)
	}
	for i := range ds {
		d := &ds[i]
		if w, ok := cloudflareStage[d.Stage]; ok {
			d.Stage = w
		}
		switch {
		case d.Trigger == "ad_hoc":
			d.Trigger = "upload"
		case d.Trigger == "deploy_hook":
			d.Trigger = "hook"
		case d.Trigger != "":
			d.Trigger = "push"
		}
		if d.Status == "idle" {
			d.Status = "active"
		}
	}
	return ds, nil
}

func (p cloudflareProvider) Log(
	ctx context.Context,
	token string,
	l DeployHostLink,
	build string,
	tail int,
) ([]string, int, error) {
	var lines []hosts.DeployLogLine
	var total int
	var err error
	if l.Kind == "worker" {
		lines, total, err = p.cf.WorkerBuildLogs(ctx, token, l.AccountID, build, tail)
	} else {
		lines, total, err = p.cf.Logs(ctx, token, l.AccountID, l.Project, build, tail)
	}
	if err != nil {
		return nil, 0, p.Err(err)
	}
	out := make([]string, 0, len(lines))
	for _, x := range lines {
		out = append(out, x.Line)
	}
	return out, total, nil
}

func (cloudflareProvider) CheckName(l DeployHostLink) string {
	if l.Kind == "worker" {
		return "Cloudflare Workers"
	}
	return "Cloudflare Pages"
}

func (cloudflareProvider) Label(l DeployHostLink) string {
	if l.Kind == "worker" {
		return "Cloudflare Worker"
	}
	return "Cloudflare Pages"
}

func (cloudflareProvider) URL(l DeployHostLink, build string) string {
	if l.Kind == "worker" {
		return "https://dash.cloudflare.com/" + l.AccountID + "/workers/services/view/" + l.Project + "/production/builds"
	}
	u := "https://dash.cloudflare.com/" + l.AccountID + "/pages/view/" + l.Project
	if build != "" {
		u += "/" + build
	}
	return u
}
