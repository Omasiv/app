package api

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePkg(t *testing.T, dir, pkg, json string) {
	t.Helper()
	d := filepath.Join(dir, "node_modules", filepath.FromSlash(pkg))
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "package.json"), []byte(json), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestResolveBins(t *testing.T) {
	dir := t.TempDir()
	writePkg(t, dir, "astro", `{"name":"astro","bin":{"astro":"./bin/astro.mjs"}}`)
	writePkg(t, dir, "@11ty/eleventy", `{"name":"@11ty/eleventy","bin":{"eleventy":"cmd.cjs"}}`)
	writePkg(t, dir, "solo", `{"name":"solo","bin":"./run.js"}`)
	writePkg(t, dir, "evil", `{"name":"evil","bin":{"evil":"../../x.js"}}`)

	got, err := resolveBins(dir, []string{"node", "{bin:astro:astro}", "dev", "--port", "{port}"})
	if err != nil {
		t.Fatal(err)
	}
	if got[1] != "node_modules/astro/bin/astro.mjs" || got[4] != "{port}" {
		t.Fatalf("argv = %q", got)
	}
	for in, want := range map[string]string{
		"{bin:@11ty/eleventy:eleventy}": "node_modules/@11ty/eleventy/cmd.cjs",
		"{bin:solo:solo}":               "node_modules/solo/run.js",
	} {
		if got, err := resolveBins(dir, []string{in}); err != nil || got[0] != want {
			t.Errorf("%s = %q, %v; want %s", in, got, err, want)
		}
	}
	if _, err := resolveBins(dir, []string{"{bin:evil:evil}"}); err == nil {
		t.Error("a bin outside its package was accepted")
	}
	if _, err := resolveBins(dir, []string{"{bin:missing:x}"}); err == nil ||
		!strings.Contains(err.Error(), "isn't installed") {
		t.Errorf("missing package = %v", err)
	}
}
