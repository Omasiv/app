package api

import (
	"io/fs"
	"path/filepath"
	"strings"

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
			Argv:  []string{"hugo", "server", "--bind", "127.0.0.1", "--port", "{port}", "--disableFastRender"},
			Needs: []PreviewNeed{{Name: "Hugo", Program: "hugo", Command: "brew install hugo", URL: "https://gohugo.io/installation/"}},
		}, true
	case "zola":
		return previewCommand{
			Argv:  []string{"zola", "serve", "--interface", "127.0.0.1", "--port", "{port}"},
			Needs: []PreviewNeed{{Name: "Zola", Program: "zola", Command: "brew install zola", URL: "https://www.getzola.org/documentation/getting-started/installation/"}},
		}, true
	case "jekyll":
		return previewCommand{
			Argv: []string{"bundle", "exec", "jekyll", "serve", "--host", "127.0.0.1", "--port", "{port}", "--livereload"},
			Needs: []PreviewNeed{
				{Name: "Ruby and Bundler", Program: "bundle", Command: "brew install ruby && gem install bundler", URL: "https://jekyllrb.com/docs/installation/"},
				{Name: "Gems", Path: "Gemfile.lock", Command: in + "bundle install", URL: "https://jekyllrb.com/docs/installation/"},
			},
		}, true
	case "astro":
		return previewCommand{
			Argv: []string{"node", "node_modules/astro/astro.js", "dev", "--host", "127.0.0.1", "--port", "{port}"},
			Needs: []PreviewNeed{
				{Name: "Node.js", Program: "node", Command: "brew install node", URL: "https://nodejs.org/en/download"},
				{Name: "Packages", Path: "node_modules", Command: in + "npm install", URL: "https://docs.astro.build/en/install-and-setup/"},
			},
		}, true
	case "eleventy":
		return previewCommand{
			Argv:    []string{"node", "node_modules/@11ty/eleventy/cmd.cjs", "--serve", "--port={port}"},
			Exposed: true, // Eleventy's dev server has no host option on the command line
			Needs: []PreviewNeed{
				{Name: "Node.js", Program: "node", Command: "brew install node", URL: "https://nodejs.org/en/download"},
				{Name: "Packages", Path: "node_modules", Command: in + "npm install", URL: "https://www.11ty.dev/docs/getting-started/"},
			},
		}, true
	}
	return previewCommand{}, false
}
