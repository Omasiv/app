package schema

import (
	"io/fs"
	"regexp"
)

// zolaAdapter: sections are folders under content; _index.md describes a
// section and is not an entry. Zola shares the name config.toml with older
// Hugo sites, so the file must look like Zola's.
type zolaAdapter struct{}

var zolaBaseURL = regexp.MustCompile(`(?m)^\s*base_url\s*=`)

func (zolaAdapter) Name() string { return "zola" }

func (zolaAdapter) Detect(site fs.FS) bool {
	if anyFile(site, "config.toml") == "" {
		return false
	}
	if isDir(site, "templates") {
		return true
	}
	config, err := readSample(site, "config.toml")
	return err == nil && zolaBaseURL.Match(config)
}

func (zolaAdapter) Collections(site fs.FS) ([]Collection, []string, error) {
	return ScanCollections(
		site,
		ScanOptions{Roots: []string{"content"}, SkipFiles: []string{"_index.md"}},
	)
}
