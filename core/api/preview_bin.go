package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// A Node generator's command-line entry point moves between releases (Astro 6 moved astro.js to
// bin/astro.mjs), so the preview doesn't name the file: "{bin:<package>:<name>}" in a command is
// the script the package's own package.json names under "bin", found in the workspace's
// node_modules when the preview starts.

// resolveBins replaces each "{bin:pkg:name}" in argv with that script's path, relative to dir.
func resolveBins(dir string, argv []string) ([]string, error) {
	out := make([]string, len(argv))
	for i, a := range argv {
		if !strings.HasPrefix(a, "{bin:") || !strings.HasSuffix(a, "}") {
			out[i] = a
			continue
		}
		spec := strings.TrimSuffix(strings.TrimPrefix(a, "{bin:"), "}")
		cut := strings.LastIndex(spec, ":")
		if cut <= 0 {
			return nil, fmt.Errorf("api: preview: bad command part %q", a)
		}
		p, err := packageBin(dir, spec[:cut], spec[cut+1:])
		if err != nil {
			return nil, err
		}
		out[i] = p
	}
	return out, nil
}

// packageBin is the script node_modules/<pkg> names as command `name`, relative to dir.
func packageBin(dir, pkg, name string) (string, error) {
	base := path.Join("node_modules", pkg)
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(base), "package.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf(
			"%s isn't installed in this site's packages: install them again (npm install)", pkg,
		)
	}
	if err != nil {
		return "", fmt.Errorf("api: preview: read %s's package.json: %w", pkg, err)
	}
	var meta struct {
		Name string          `json:"name"`
		Bin  json.RawMessage `json:"bin"`
	}
	if err := json.Unmarshal(b, &meta); err != nil {
		return "", fmt.Errorf("api: preview: read %s's package.json: %w", pkg, err)
	}
	var script string
	var one string
	var many map[string]string
	switch {
	case json.Unmarshal(meta.Bin, &one) == nil && one != "":
		script = one // a lone bin is named after the package
	case json.Unmarshal(meta.Bin, &many) == nil:
		script = many[name]
		if script == "" && len(many) == 1 {
			for _, v := range many {
				script = v
			}
		}
	}
	if script == "" {
		return "", fmt.Errorf("api: preview: %s has no %q command in its package.json", pkg, name)
	}
	rel := path.Clean(path.Join(base, script))
	if !strings.HasPrefix(rel, base+"/") {
		return "", fmt.Errorf("api: preview: %s's %q command points outside the package", pkg, name)
	}
	return rel, nil
}
