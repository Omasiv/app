package preview

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

func siteOf(files map[string]string) fstest.MapFS {
	out := fstest.MapFS{}
	for p, c := range files {
		out[p] = &fstest.MapFile{Data: []byte(c)}
	}
	return out
}

func put(t *testing.T, dir, p, content string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(p))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func names(needs []Need) string {
	var out []string
	for _, n := range needs {
		out = append(out, n.Name)
	}
	return strings.Join(out, ",")
}

func TestEveryGeneratorIsBoundToThisComputerOrSaysItIsNot(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "node_modules/astro/package.json", `{"bin":{"astro":"./bin/astro.mjs"}}`)
	put(t, dir, "node_modules/@11ty/eleventy/package.json", `{"bin":{"eleventy":"cmd.cjs"}}`)
	put(t, dir, "Gemfile.lock", "x")
	for gen, exposed := range map[string]bool{"astro": false, "eleventy": true, "hugo": false, "jekyll": false, "zola": false} {
		c, err := CommandFor(gen, siteOf(nil), dir)
		if err != nil || !Supports(gen) {
			t.Fatalf("%s: supported %v, err %v", gen, Supports(gen), err)
		}
		line := strings.Join(c.Argv, " ")
		if !strings.Contains(line, "{port}") {
			t.Errorf("%s: no {port} in %q", gen, line)
		}
		if c.Exposed != exposed || strings.Contains(line, "127.0.0.1") == exposed {
			t.Errorf("%s: exposed %v, command %q", gen, c.Exposed, line)
		}
		if len(c.Needs) != 1 || c.Needs[0].Program != c.Argv[0] || c.Needs[0].Command == "" || c.Needs[0].URL == "" {
			t.Errorf("%s: needs %+v", gen, c.Needs)
		}
	}
	if _, err := CommandFor("generic", siteOf(nil), dir); err == nil || Supports("generic") {
		t.Errorf("an unknown generator: supported %v, err %v", Supports("generic"), err)
	}
}

// A post being written is often marked as a draft, or dated later. The generators leave those out unless told.
func TestDraftPostsAreShown(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "Gemfile.lock", "x")
	for gen, flags := range map[string][]string{
		"hugo":   {"--buildDrafts", "--buildFuture"},
		"zola":   {"--drafts"},
		"jekyll": {"--drafts", "--unpublished", "--future"},
	} {
		c, err := CommandFor(gen, siteOf(nil), dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range flags {
			if !strings.Contains(strings.Join(c.Argv, " ")+" ", f+" ") {
				t.Errorf("%s: no %s in %v", gen, f, c.Argv)
			}
		}
	}
}

func TestPackagesNotInstalledAreNeededWithTheSitesManager(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "it's a site")
	for name, tc := range map[string]struct {
		files map[string]string
		needs string
		cmd   string
	}{
		"no lockfile":   {map[string]string{"package.json": "{}"}, "Node.js,Site packages", "npm install"},
		"npm lockfile":  {map[string]string{"package-lock.json": "{}"}, "Node.js,Site packages", "npm install"},
		"pnpm lockfile": {map[string]string{"pnpm-lock.yaml": ""}, "Node.js,pnpm,Site packages", "pnpm install"},
		"yarn lockfile": {map[string]string{"yarn.lock": ""}, "Node.js,yarn,Site packages", "yarn install"},
		"bun lockfile":  {map[string]string{"bun.lock": ""}, "Node.js,bun,Site packages", "bun install"},
		"named":         {map[string]string{"package.json": `{"packageManager":"pnpm@9.1.0"}`, "package-lock.json": "{}"}, "Node.js,pnpm,Site packages", "pnpm install"},
		"named unknown": {map[string]string{"package.json": `{"packageManager":"deno@2"}`, "yarn.lock": ""}, "Node.js,yarn,Site packages", "yarn install"},
	} {
		c, err := CommandFor("astro", siteOf(tc.files), dir)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := names(c.Needs); got != tc.needs {
			t.Errorf("%s: needs %s, want %s", name, got, tc.needs)
		}
		want := "cd '" + strings.ReplaceAll(dir, "'", `'\''`) + "' && " + tc.cmd
		if last := c.Needs[len(c.Needs)-1]; last.Command != want || last.Program != "" {
			t.Errorf("%s: %+v, want the command %q", name, last, want)
		}
		if len(c.Argv) != 0 {
			t.Errorf("%s: a command that can't run yet: %v", name, c.Argv)
		}
	}
}

// Without it Astro can move its server to the background, where stopping the process does not stop the server, and it refuses to
// start while a lock file is left from a crash.
func TestAstroStaysInTheForeground(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "node_modules/astro/package.json", `{"bin":"astro.js"}`)
	c, err := CommandFor("astro", siteOf(nil), dir)
	if err != nil || !strings.Contains(strings.Join(c.Argv, " "), "--ignore-lock") {
		t.Errorf("%v, %v", c.Argv, err)
	}
}

func TestJekyllNeedsItsGems(t *testing.T) {
	c, err := CommandFor("jekyll", siteOf(nil), t.TempDir())
	if err != nil || names(c.Needs) != "Ruby and Bundler,Gems" {
		t.Fatalf("needs %q, err %v", names(c.Needs), err)
	}
}

// Astro 6 moved its script, so the path comes from the package itself.
func TestTheScriptIsTheOneThePackageNames(t *testing.T) {
	for name, tc := range map[string]struct{ pkg, want string }{
		"map":       {`{"bin":{"astro":"./bin/astro.mjs"}}`, "node_modules/astro/bin/astro.mjs"},
		"one":       {`{"bin":"astro.js"}`, "node_modules/astro/astro.js"},
		"none":      {`{}`, ""},
		"elsewhere": {`{"bin":{"astro":"../../evil.js"}}`, ""},
		"broken":    {`{`, ""},
	} {
		dir := t.TempDir()
		put(t, dir, "node_modules/astro/package.json", tc.pkg)
		c, err := CommandFor("astro", siteOf(nil), dir)
		if tc.want == "" {
			if err == nil {
				t.Errorf("%s: no error, command %v", name, c.Argv)
			}
			continue
		}
		if err != nil || !reflect.DeepEqual(c.Argv[:3], []string{"node", tc.want, "dev"}) {
			t.Errorf("%s: %v, %v", name, c.Argv, err)
		}
	}
}
