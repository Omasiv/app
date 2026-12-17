// Package site is the product layer over core/repo (ADR 0005): drafts, save, sync, publish and
// conflicts. It knows what a draft is; repo knows only git. Modes other than one clone with
// drafts are out of scope for v1 (ADR 0009).
package site

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Omasiv/app/core/repo"
	"github.com/go-git/go-git/v6/plumbing"
)

// Config names the publish branch and the draft namespace (ADR 0008).
type Config struct {
	// Branch is the publish branch that a build serves, for example "main".
	Branch string
	// Prefix namespaces the drafts, so draft branches are <Prefix>/drafts/<collection>/<slug>.
	Prefix string
}

// Site is one site repository with its drafts.
type Site struct {
	r   *repo.Repo
	cfg Config
}

// ErrNoDraft is returned when the named draft exists neither here nor on origin.
var ErrNoDraft = errors.New("site: no such draft")

// ErrNoPublishBranch is returned when origin has no publish branch to build on.
var ErrNoPublishBranch = errors.New("site: publish branch not found on origin")

// New wraps a repo for the product layer. It checks the config; it does not touch the network.
func New(r *repo.Repo, cfg Config) (*Site, error) {
	if cfg.Branch == "" || strings.ContainsAny(cfg.Branch, " \t\n~^:?*[\\") {
		return nil, fmt.Errorf("site: invalid publish branch %q", cfg.Branch)
	}
	if cfg.Prefix == "" || strings.HasPrefix(cfg.Prefix, "/") || strings.HasSuffix(cfg.Prefix, "/") ||
		strings.ContainsAny(cfg.Prefix, " \t\n~^:?*[\\") {
		return nil, fmt.Errorf("site: invalid draft prefix %q", cfg.Prefix)
	}
	return &Site{r: r, cfg: cfg}, nil
}

// checkName accepts a draft name of the form <collection>/<slug>: two non-empty segments, neither
// "." or "..".
func checkName(name string) error {
	parts := strings.Split(name, "/")
	if len(parts) != 2 {
		return fmt.Errorf("site: draft name %q must be <collection>/<slug>", name)
	}
	for _, p := range parts {
		if p == "" || p == "." || p == ".." || strings.ContainsAny(p, " \t\n~^:?*[\\") {
			return fmt.Errorf("site: draft name %q has an invalid part %q", name, p)
		}
	}
	return nil
}

// Ref names. Local drafts are branches under refs/heads; their origin copies are the
// remote-tracking refs that Fetch maintains.
const remoteName = "origin"

func (s *Site) publishRef() string { return "refs/heads/" + s.cfg.Branch }

func (s *Site) publishTrackingRef() string {
	return "refs/remotes/" + remoteName + "/" + s.cfg.Branch
}

func (s *Site) draftRef(name string) string {
	return "refs/heads/" + s.cfg.Prefix + "/drafts/" + name
}

func (s *Site) remoteDraftRef(name string) string {
	return "refs/remotes/" + remoteName + "/" + s.cfg.Prefix + "/drafts/" + name
}

func (s *Site) localDraftPrefix() string { return "refs/heads/" + s.cfg.Prefix + "/drafts/" }
func (s *Site) remoteDraftPrefix() string {
	return "refs/remotes/" + remoteName + "/" + s.cfg.Prefix + "/drafts/"
}

// localTip returns the local draft's tip, and whether a local draft exists.
func (s *Site) localTip(name string) (plumbing.Hash, bool, error) {
	refs, err := s.r.Refs(s.draftRef(name))
	if err != nil {
		return plumbing.ZeroHash, false, err
	}
	h, ok := refs[s.draftRef(name)]
	return h, ok, nil
}
