package schema

import "io/fs"

// hugoAdapter: sections are folders under content; _index.md describes a
// section and is not an entry.
type hugoAdapter struct{}

func (hugoAdapter) Name() string { return "hugo" }

func (hugoAdapter) Detect(site fs.FS) bool {
	return anyFile(
		site,
		"hugo.toml",
		"hugo.yaml",
		"hugo.yml",
		"hugo.json",
		"config.toml",
		"config.yaml",
		"config.yml",
		"config.json",
	) != "" || isDir(site, "config/_default")
}

func (hugoAdapter) Collections(site fs.FS) ([]Collection, []string, error) {
	return ScanCollections(
		site,
		ScanOptions{Roots: []string{"content"}, SkipFiles: []string{"_index.md"}},
	)
}
