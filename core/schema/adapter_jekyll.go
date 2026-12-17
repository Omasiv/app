package schema

import (
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// jekyllAdapter: posts live in _posts with dated file names; other
// collections are declared in _config.yml and live in _<name>.
type jekyllAdapter struct{}

func (jekyllAdapter) Name() string { return "jekyll" }

func (jekyllAdapter) Detect(site fs.FS) bool {
	return anyFile(site, "_config.yml", "_config.yaml") != ""
}

func (jekyllAdapter) Collections(site fs.FS) ([]Collection, []string, error) {
	config := anyFile(site, "_config.yml", "_config.yaml")
	dir, names, err := jekyllConfig(site, config)
	var warnings []string
	if err != nil {
		// The site still has _posts; a config we cannot read only hides the rest.
		warnings = append(
			warnings,
			fmt.Sprintf("%s: not read, only _posts is proposed: %v", config, err),
		)
		dir, names = "", nil
	}

	posts, w, err := ScanCollections(site, ScanOptions{
		Roots:    []string{path.Join(dir, "_posts")},
		Flat:     true, // year and category folders under _posts are still posts
		Filename: "{year}-{month}-{day}-{slug}.md",
	})
	if err != nil {
		return nil, nil, err
	}
	warnings = append(warnings, w...)

	var roots []string
	for _, name := range names {
		if name != "posts" && name != "drafts" {
			roots = append(roots, path.Join(dir, "_"+name))
		}
	}
	others, w, err := ScanCollections(site, ScanOptions{Roots: roots, Flat: true})
	if err != nil {
		return nil, nil, err
	}
	warnings = append(warnings, w...)

	all := append(posts, others...)
	sort.SliceStable(all, func(i, j int) bool { return all[i].Path < all[j].Path })
	taken := map[string]bool{}
	for i := range all {
		name := all[i].Name
		for n := 2; taken[name]; n++ {
			name = fmt.Sprintf("%s-%d", all[i].Name, n)
		}
		all[i].Name = name
		taken[name] = true
	}
	return all, warnings, nil
}

// jekyllConfig reads collections_dir and the collection names from _config.yml.
func jekyllConfig(site fs.FS, name string) (dir string, collections []string, err error) {
	data, err := readSample(site, name)
	if err != nil {
		return "", nil, err
	}
	root, err := parseYAMLMap(data)
	if err != nil {
		return "", nil, err
	}
	if dir, err = str(root, "collections_dir"); err != nil {
		return "", nil, err
	}
	dir = path.Clean(strings.Trim(dir, "/"))
	if dir == "." {
		dir = ""
	}
	if dir == ".." || strings.HasPrefix(dir, "../") {
		return "", nil, at(
			get(root, "collections_dir"),
			"collections_dir must be a folder inside the site",
		)
	}
	switch n := get(root, "collections"); {
	case n == nil || n.ShortTag() == "!!null":
	case n.Kind == yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			collections = append(collections, n.Content[i].Value)
		}
	case n.Kind == yaml.SequenceNode:
		for _, item := range n.Content {
			if item = resolve(item); item.Kind != yaml.ScalarNode {
				return "", nil, at(item, "a collection in a list must be a name")
			}
			collections = append(collections, item.Value)
		}
	default:
		return "", nil, at(n, `"collections" must be a mapping or a list of names`)
	}
	for _, c := range collections {
		if c == "" || strings.ContainsAny(c, `/\`) || c == ".." {
			return "", nil, at(
				get(root, "collections"),
				"collection name %q is not a folder name",
				c,
			)
		}
	}
	return dir, collections, nil
}
