package api

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/hosts"
	"github.com/webxsid/pressroom/core/secrets"
)

// Deploy host connection (ADR 0052): the hosting provider's own API as a source of build status and logs.
// The providers are in deploy_provider.go; this file is the part every host shares.

// deployLogTail is how many lines of a build log DeployLog returns.
const deployLogTail = 200

func deployTokenKey(host string) string   { return "deployhost:" + host }
func deployAccountKey(host string) string { return "deployhost:" + host + ":account" }

// DeployHostLink is the hosting project a site deploys to.
type DeployHostLink struct {
	Host        string `json:"host"` // a provider's ID
	AccountID   string `json:"accountId"`
	AccountName string `json:"accountName,omitempty"`
	Project     string `json:"project"`
	// Kind says what sort of project it is, for hosts with more than one ("pages" or "worker" on Cloudflare);
	// Tag is the host's own ID for it when that differs from the name.
	Kind   string `json:"kind,omitempty"`
	Tag    string `json:"tag,omitempty"`
	Domain string `json:"domain,omitempty"` // the project's address, for display
}

// DeployHostOption is one host the app can connect to.
type DeployHostOption struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	HasToken     bool   `json:"hasToken"` // a token is saved on this device (one for all sites)
	TokenHelp    string `json:"tokenHelp,omitempty"`
	AccountLabel string `json:"accountLabel,omitempty"` // "" = no account field
	AccountHelp  string `json:"accountHelp,omitempty"`
}

// DeployHostInfo is what the app knows of a site's deploy host connection.
type DeployHostInfo struct {
	Hosts []DeployHostOption `json:"hosts"`
	Link  *DeployHostLink    `json:"link,omitempty"`
}

// DeployHostProject is a project the token can read.
type DeployHostProject struct {
	AccountID   string `json:"accountId"`
	AccountName string `json:"accountName"`
	Project     string `json:"project"`
	Domain      string `json:"domain"`
	Source      string `json:"source"` // "github", "gitlab", or "" for direct upload
	Kind        string `json:"kind"`
	Tag         string `json:"tag,omitempty"`
}

// DeployLog is the tail of a deployment's build log.
type DeployLog struct {
	Lines     []string `json:"lines"`
	Total     int      `json:"total"`
	Truncated bool     `json:"truncated"` // earlier lines were left out
	URL       string   `json:"url,omitempty"`
}

func (s *Service) deployToken(host string) (string, bool) {
	t, err := s.store.Get(deployTokenKey(host))
	if err != nil || t == "" {
		return "", false
	}
	return t, true
}

// GetDeployHost lists the hosts the app can connect to (with whether a token is saved for each) and which
// project the site is linked to. siteID "" lists the hosts only.
func (s *Service) GetDeployHost(siteID string) (DeployHostInfo, error) {
	var site SiteSummary
	if siteID != "" { // "" = the hosts only, for the account settings
		s.mu.Lock()
		var ok bool
		site, ok = s.sites[siteID]
		s.mu.Unlock()
		if !ok {
			return DeployHostInfo{}, ErrNotFound
		}
	}
	info := DeployHostInfo{Hosts: []DeployHostOption{}}
	for _, id := range s.deployProviderIDs() {
		p := s.deployProviders[id]
		_, has := s.deployToken(id)
		info.Hosts = append(
			info.Hosts,
			DeployHostOption{
				ID:           id,
				Name:         p.Name(),
				HasToken:     has,
				TokenHelp:    p.TokenHelp(),
				AccountLabel: p.AccountLabel(),
				AccountHelp:  p.AccountHelp(),
			},
		)
	}
	if site.DeployHost != nil {
		l := *site.DeployHost
		info.Link = &l
	}
	return info, nil
}

// SaveDeployHostToken saves a host's API token in the keychain after checking that it works; "" removes it.
// account is the host's optional account field. A token is never returned by any call.
func (s *Service) SaveDeployHostToken(ctx context.Context, host, token, account string) error {
	p, err := s.deployProvider(host)
	if err != nil {
		return err
	}
	token, account = strings.TrimSpace(token), strings.TrimSpace(account)
	if token == "" {
		for _, k := range []string{deployTokenKey(host), deployAccountKey(host)} {
			if err := s.store.Delete(k); err != nil && !errors.Is(err, secrets.ErrNotFound) {
				return fmt.Errorf("api: remove the %s token: %w", p.Name(), err)
			}
		}
		return nil
	}
	if err := p.Verify(ctx, token, account); err != nil {
		return err
	}
	if account != "" {
		if err := s.store.Set(deployAccountKey(host), account); err != nil {
			return fmt.Errorf("api: save the %s account: %w", p.Name(), err)
		}
	} else {
		_ = s.store.Delete(deployAccountKey(host))
	}
	if err := s.store.Set(deployTokenKey(host), token); err != nil {
		return fmt.Errorf("api: save the %s token: %w", p.Name(), err)
	}
	return nil
}

// ListDeployHostProjects lists the projects the host's saved token can see.
func (s *Service) ListDeployHostProjects(
	ctx context.Context,
	host string,
) ([]DeployHostProject, error) {
	p, err := s.deployProvider(host)
	if err != nil {
		return nil, err
	}
	token, ok := s.deployToken(host)
	if !ok {
		return nil, fmt.Errorf("%w: no %s token is saved", ErrAuth, p.Name())
	}
	saved, _ := s.store.Get(deployAccountKey(host))
	accounts, err := p.Accounts(ctx, token, saved)
	if err != nil {
		return nil, err
	}
	out := []DeployHostProject{}
	for _, a := range accounts {
		ps, err := p.Projects(ctx, token, a)
		if err != nil {
			return nil, err
		}
		out = append(out, ps...)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(
			out[i].AccountName+"/"+out[i].Project,
		) < strings.ToLower(
			out[j].AccountName+"/"+out[j].Project,
		)
	})
	return out, nil
}

func (s *Service) setDeployHost(siteID string, link *DeployHostLink) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	site, ok := s.sites[siteID]
	if !ok {
		return ErrNotFound
	}
	prev := site.DeployHost
	site.DeployHost = link
	s.sites[siteID] = site
	if err := saveSites(s.dataDir, s.sites); err != nil {
		site.DeployHost = prev
		s.sites[siteID] = site
		return fmt.Errorf("api: deploy host: %w", err)
	}
	return nil
}

// LinkDeployHost links the site to a hosting project, on this device.
func (s *Service) LinkDeployHost(siteID string, link DeployHostLink) error {
	p, err := s.deployProvider(link.Host)
	if err != nil {
		return err
	}
	if err := p.Normalize(&link); err != nil {
		return fmt.Errorf("api: link deploy host: %w", err)
	}
	return s.setDeployHost(siteID, &link)
}

// UnlinkDeployHost removes the site's link; the saved token stays for other sites.
func (s *Service) UnlinkDeployHost(siteID string) error { return s.setDeployHost(siteID, nil) }

// linkedDeployHost is the site's link with its provider and saved token; ok is false when any is missing.
func (s *Service) linkedDeployHost(
	siteID string,
) (l DeployHostLink, p deployProvider, token string, ok bool) {
	s.mu.Lock()
	site, found := s.sites[siteID]
	s.mu.Unlock()
	if !found || site.DeployHost == nil {
		return l, nil, "", false
	}
	p, err := s.deployProvider(site.DeployHost.Host)
	if err != nil {
		return l, nil, "", false
	}
	token, has := s.deployToken(site.DeployHost.Host)
	if !has {
		return l, nil, "", false
	}
	return *site.DeployHost, p, token, true
}

// DeployLog reads the tail of a build's log from the linked hosting project.
func (s *Service) DeployLog(ctx context.Context, siteID, deploymentID string) (DeployLog, error) {
	link, p, token, ok := s.linkedDeployHost(siteID)
	if !ok {
		return DeployLog{}, fmt.Errorf(
			"%w: this site isn't linked to a hosting project",
			ErrNotFound,
		)
	}
	lines, total, err := p.Log(ctx, token, link, deploymentID, deployLogTail)
	if err != nil {
		return DeployLog{}, err
	}
	return DeployLog{
		Lines:     lines,
		Total:     total,
		Truncated: total > len(lines),
		URL:       p.URL(link, deploymentID),
	}, nil
}

// directFallback is how long after a commit a direct upload (which carries no commit) still counts as its deploy.
const directFallback = 3 * time.Hour

// deployHostCheck compares the commit rev with the linked project's builds. It matches by commit hash; a
// project deployed by direct upload has none, so the newest upload after the commit counts. ok is false when
// the site has no connection, or nothing can be said (an old commit with no build).
func (s *Service) deployHostCheck(
	ctx context.Context,
	siteID, rev string,
) (c DeployCheck, ok bool) {
	link, p, token, linked := s.linkedDeployHost(siteID)
	if !linked {
		return c, false
	}
	var committed time.Time
	_ = s.withSiteRepo(
		siteID,
		"read commit time",
		func(repo *gitsync.Repo, _ string, _ fs.FS) error {
			committed, _ = repo.CommitTime(rev)
			return nil
		},
	)
	c = DeployCheck{Name: p.CheckName(link)}
	ds, err := p.Builds(ctx, token, link)
	if err != nil {
		c.State, c.Detail = "neutral", "Couldn't ask "+p.Name()+": "+err.Error()
		return c, true
	}
	var match *hosts.DeployBuild
	for i := range ds {
		d := &ds[i]
		if d.CommitHash != "" &&
			(strings.HasPrefix(rev, d.CommitHash) || strings.HasPrefix(d.CommitHash, rev)) {
			match = d
			break
		}
	}
	if match == nil && !committed.IsZero() {
		for i := range ds {
			d := &ds[i]
			if d.CommitHash == "" && d.Environment == "production" &&
				!d.Created.Before(committed.Add(-time.Minute)) &&
				d.Created.Before(committed.Add(directFallback)) {
				match = d
			}
		}
	}
	if match == nil {
		if !committed.IsZero() && time.Since(committed) > 24*time.Hour {
			return c, false // too old to still be building
		}
		c.State, c.Detail = "pending", "Waiting for "+p.Name()+" to build this commit."
		c.URL = p.URL(link, "")
		return c, true
	}
	c.URL, c.LogsID = p.URL(link, match.ID), match.ID
	state, detail := buildState(match, c.Name)
	c.State, c.Detail = state, detail
	return c, true
}

// buildState words a build's state for the deploy panel: success only once the last step succeeded.
func buildState(d *hosts.DeployBuild, name string) (state, detail string) {
	switch {
	case d.Skipped:
		return "neutral", "Skipped."
	case d.Status == "success" && d.Stage == "deploy":
		return "success", "Live on " + name + "."
	case d.Status == "success":
		return "pending", name + " is at the " + stageWord(d.Stage) + " step."
	case d.Status == "failure":
		return "failure", "The " + stageWord(d.Stage) + " step failed."
	case d.Status == "canceled":
		return "neutral", "The deployment was cancelled."
	}
	return "pending", name + " is at the " + stageWord(d.Stage) + " step."
}

func stageWord(s string) string {
	if s == "" {
		return "first"
	}
	return s
}

// DeployRun is one build or deployment on the linked hosting project.
type DeployRun struct {
	ID      string    `json:"id"`
	State   string    `json:"state"`  // success, failure, pending, neutral
	Detail  string    `json:"detail"` // "Live", "Failed at the build step"...
	Branch  string    `json:"branch,omitempty"`
	Commit  string    `json:"commit,omitempty"`
	Message string    `json:"message,omitempty"`
	Trigger string    `json:"trigger,omitempty"` // push, direct upload, deploy hook
	Created time.Time `json:"created"`
	URL     string    `json:"url,omitempty"` // its page on the host's dashboard
}

// DeployHistory is the linked project's newest deploys, newest first, whoever started them. Linked is
// false when the site has no hosting project (or no token on this device).
type DeployHistory struct {
	Linked   bool            `json:"linked"`
	Link     *DeployHostLink `json:"link,omitempty"`
	HostName string          `json:"hostName,omitempty"` // "Cloudflare"
	Label    string          `json:"label,omitempty"`    // "Cloudflare Worker"
	Runs     []DeployRun     `json:"runs"`
	URL      string          `json:"url,omitempty"` // the project's page on the dashboard
}

// GetDeployHistory lists the newest builds of the site's linked hosting project. Read one's log with DeployLog.
func (s *Service) GetDeployHistory(ctx context.Context, siteID string) (DeployHistory, error) {
	link, p, token, ok := s.linkedDeployHost(siteID)
	if !ok {
		return DeployHistory{Runs: []DeployRun{}}, nil
	}
	out := DeployHistory{
		Linked:   true,
		Link:     &link,
		HostName: p.Name(),
		Label:    p.Label(link),
		Runs:     []DeployRun{},
		URL:      p.URL(link, ""),
	}
	ds, err := p.Builds(ctx, token, link)
	if err != nil {
		return DeployHistory{}, err
	}
	for _, d := range ds {
		r := DeployRun{
			ID:      d.ID,
			Branch:  d.Branch,
			Commit:  d.CommitHash,
			Message: firstLine(d.Message),
			Created: d.Created,
			URL:     p.URL(link, d.ID),
		}
		switch d.Trigger {
		case "push":
			r.Trigger = "push"
		case "upload":
			r.Trigger = "direct upload"
		case "hook":
			r.Trigger = "deploy hook"
		}
		switch {
		case d.Skipped:
			r.State, r.Detail = "neutral", "Skipped"
		case d.Status == "success" && d.Stage == "deploy":
			r.State, r.Detail = "success", "Live"
		case d.Status == "failure":
			r.State, r.Detail = "failure", "Failed at the "+stageWord(d.Stage)+" step"
		case d.Status == "canceled":
			r.State, r.Detail = "neutral", "Cancelled"
		default:
			r.State, r.Detail = "pending", "At the "+stageWord(d.Stage)+" step"
		}
		out.Runs = append(out.Runs, r)
	}
	return out, nil
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(strings.TrimSpace(s), "\n")
	return s
}

// RefreshDeployStatus asks the linked hosting project for the published tip's status and stores it, so
// Home and the Overview show it without opening an entry. siteID "" does it for every site with a hosting
// project. It reports whether any site was checked; one site's failure doesn't stop the others.
func (s *Service) RefreshDeployStatus(ctx context.Context, siteID string) (bool, error) {
	var ids []string
	if siteID != "" {
		ids = []string{siteID}
	} else {
		s.mu.Lock()
		for id, st := range s.sites {
			if st.DeployHost != nil {
				ids = append(ids, id)
			}
		}
		s.mu.Unlock()
		sort.Strings(ids)
	}
	var first error
	checked := false
	for _, id := range ids {
		if _, _, _, ok := s.linkedDeployHost(id); !ok {
			continue
		}
		if _, err := s.DeployStatus(ctx, id, ""); err != nil {
			if first == nil {
				first = err
			}
			continue
		}
		checked = true
	}
	return checked, first
}
