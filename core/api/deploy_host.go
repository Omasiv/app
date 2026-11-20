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
// Cloudflare Pages is the first.

// DeployHostCloudflare names the Cloudflare Pages connection.
const DeployHostCloudflare = "cloudflare-pages"

const (
	deployHostTokenKey   = "deployhost:cloudflare-pages"
	deployHostAccountKey = "deployhost:cloudflare-pages:account"
	// deployLogTail is how many lines of a build log DeployLog returns.
	deployLogTail = 200
)

// DeployHostLink is the hosting project a site deploys to.
type DeployHostLink struct {
	Host        string `json:"host"` // DeployHostCloudflare
	AccountID   string `json:"accountId"`
	AccountName string `json:"accountName,omitempty"`
	Project     string `json:"project"`
	// Kind is "pages" (default) or "worker" (Workers Builds); Tag is the Worker's tag.
	Kind   string `json:"kind,omitempty"`
	Tag    string `json:"tag,omitempty"`
	Domain string `json:"domain,omitempty"` // the project's address, for display
}

// DeployHostInfo is what the app knows of a site's deploy host connection.
type DeployHostInfo struct {
	// HasToken: a token is saved on this device (one for all sites).
	HasToken bool            `json:"hasToken"`
	Link     *DeployHostLink `json:"link,omitempty"`
}

// DeployHostProject is a project the token can read.
type DeployHostProject struct {
	AccountID   string `json:"accountId"`
	AccountName string `json:"accountName"`
	Project     string `json:"project"`
	Domain      string `json:"domain"`
	Source      string `json:"source"` // "github", "gitlab", or "" for direct upload
	Kind        string `json:"kind"`   // "pages" or "worker"
	Tag         string `json:"tag,omitempty"`
}

// DeployLog is the tail of a deployment's build log.
type DeployLog struct {
	Lines     []string `json:"lines"`
	Total     int      `json:"total"`
	Truncated bool     `json:"truncated"` // earlier lines were left out
	URL       string   `json:"url,omitempty"`
}

func cfErr(err error) error {
	switch {
	case errors.Is(err, hosts.ErrUnauthorized):
		return fmt.Errorf("%w: Cloudflare refused the token; check it and its Pages permission", ErrAuth)
	case errors.Is(err, hosts.ErrForbidden):
		return errors.New("Cloudflare doesn't let this token read Pages; give it the Pages Read permission")
	case errors.Is(err, hosts.ErrRateLimited):
		return errors.New("Cloudflare's API limit is used up for now; try again in a while")
	case errors.Is(err, hosts.ErrNotFound):
		return fmt.Errorf("%w: Cloudflare doesn't show that project or deployment to this token", ErrNotFound)
	}
	return err
}

func (s *Service) deployHostToken() (string, bool) {
	t, err := s.store.Get(deployHostTokenKey)
	if err != nil || t == "" {
		return "", false
	}
	return t, true
}

// GetDeployHost reports whether a Cloudflare token is saved and which project the site is linked to.
func (s *Service) GetDeployHost(siteID string) (DeployHostInfo, error) {
	s.mu.Lock()
	site, ok := s.sites[siteID]
	s.mu.Unlock()
	if !ok {
		return DeployHostInfo{}, ErrNotFound
	}
	_, has := s.deployHostToken()
	info := DeployHostInfo{HasToken: has}
	if site.DeployHost != nil {
		l := *site.DeployHost
		info.Link = &l
	}
	return info, nil
}

// SaveDeployHostToken saves a Cloudflare API token (Pages Read) in the keychain after checking that it
// works; "" removes it. It is never returned by any call.
func (s *Service) SaveDeployHostToken(ctx context.Context, token, accountID string) error {
	token, accountID = strings.TrimSpace(token), strings.TrimSpace(accountID)
	if token == "" {
		for _, k := range []string{deployHostTokenKey, deployHostAccountKey} {
			if err := s.store.Delete(k); err != nil && !errors.Is(err, secrets.ErrNotFound) {
				return fmt.Errorf("api: remove the Cloudflare token: %w", err)
			}
		}
		return nil
	}
	// A token with only "Pages: Read" can't list accounts, so the account ID may be given; it is
	// checked by listing that account's projects.
	if accountID != "" {
		if _, err := s.cf.Projects(ctx, token, accountID); err != nil {
			return cfErr(err)
		}
		if err := s.store.Set(deployHostAccountKey, accountID); err != nil {
			return fmt.Errorf("api: save the Cloudflare account: %w", err)
		}
	} else {
		accounts, err := s.cf.Accounts(ctx, token)
		if err != nil {
			return cfErr(err)
		}
		if len(accounts) == 0 {
			return errors.New("this token can't list your Cloudflare accounts (that needs Account Settings: Read); enter the account ID too, from the Cloudflare dashboard's URL")
		}
		_ = s.store.Delete(deployHostAccountKey)
	}
	if err := s.store.Set(deployHostTokenKey, token); err != nil {
		return fmt.Errorf("api: save the Cloudflare token: %w", err)
	}
	return nil
}

// ListDeployHostProjects lists the Pages projects of every account the saved token can see.
func (s *Service) ListDeployHostProjects(ctx context.Context) ([]DeployHostProject, error) {
	token, ok := s.deployHostToken()
	if !ok {
		return nil, fmt.Errorf("%w: no Cloudflare token is saved", ErrAuth)
	}
	var accounts []hosts.CFAccount
	if id, err := s.store.Get(deployHostAccountKey); err == nil && id != "" {
		accounts = []hosts.CFAccount{{ID: id, Name: id}}
	} else if accounts, err = s.cf.Accounts(ctx, token); err != nil {
		return nil, cfErr(err)
	}
	out := []DeployHostProject{}
	for _, a := range accounts {
		ps, err := s.cf.Projects(ctx, token, a.ID)
		if err != nil {
			return nil, cfErr(err)
		}
		for _, p := range ps {
			out = append(out, DeployHostProject{AccountID: a.ID, AccountName: a.Name, Project: p.Name, Domain: p.Subdomain, Source: p.Source, Kind: "pages"})
		}
		// Workers need other permissions; a token without them still lists its Pages projects.
		if ws, err := s.cf.Workers(ctx, token, a.ID); err == nil {
			for _, w := range ws {
				out = append(out, DeployHostProject{AccountID: a.ID, AccountName: a.Name, Project: w.Name, Tag: w.Tag, Kind: "worker"})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(out[i].AccountName+"/"+out[i].Project) < strings.ToLower(out[j].AccountName+"/"+out[j].Project)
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
	if link.Kind == "" {
		link.Kind = "pages"
	}
	if link.Host != DeployHostCloudflare || link.AccountID == "" || link.Project == "" || (link.Kind != "pages" && link.Kind != "worker") {
		return errors.New("api: link deploy host: choose a Cloudflare Pages project")
	}
	return s.setDeployHost(siteID, &link)
}

// UnlinkDeployHost removes the site's link; the saved token stays for other sites.
func (s *Service) UnlinkDeployHost(siteID string) error { return s.setDeployHost(siteID, nil) }

func dashboardURL(l DeployHostLink, deploymentID string) string {
	if l.Kind == "worker" {
		return "https://dash.cloudflare.com/" + l.AccountID + "/workers/services/view/" + l.Project + "/production/builds"
	}
	u := "https://dash.cloudflare.com/" + l.AccountID + "/pages/view/" + l.Project
	if deploymentID != "" {
		u += "/" + deploymentID
	}
	return u
}

func (s *Service) siteDeployHost(siteID string) (DeployHostLink, string, bool) {
	s.mu.Lock()
	site, ok := s.sites[siteID]
	s.mu.Unlock()
	if !ok || site.DeployHost == nil {
		return DeployHostLink{}, "", false
	}
	token, has := s.deployHostToken()
	if !has {
		return DeployHostLink{}, "", false
	}
	return *site.DeployHost, token, true
}

// DeployLog reads the tail of a deployment's build log from the linked hosting project.
func (s *Service) DeployLog(ctx context.Context, siteID, deploymentID string) (DeployLog, error) {
	link, token, ok := s.siteDeployHost(siteID)
	if !ok {
		return DeployLog{}, fmt.Errorf("%w: this site isn't linked to a hosting project", ErrNotFound)
	}
	var lines []hosts.CFLogLine
	var total int
	var err error
	if link.Kind == "worker" {
		lines, total, err = s.cf.WorkerBuildLogs(ctx, token, link.AccountID, deploymentID, deployLogTail)
	} else {
		lines, total, err = s.cf.Logs(ctx, token, link.AccountID, link.Project, deploymentID, deployLogTail)
	}
	if err != nil {
		return DeployLog{}, cfErr(err)
	}
	out := DeployLog{Lines: make([]string, 0, len(lines)), Total: total, Truncated: total > len(lines), URL: dashboardURL(link, deploymentID)}
	for _, l := range lines {
		out.Lines = append(out.Lines, l.Line)
	}
	return out, nil
}

// directFallback is how long after a commit a direct upload (which carries no commit) still counts as its deploy.
const directFallback = 3 * time.Hour

// deployHostCheck compares the commit rev with the linked project's deployments. It matches by commit
// hash; a project that is deployed by direct upload has none, so the newest upload after the commit counts.
// ok is false when the site has no connection, or nothing can be said (an old commit with no deployment).
func (s *Service) deployHostCheck(ctx context.Context, siteID, rev string) (c DeployCheck, ok bool) {
	link, token, linked := s.siteDeployHost(siteID)
	if !linked {
		return c, false
	}
	var committed time.Time
	_ = s.withSiteRepo(siteID, "read commit time", func(repo *gitsync.Repo, _ string, _ fs.FS) error {
		committed, _ = repo.CommitTime(rev)
		return nil
	})
	var ds []hosts.CFDeployment
	var err error
	c = DeployCheck{Name: "Cloudflare Pages"}
	if link.Kind == "worker" {
		c.Name = "Cloudflare Workers"
		ds, err = s.cf.WorkerBuilds(ctx, token, link.AccountID, link.Tag)
	} else {
		ds, err = s.cf.Deployments(ctx, token, link.AccountID, link.Project, 30)
	}
	if err != nil {
		c.State, c.Detail = "neutral", "Couldn't ask Cloudflare: "+cfErr(err).Error()
		return c, true
	}
	var match *hosts.CFDeployment
	for i := range ds {
		d := &ds[i]
		if d.CommitHash != "" && (strings.HasPrefix(rev, d.CommitHash) || strings.HasPrefix(d.CommitHash, rev)) {
			match = d
			break
		}
	}
	if match == nil && !committed.IsZero() {
		for i := range ds {
			d := &ds[i]
			if d.CommitHash == "" && d.Environment == "production" && !d.Created.Before(committed.Add(-time.Minute)) && d.Created.Before(committed.Add(directFallback)) {
				match = d
			}
		}
	}
	if match == nil {
		if !committed.IsZero() && time.Since(committed) > 24*time.Hour {
			return c, false // too old to still be building
		}
		c.State, c.Detail = "pending", "Waiting for Cloudflare to build this commit."
		c.URL = dashboardURL(link, "")
		return c, true
	}
	c.URL, c.LogsID = dashboardURL(link, match.ID), match.ID
	switch match.Status {
	case "success":
		c.State = "success"
		if match.Stage == "deploy" {
			c.Detail = "Live on " + c.Name + "."
		} else {
			c.State, c.Detail = "pending", "Cloudflare is at the "+stageName(match.Stage)+" step."
		}
	case "failure":
		c.State, c.Detail = "failure", "The "+stageName(match.Stage)+" step failed."
	case "canceled":
		c.State, c.Detail = "neutral", "The deployment was cancelled."
	default:
		c.State, c.Detail = "pending", "Cloudflare is at the "+stageName(match.Stage)+" step."
	}
	if match.Skipped {
		c.State, c.Detail = "neutral", "Cloudflare skipped this build."
	}
	return c, true
}

func stageName(s string) string {
	switch s {
	case "queued":
		return "queue"
	case "initialize":
		return "start-up"
	case "clone_repo":
		return "clone"
	case "build":
		return "build"
	case "deploy":
		return "deploy"
	}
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
	Trigger string    `json:"trigger,omitempty"` // push, direct upload, deploy hook...
	Created time.Time `json:"created"`
	URL     string    `json:"url,omitempty"` // its page on the host's dashboard
}

// DeployHistory is the linked project's newest deploys, newest first, whoever started them. Linked is
// false when the site has no hosting project (or no token on this device).
type DeployHistory struct {
	Linked bool            `json:"linked"`
	Link   *DeployHostLink `json:"link,omitempty"`
	Runs   []DeployRun     `json:"runs"`
	URL    string          `json:"url,omitempty"` // the project's page on the dashboard
}

// GetDeployHistory lists the newest deploys of the site's linked hosting project. Read one's log with DeployLog.
func (s *Service) GetDeployHistory(ctx context.Context, siteID string) (DeployHistory, error) {
	link, token, ok := s.siteDeployHost(siteID)
	if !ok {
		return DeployHistory{Runs: []DeployRun{}}, nil
	}
	out := DeployHistory{Linked: true, Link: &link, Runs: []DeployRun{}, URL: dashboardURL(link, "")}
	var ds []hosts.CFDeployment
	var err error
	if link.Kind == "worker" {
		ds, err = s.cf.WorkerBuilds(ctx, token, link.AccountID, link.Tag)
	} else {
		ds, err = s.cf.Deployments(ctx, token, link.AccountID, link.Project, 30)
	}
	if err != nil {
		return DeployHistory{}, cfErr(err)
	}
	for _, d := range ds {
		r := DeployRun{ID: d.ID, Branch: d.Branch, Commit: d.CommitHash, Message: firstLine(d.Message), Created: d.Created, URL: dashboardURL(link, d.ID)}
		switch d.Trigger {
		case "ad_hoc":
			r.Trigger = "direct upload"
		case "deploy_hook":
			r.Trigger = "deploy hook"
		case "":
		default:
			r.Trigger = "push"
		}
		switch {
		case d.Skipped:
			r.State, r.Detail = "neutral", "Skipped"
		case d.Status == "success" && d.Stage == "deploy":
			r.State, r.Detail = "success", "Live"
		case d.Status == "failure":
			r.State, r.Detail = "failure", "Failed at the "+stageName(d.Stage)+" step"
		case d.Status == "canceled":
			r.State, r.Detail = "neutral", "Cancelled"
		default:
			r.State, r.Detail = "pending", "At the "+stageName(d.Stage)+" step"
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
		if _, _, ok := s.siteDeployHost(id); !ok {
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
