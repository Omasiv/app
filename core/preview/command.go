// Package preview prepares a live preview (ADR 0267): a folder with the site's files, and the command that serves it with
// the site's own generator. It starts nothing. The shell checks for the programs and runs the command (ADR 0011).
package preview

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Need is something the generator needs, and how the person gets it. The app never runs Command.
type Need struct {
	Name    string
	Program string // a program the shell looks for; "" for a step that is known to be missing from the folder
	Command string
	URL     string
}

// Command is how to serve a site.
type Command struct {
	// Argv runs in the folder, with "{port}" replaced by a free port. It is empty while the folder lacks a step.
	Argv []string
	// Needs has every program, and each step the folder lacks.
	Needs []Need
	// Exposed says the generator can't be told to answer this computer only.
	Exposed bool
}

// Supports says whether a generator has a preview.
func Supports(generator string) bool {
	return slices.Contains([]string{"astro", "eleventy", "hugo", "jekyll", "zola"}, generator)
}

// CommandFor is how generator serves the site in dir.
func CommandFor(generator string, site fs.FS, dir string) (c Command, err error) {
	in := "cd '" + strings.ReplaceAll(dir, "'", `'\''`) + "' && "
	switch generator {
	case "hugo":
		return Command{
			Argv:  []string{"hugo", "server", "--bind", "127.0.0.1", "--port", "{port}", "--disableFastRender", "--buildDrafts", "--buildFuture"},
			Needs: []Need{{"Hugo", "hugo", "brew install hugo", "https://gohugo.io/installation/"}},
		}, nil
	case "zola":
		return Command{
			Argv:  []string{"zola", "serve", "--interface", "127.0.0.1", "--port", "{port}", "--drafts"},
			Needs: []Need{{"Zola", "zola", "brew install zola", "https://www.getzola.org/documentation/getting-started/installation/"}},
		}, nil
	case "jekyll":
		const page = "https://jekyllrb.com/docs/installation/"
		c.Needs = []Need{{"Ruby and Bundler", "bundle", "brew install ruby && gem install bundler", page}}
		_, err := os.Stat(filepath.Join(dir, "Gemfile.lock"))
		if errors.Is(err, fs.ErrNotExist) {
			c.Needs = append(c.Needs, Need{"Gems", "", in + "bundle install", page})
			return c, nil
		}
		c.Argv = []string{
			"bundle", "exec", "jekyll", "serve", "--host", "127.0.0.1", "--port", "{port}", "--livereload",
			"--drafts", "--unpublished", "--future",
		}
		return c, err
	case "astro":
		c, err = nodeCommand(site, dir, in, "astro", "astro", "https://docs.astro.build/en/install-and-setup/",
			"dev", "--host", "127.0.0.1", "--port", "{port}",
			"--ignore-lock") // or it can go to the background by itself, or refuse to start after a crash
		return c, err
	case "eleventy":
		c, err = nodeCommand(site, dir, in, "@11ty/eleventy", "eleventy", "https://www.11ty.dev/docs/getting-started/",
			"--serve", "--port={port}")
		c.Exposed = true // its server has no option for the host
		return c, err
	}
	return Command{}, fmt.Errorf("preview: %q has no preview", generator)
}

// nodeCommand runs the script a package names, from the site's own packages.
func nodeCommand(site fs.FS, dir, in, pkg, name, page string, args ...string) (Command, error) {
	c := Command{Needs: []Need{{"Node.js", "node", "brew install node", "https://nodejs.org/en/download"}}}
	script, err := packageScript(dir, pkg, name)
	if errors.Is(err, fs.ErrNotExist) {
		m := packageManager(site)
		if m.brew != "" {
			c.Needs = append(c.Needs, Need{m.name, m.name, m.brew, m.url})
		}
		c.Needs = append(c.Needs, Need{"Site packages", "", in + m.name + " install", page})
		return c, nil
	}
	if err != nil {
		return Command{}, err
	}
	c.Argv = append([]string{"node", script}, args...)
	return c, nil
}

// manager is a Node package manager. npm comes with Node, so it has no install command of its own.
type manager struct {
	name, brew, url string
	locks           []string
}

var managers = []manager{
	{"pnpm", "brew install pnpm", "https://pnpm.io/installation", []string{"pnpm-lock.yaml"}},
	{"yarn", "brew install yarn", "https://yarnpkg.com/getting-started/install", []string{"yarn.lock"}},
	{"bun", "brew install oven-sh/bun/bun", "https://bun.sh/docs/installation", []string{"bun.lock", "bun.lockb"}},
	{"npm", "", "", nil},
}

// packageManager is the one package.json names, else the one whose lockfile the site has, else npm.
func packageManager(site fs.FS) manager {
	var p struct {
		PackageManager string `json:"packageManager"` // "pnpm@9.1.0"
	}
	if b, err := fs.ReadFile(site, "package.json"); err == nil && json.Unmarshal(b, &p) == nil {
		name, _, _ := strings.Cut(p.PackageManager, "@")
		for _, m := range managers {
			if m.name == name {
				return m
			}
		}
	}
	for _, m := range managers {
		for _, lock := range m.locks {
			if _, err := fs.Stat(site, lock); err == nil {
				return m
			}
		}
	}
	return managers[len(managers)-1]
}

// packageScript is the script that a package in dir names as a command, relative to dir. Its place changes between
// releases, so it is read from the package. fs.ErrNotExist means the package is not installed.
func packageScript(dir, pkg, name string) (string, error) {
	base := path.Join("node_modules", pkg)
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(base), "package.json"))
	if err != nil {
		return "", fmt.Errorf("preview: read the package %s: %w", pkg, err)
	}
	var meta struct {
		Bin json.RawMessage `json:"bin"`
	}
	if err := json.Unmarshal(b, &meta); err != nil {
		return "", fmt.Errorf("preview: read the package %s: %w", pkg, err)
	}
	var script string
	if json.Unmarshal(meta.Bin, &script) != nil {
		var byName map[string]string
		if json.Unmarshal(meta.Bin, &byName) == nil {
			script = byName[name]
		}
	}
	rel := path.Join(base, script)
	if script == "" || !strings.HasPrefix(rel, base+"/") {
		return "", fmt.Errorf("preview: the package %s has no usable %q command", pkg, name)
	}
	return rel, nil
}
