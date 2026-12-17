package schema

import "io/fs"

// eleventyAdapter: Eleventy has no fixed content folder, so the usual ones
// are scanned first and then the rest of the site.
type eleventyAdapter struct{}

func (eleventyAdapter) Name() string { return "eleventy" }

func (eleventyAdapter) Detect(site fs.FS) bool {
	return anyFile(
		site,
		".eleventy.js",
		"eleventy.config.js",
		"eleventy.config.cjs",
		"eleventy.config.mjs",
		"eleventy.config.ts",
	) != ""
}

func (eleventyAdapter) Collections(site fs.FS) ([]Collection, []string, error) {
	return ScanCollections(site, ScanOptions{
		Roots:    []string{"src", "content", "posts", "blog", "."},
		SkipDirs: []string{"_includes", "_data", "_layouts"},
	})
}
