package api

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// Preview states (ADR 0031).
const (
	PreviewUnavailable = "unavailable" // no runner on this device, or the generator is not one we can run
	PreviewMissing     = "missing"     // a program or install step is missing; Needs says which
	PreviewStarting    = "starting"
	PreviewReady       = "ready" // URL answers
	PreviewFailed      = "failed"
	PreviewStopped     = "stopped" // never started, or stopped
)

// PreviewNeed is something the generator needs before it can run, and how to
// get it. The app never runs the command; the user does.
type PreviewNeed struct {
	Name    string `json:"name"`              // "Hugo", "Packages"
	Program string `json:"program,omitempty"` // a program that must be on the PATH
	Path    string `json:"path,omitempty"`    // a file or folder that must exist in the workspace
	Command string `json:"command"`           // what to run to get it, to copy
	URL     string `json:"url"`               // the install page
}

// previewCommand is how to run one generator's development server.
type previewCommand struct {
	// Argv starts the server bound to 127.0.0.1; "{port}" is replaced by the
	// shell with a free port.
	Argv  []string
	Needs []PreviewNeed
	// Exposed: the generator's server cannot be told to bind 127.0.0.1 only,
	// so it listens on the network too. The preview says so.
	Exposed bool
}

// detectGenerator names the generator that builds the site, or "" when it is
// not one of the built-in adapters' (the generic adapter does not count).
func detectGenerator(site fs.FS) string {
	for _, a := range schema.Adapters() {
		if a.Name() != schema.Generic().Name() && a.Detect(site) {
			return a.Name()
		}
	}
	return ""
}

// shellQuote quotes p for a POSIX shell command shown to the user.
func shellQuote(p string) string { return "'" + strings.ReplaceAll(p, "'", `'\''`) + "'" }

// previewCommandFor is the command and needs for a generator running in dir
// (the preview workspace); ok is false for a generator it cannot run.
func previewCommandFor(generator, dir string) (previewCommand, bool) {
	in := "cd " + shellQuote(filepath.ToSlash(dir)) + " && "
	switch generator {
	case "hugo":
		return previewCommand{
			Argv: []string{
				"hugo",
				"server",
				"--bind",
				"127.0.0.1",
				"--port",
				"{port}",
				"--disableFastRender",
			},
			Needs: []PreviewNeed{
				{
					Name:    "Hugo",
					Program: "hugo",
					Command: "brew install hugo",
					URL:     "https://gohugo.io/installation/",
				},
			},
		}, true
	case "zola":
		return previewCommand{
			Argv: []string{"zola", "serve", "--interface", "127.0.0.1", "--port", "{port}"},
			Needs: []PreviewNeed{
				{
					Name:    "Zola",
					Program: "zola",
					Command: "brew install zola",
					URL:     "https://www.getzola.org/documentation/getting-started/installation/",
				},
			},
		}, true
	case "jekyll":
		return previewCommand{
			Argv: []string{
				"bundle",
				"exec",
				"jekyll",
				"serve",
				"--host",
				"127.0.0.1",
				"--port",
				"{port}",
				"--livereload",
			},
			Needs: []PreviewNeed{
				{
					Name:    "Ruby and Bundler",
					Program: "bundle",
					Command: "brew install ruby && gem install bundler",
					URL:     "https://jekyllrb.com/docs/installation/",
				},
				{
					Name:    "Gems",
					Path:    "Gemfile.lock",
					Command: in + "bundle install",
					URL:     "https://jekyllrb.com/docs/installation/",
				},
			},
		}, true
	case "astro":
		return previewCommand{
			Argv: []string{
				"node",
				"{bin:astro:astro}",
				"dev",
				"--host",
				"127.0.0.1",
				"--port",
				"{port}",
			},
			Needs: []PreviewNeed{
				{
					Name:    "Node.js",
					Program: "node",
					Command: "brew install node",
					URL:     "https://nodejs.org/en/download",
				},
				{
					Name:    "Packages",
					Path:    "node_modules",
					Command: in + "npm install",
					URL:     "https://docs.astro.build/en/install-and-setup/",
				},
			},
		}, true
	case "eleventy":
		return previewCommand{
			Argv: []string{
				"node",
				"{bin:@11ty/eleventy:eleventy}",
				"--serve",
				"--port={port}",
			},
			Exposed: true, // Eleventy's dev server has no host option on the command line
			Needs: []PreviewNeed{
				{
					Name:    "Node.js",
					Program: "node",
					Command: "brew install node",
					URL:     "https://nodejs.org/en/download",
				},
				{
					Name:    "Packages",
					Path:    "node_modules",
					Command: in + "npm install",
					URL:     "https://www.11ty.dev/docs/getting-started/",
				},
			},
		}, true
	}
	return previewCommand{}, false
}

// PreviewRunner starts and checks a generator's development server. Core
// never starts a process: the shell implements this (ADR 0031). A device with
// no runner reports the preview as unavailable.
type PreviewRunner interface {
	// Missing returns the needs that are not met in dir: a program not on the
	// PATH, or a file or folder not in dir.
	Missing(ctx context.Context, dir string, needs []PreviewNeed) ([]PreviewNeed, error)
	// Start runs argv in dir, replacing "{port}" with a free port, and returns
	// once the server answers. If it exits or does not answer in time, the
	// error is a *PreviewStartError carrying the end of its output. ctx
	// cancels a start in progress; the process outlives ctx once started.
	Start(ctx context.Context, dir string, argv []string) (PreviewProcess, error)
}

// PreviewProcess is a running generator server.
type PreviewProcess interface {
	URL() string           // http://127.0.0.1:PORT
	Done() <-chan struct{} // closed when the process has ended
	Err() error            // why it ended; valid after Done is closed
	Stop() error           // ends it and its children
	Log() string           // the tail of its output
}

// PreviewStartError is a start that failed, with what the generator printed.
type PreviewStartError struct {
	Err error
	Log string
}

func (e *PreviewStartError) Error() string { return e.Err.Error() }
func (e *PreviewStartError) Unwrap() error { return e.Err }

// PreviewLimit is something the preview lacks, in plain words.
type PreviewLimit struct {
	Kind      string   `json:"kind"` // "large", "submodule" or "network"
	Text      string   `json:"text"`
	Count     int      `json:"count,omitempty"`
	Paths     []string `json:"paths,omitempty"` // the first few
	Fetchable bool     `json:"fetchable"`       // GetCompleteSite can fix it
}

// PreviewStatus is where a site's preview is.
type PreviewStatus struct {
	State     string         `json:"state"`
	Generator string         `json:"generator,omitempty"`
	URL       string         `json:"url,omitempty"`     // ready
	Message   string         `json:"message,omitempty"` // unavailable and failed: why
	Log       string         `json:"log,omitempty"`     // failed: the end of the generator's output
	Needs     []PreviewNeed  `json:"needs"`             // missing: what to get; never null
	Limits    []PreviewLimit `json:"limits"`            // never null
}

// PreviewPage is where to point the preview frame for an entry.
type PreviewPage struct {
	URL  string `json:"url"`
	Note string `json:"note,omitempty"` // why it is the front page, not the entry's own page
}

type previewRun struct {
	state, generator, url, message, log string
	needs                               []PreviewNeed
	limits                              []PreviewLimit
	proc                                PreviewProcess
	cancel                              context.CancelFunc
	gen                                 int // changes on every start and stop, so a late goroutine can tell it is stale
	dir                                 string
}

func (r *previewRun) status() PreviewStatus {
	st := PreviewStatus{
		State: r.state, Generator: r.generator, URL: r.url, Message: r.message, Log: r.log,
		Needs: append([]PreviewNeed{}, r.needs...), Limits: append([]PreviewLimit{}, r.limits...),
	}
	if st.State == "" {
		st.State = PreviewStopped
	}
	return st
}

const maxLimitPaths = 5

func previewLimits(res workspaceResult, generator string, exposed bool) []PreviewLimit {
	out := []PreviewLimit{}
	first := func(p []string) []string { return append([]string(nil), p[:min(len(p), maxLimitPaths)]...) }
	if n := len(res.NotOnDevice); n > 0 {
		text := fmt.Sprintf(
			"%d files over 1 MB are not on this device; the preview will show them missing.",
			n,
		)
		if n == 1 {
			text = "1 file over 1 MB is not on this device; the preview will show it missing."
		}
		out = append(
			out,
			PreviewLimit{
				Kind:      "large",
				Text:      text,
				Count:     n,
				Paths:     first(res.NotOnDevice),
				Fetchable: true,
			},
		)
	}
	if n := len(res.Submodules); n > 0 {
		text := fmt.Sprintf(
			"%d folders are submodules, which this app does not fetch. A site that needs them may fail to build or look bare.",
			n,
		)
		if n == 1 {
			text = fmt.Sprintf(
				"The folder %s is a submodule, which this app does not fetch. A site that needs it may fail to build or look bare.",
				res.Submodules[0],
			)
		}
		out = append(
			out,
			PreviewLimit{Kind: "submodule", Text: text, Count: n, Paths: first(res.Submodules)},
		)
	}
	if exposed {
		out = append(
			out,
			PreviewLimit{
				Kind: "network",
				Text: strings.ToUpper(
					generator[:1],
				) + generator[1:] + "'s preview server cannot be limited to this computer, so other devices on your network can open the preview.",
			},
		)
	}
	return out
}

// PreviewStatus reports where the site's preview is; a site never started is "stopped".
func (s *Service) PreviewStatus(siteID string) PreviewStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r := s.previews[siteID]; r != nil {
		return r.status()
	}
	return (&previewRun{}).status()
}

// StartPreview prepares the site's workspace and starts its generator in the
// background; poll PreviewStatus. It is one run per site: while a preview is
// starting or ready it does nothing. When something is missing the state is
// "missing" with what to get, and calling it again checks again.
func (s *Service) StartPreview(ctx context.Context, siteID string) error {
	s.mu.Lock()
	_, ok := s.sites[siteID]
	s.mu.Unlock()
	if !ok {
		return ErrNotFound
	}
	s.mu.Lock()
	run := s.previews[siteID]
	if run == nil {
		run = &previewRun{}
		s.previews[siteID] = run
	}
	if run.state == PreviewStarting || run.state == PreviewReady {
		s.mu.Unlock()
		return nil
	}
	s.mu.Unlock()
	set := func(f func(r *previewRun)) {
		s.mu.Lock()
		defer s.mu.Unlock()
		*run = previewRun{gen: run.gen + 1, dir: run.dir}
		f(run)
	}
	if s.previewRunner == nil {
		set(func(r *previewRun) {
			r.state, r.message = PreviewUnavailable, "A site's generator can't be run on this device."
		})
		return nil
	}
	dir := s.previewDir(siteID)
	var gen string
	var res workspaceResult
	err := s.withSiteFS(siteID, "prepare preview", func(site fs.FS) (err error) {
		if gen = detectGenerator(site); gen == "" {
			return nil
		}
		res, err = syncWorkspace(site, dir)
		return err
	})
	if err != nil {
		set(func(r *previewRun) { r.state, r.message = PreviewFailed, err.Error() })
		return nil
	}
	cmd, ok := previewCommandFor(gen, dir)
	if !ok {
		set(func(r *previewRun) {
			r.state, r.message = PreviewUnavailable, "The site's generator isn't one the preview can run yet."
		})
		return nil
	}
	missing, err := s.previewRunner.Missing(ctx, dir, cmd.Needs)
	if err != nil {
		set(
			func(r *previewRun) { r.state, r.message, r.generator = PreviewFailed, err.Error(), gen },
		)
		return nil
	}
	limits := previewLimits(res, gen, cmd.Exposed)
	if len(missing) > 0 {
		set(func(r *previewRun) {
			r.state, r.generator, r.needs, r.limits, r.dir = PreviewMissing, gen, missing, limits, dir
		})
		return nil
	}
	runCtx, cancel := context.WithCancel(context.Background())
	var gn int
	set(func(r *previewRun) {
		r.state, r.generator, r.limits, r.dir, r.cancel = PreviewStarting, gen, limits, dir, cancel
		gn = r.gen
	})
	go s.runPreview(runCtx, run, gn, dir, cmd)
	return nil
}

// runPreview starts the process and then watches it. gn is the run's
// generation when it started: if it has changed, the preview was stopped or
// restarted and this goroutine must not touch the state.
func (s *Service) runPreview(
	ctx context.Context,
	run *previewRun,
	gn int,
	dir string,
	cmd previewCommand,
) {
	argv, err := resolveBins(dir, cmd.Argv)
	var proc PreviewProcess
	if err == nil {
		proc, err = s.previewRunner.Start(ctx, dir, argv)
	}
	s.mu.Lock()
	if run.gen != gn {
		s.mu.Unlock()
		if proc != nil {
			_ = proc.Stop()
		}
		return
	}
	if err != nil {
		run.state, run.message, run.cancel = PreviewFailed, err.Error(), nil
		var se *PreviewStartError
		if errors.As(err, &se) {
			run.log = se.Log
		}
		s.mu.Unlock()
		return
	}
	run.state, run.url, run.proc = PreviewReady, proc.URL(), proc
	s.mu.Unlock()

	<-proc.Done()
	s.mu.Lock()
	defer s.mu.Unlock()
	if run.gen != gn {
		return
	}
	run.state, run.url, run.proc, run.cancel = PreviewFailed, "", nil, nil
	run.message, run.log = "The preview stopped.", proc.Log()
	if e := proc.Err(); e != nil {
		run.message = "The preview stopped: " + e.Error()
	}
}

// StopPreview stops the site's preview; it does nothing when none runs.
func (s *Service) StopPreview(siteID string) {
	s.mu.Lock()
	run := s.previews[siteID]
	if run == nil || run.state == "" || run.state == PreviewStopped {
		s.mu.Unlock()
		return
	}
	proc, cancel := run.proc, run.cancel
	*run = previewRun{gen: run.gen + 1, state: PreviewStopped, dir: run.dir}
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if proc != nil {
		_ = proc.Stop()
	}
}

// RestartPreview stops the site's generator and starts it again, for when it needs to see files
// it only reads at start (Astro's image pipeline, a changed config).
func (s *Service) RestartPreview(ctx context.Context, siteID string) error {
	s.StopPreview(siteID)
	return s.StartPreview(ctx, siteID)
}

// StopPreviews stops every site's preview; shells call it when the app quits.
func (s *Service) StopPreviews() {
	s.mu.Lock()
	ids := make([]string, 0, len(s.previews))
	for id := range s.previews {
		ids = append(ids, id)
	}
	s.mu.Unlock()
	for _, id := range ids {
		s.StopPreview(id)
	}
}

// UpdatePreview writes the entry as the editor has it, saved or not, into the
// preview's workspace, so the generator's own watcher rebuilds the page. It
// saves nothing. The edit applies to the entry's draft if it has one, else its
// published file; a new entry gets the file it would have.
func (s *Service) UpdatePreview(siteID string, e EntryEdit) error {
	s.mu.Lock()
	run := s.previews[siteID]
	var dir string
	if run != nil {
		dir = run.dir
	}
	s.mu.Unlock()
	if dir == "" {
		return errors.New("the preview has not started")
	}
	return s.withSiteRepo(
		siteID,
		"update preview",
		func(repo *gitsync.Repo, _ string, site fs.FS) error {
			c, err := findCollection(site, e.Ref.Collection)
			if err != nil {
				return err
			}
			drafts, err := draftViews(repo)
			if err != nil {
				return err
			}
			var p string
			var src []byte
			if e.New {
				if p, _, err = s.newEntryPath(c, e.Slug, e.Fields, site, drafts); err != nil {
					return err
				}
			} else {
				if p, err = checkEntryPath(c, e.Ref.Path); err != nil {
					return err
				}
				from := site
				if d, ok := draftFor(drafts, p); ok {
					from = d.fs
				}
				if src, err = fs.ReadFile(from, p); err != nil {
					return err
				}
			}
			data, err := applyEdit(c, src, e)
			if err != nil {
				return err
			}
			if err := writeWorkspaceFile(dir, p, data); err != nil {
				return err
			}
			return addToManifest(dir, p)
		},
	)
}

// PreviewPage is the address to show for an entry: the preview's address plus
// the entry's page address (ADR 0029). An entry with no address, or whose
// collection has no page address rule, opens the front page and says why.
func (s *Service) PreviewPage(siteID string, ref EntryRef) (PreviewPage, error) {
	st := s.PreviewStatus(siteID)
	if st.State != PreviewReady {
		return PreviewPage{}, errors.New("the preview is not running")
	}
	base := strings.TrimRight(st.URL, "/")
	page := PreviewPage{
		URL:  base + "/",
		Note: "This entry has no page address, so the front page is shown. Set the collection's page address in Settings.",
	}
	err := s.withSiteFS(siteID, "preview page", func(site fs.FS) error {
		c, err := findCollection(site, ref.Collection)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		fields := map[string]any{}
		if data, err := fs.ReadFile(site, ref.Path); err == nil {
			if doc, err := frontmatterFields(data); err == nil {
				fields = doc
			}
		}
		if addrs := entryAddresses(c, ref.Path, fields); len(addrs) > 0 {
			page = PreviewPage{URL: base + addrs[0]}
		}
		return nil
	})
	return page, err
}

// GetCompleteSite fetches the files the clone left out (the user chose this)
// and rebuilds the workspace with them. Submodules are not fetched.
func (s *Service) GetCompleteSite(ctx context.Context, siteID string) (PreviewStatus, error) {
	s.mu.Lock()
	run := s.previews[siteID]
	var dir, gen string
	if run != nil {
		dir, gen = run.dir, run.generator
	}
	s.mu.Unlock()
	if dir == "" {
		return PreviewStatus{}, errors.New("the preview has not started")
	}
	var res workspaceResult
	err := s.withSiteRepo(
		siteID,
		"get complete site",
		func(repo *gitsync.Repo, rev string, site fs.FS) error {
			first, err := syncWorkspace(site, dir)
			if err != nil {
				return err
			}
			for _, p := range first.NotOnDevice {
				if _, err := repo.FetchFile(ctx, rev, p); err != nil {
					return fmt.Errorf("fetch %s: %w", p, err)
				}
			}
			res, err = syncWorkspace(site, dir)
			return err
		},
	)
	if err != nil {
		return PreviewStatus{}, err
	}
	// The files that just arrived (images, data) may only be read when the server starts:
	// restart a running one so the preview sees the whole site.
	s.mu.Lock()
	running := s.previews[siteID] != nil &&
		(s.previews[siteID].state == PreviewReady || s.previews[siteID].state == PreviewStarting)
	s.mu.Unlock()
	if running {
		if err := s.RestartPreview(ctx, siteID); err != nil {
			return PreviewStatus{}, err
		}
	}
	cmd, _ := previewCommandFor(gen, dir)
	s.mu.Lock()
	defer s.mu.Unlock()
	if run = s.previews[siteID]; run != nil {
		run.limits = previewLimits(res, gen, cmd.Exposed)
		return run.status(), nil
	}
	return PreviewStatus{}, nil
}

// frontmatterFields reads a file's frontmatter values.
func frontmatterFields(data []byte) (map[string]any, error) {
	doc, err := frontmatter.Parse(data)
	if err != nil {
		return nil, err
	}
	return doc.Fields(), nil
}
