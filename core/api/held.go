package api

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// Held changes (ADR 0062): every write to a site's publish branch commits on
// this device and waits, so a site with CI builds once per push the user
// asks for (Push changes, or a Publish, which carries them).

// HeldChange is one change on the publish branch that is not on the host yet.
type HeldChange struct {
	Rev     string    `json:"rev"`
	Message string    `json:"message"`
	Paths   []string  `json:"paths"`
	Labels  []string  `json:"labels"` // what each path is, for people: an entry's title, "SEO settings"
	At      time.Time `json:"at"`
	// Quiet: a link written back after a cross-post. It goes with the next
	// push, but is not counted in SiteSummary.Held.
	Quiet bool `json:"quiet"`
	// Blocked lists paths that also changed on the host; resolve with
	// ResolveHeld before pushing.
	Blocked []string `json:"blocked,omitempty"`
}

// PushHeldResult is what PushHeld sent.
type PushHeldResult struct {
	Rev    string `json:"rev"`    // the host's new publish-branch tip; "" when nothing was waiting
	Pushed int    `json:"pushed"` // how many changes went out
}

// ListHeld lists the site's waiting changes, oldest first. Never null.
func (s *Service) ListHeld(siteID string) ([]HeldChange, error) {
	out := []HeldChange{}
	err := s.withSiteRepo(siteID, "list waiting changes",
		func(repo *gitsync.Repo, _ string, site fs.FS) error {
			held, err := repo.HeldMain()
			if err != nil {
				return err
			}
			var cols []schema.Collection
			if sch, err := schema.Load(site); err == nil {
				cols = sch.Collections
			}
			for _, h := range held {
				labels := make([]string, len(h.Paths))
				for i, p := range h.Paths {
					labels[i] = heldLabel(site, cols, p)
				}
				out = append(out, HeldChange{
					Rev: h.Rev, Message: strings.TrimSpace(h.Message), Paths: h.Paths,
					Labels: labels, At: h.At, Quiet: h.Quiet, Blocked: h.Blocked,
				})
			}
			return nil
		})
	return out, err
}

// heldLabel names path p for people.
func heldLabel(site fs.FS, cols []schema.Collection, p string) string {
	for _, c := range cols {
		if _, err := checkEntryPath(c, p); err == nil {
			if t := summarise(site, p).Title; t != "" {
				return t
			}
		}
	}
	switch {
	case path.Base(p) == "pressroom.yml":
		return "Collections"
	case strings.HasPrefix(p, ".pressroom/") && strings.HasSuffix(p, ".yml"):
		name := strings.TrimSuffix(path.Base(p), ".yml")
		return strings.ToUpper(name[:1]) + name[1:] + " settings"
	case strings.Contains(p, "robots.txt") || strings.Contains(p, "sitemap"):
		return "SEO settings"
	}
	return p
}

// heldCount is how many non-quiet changes wait on the site, for the pill.
func heldCount(repo *gitsync.Repo) int {
	held, err := repo.HeldMain()
	if err != nil {
		return 0
	}
	n := 0
	for _, h := range held {
		if !h.Quiet {
			n++
		}
	}
	return n
}

// PushHeld sends every waiting change in one push: one build. The deploy
// marker, when the site has one, gets a fresh token in the last change. A
// change that clashes with the host is a tagged conflict (see ListHeld's
// Blocked); offline it is ErrOffline and nothing changes.
func (s *Service) PushHeld(ctx context.Context, siteID string) (PushHeldResult, error) {
	var out PushHeldResult
	if _, ok := s.localSiteOf(siteID); ok { // a local site's writes are already on its branch
		return out, nil
	}
	err := s.withSiteRepo(siteID, "push changes",
		func(repo *gitsync.Repo, _ string, site fs.FS) error {
			held, err := repo.HeldMain()
			if err != nil {
				return err
			}
			rev, err := repo.PushMain(ctx, markerFiles(site))
			if err != nil {
				if errors.Is(err, gitsync.ErrConflict) {
					var ce *gitsync.ConflictError
					p := ""
					if errors.As(err, &ce) {
						p = ce.Path
					}
					return conflictErr(err, p)
				}
				return authErr(err)
			}
			out = PushHeldResult{Rev: rev, Pushed: len(held)}
			return nil
		})
	return out, err
}

// DiscardHeld throws away one waiting change by rev, or all of them with
// "all". It uses no network.
func (s *Service) DiscardHeld(siteID, rev string) error {
	if rev == "all" {
		rev = ""
	}
	return s.withSiteRepo(siteID, "discard waiting changes",
		func(repo *gitsync.Repo, _ string, _ fs.FS) error {
			return repo.DiscardHeld(rev)
		})
}

// ResolveHeld settles a waiting change that clashes with the host: "mine"
// keeps it (the next push writes it over the host's version), "theirs"
// throws it away.
func (s *Service) ResolveHeld(siteID, rev, choice string) error {
	if choice != "mine" && choice != "theirs" {
		return errors.New(`choose "mine" or "theirs"`)
	}
	return s.withSiteRepo(siteID, "resolve waiting change",
		func(repo *gitsync.Repo, _ string, _ fs.FS) error {
			return repo.ResolveHeld(rev, choice)
		})
}

// heldTip is the newest waiting change, for an offline publish request to
// carry only what was waiting when it was asked for; gitsync.HeldNone if nothing was.
func heldTip(repo *gitsync.Repo) string {
	held, err := repo.HeldMain()
	if err != nil || len(held) == 0 {
		return gitsync.HeldNone
	}
	return held[len(held)-1].Rev
}
