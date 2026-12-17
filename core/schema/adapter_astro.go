package schema

import (
	"fmt"
	"io/fs"
)

// astroAdapter: content collections live under src/content. The Zod schemas
// in the content config are the real source of truth and are not read yet.
type astroAdapter struct{}

func (astroAdapter) Name() string { return "astro" }

func (astroAdapter) Detect(site fs.FS) bool {
	return anyFile(
		site,
		"astro.config.mjs",
		"astro.config.ts",
		"astro.config.js",
		"astro.config.cjs",
		"astro.config.mts",
	) != ""
}

func (astroAdapter) Collections(site fs.FS) ([]Collection, []string, error) {
	collections, warnings, err := ScanCollections(site, ScanOptions{Roots: []string{"src/content"}})
	if err != nil {
		return nil, nil, err
	}
	config := anyFile(site,
		"src/content.config.ts", "src/content.config.js", "src/content.config.mjs",
		"src/content/config.ts", "src/content/config.js", "src/content/config.mjs")
	if config != "" {
		warnings = append(
			warnings,
			fmt.Sprintf(
				"Astro content config found (%s): its Zod schemas are not read yet, fields were inferred from files",
				config,
			),
		)
	}
	return collections, warnings, nil
}

// anyFile returns the first of the names that is a regular file in site, or "".
func anyFile(site fs.FS, names ...string) string {
	for _, name := range names {
		if info, err := fs.Stat(site, name); err == nil && info.Mode().IsRegular() {
			return name
		}
	}
	return ""
}

// isDir reports whether name is a folder in site.
func isDir(site fs.FS, name string) bool {
	info, err := fs.Stat(site, name)
	return err == nil && info.IsDir()
}
