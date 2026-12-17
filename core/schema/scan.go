package schema

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
)

// Limits on how much of a site a scan looks at.
const (
	MaxScanDepth   = 4  // folders below a root
	MaxCollections = 50 // collections proposed per scan
)

// maxScanDirs bounds the folders one scan reads, whatever the tree looks like.
const maxScanDirs = 5000

// ScanOptions says where ScanCollections looks and what counts as content.
type ScanOptions struct {
	Roots      []string // folders to look under, e.g. "content"; a missing root is skipped
	Extensions []string // content file extensions; nil means .md, .mdx, .markdown
	SkipDirs   []string // folder names never entered, on top of the built-in list
	SkipFiles  []string // file names that are not entries, e.g. "_index.md"
	Filename   string   // Filename for found collections; "" means "{slug}.md" (or the bundle form)
	Flat       bool     // each root is one collection and its sub-folders hold its entries (Jekyll)
}

var defaultExtensions = []string{".md", ".mdx", ".markdown"}

var skippedDirs = map[string]bool{
	"node_modules": true, "vendor": true, "dist": true, "build": true,
	"_site": true, "public": true, "resources": true, "themes": true,
}

// scanDir is what one folder holds.
type scanDir struct {
	files []string // content file names
	dirs  []string // sub-folder names worth entering
}

// bundle reports whether the folder is one entry of its parent: its only
// content file is index.md or index.mdx.
func (d scanDir) bundle() bool {
	return len(d.files) == 1 && (d.files[0] == "index.md" || d.files[0] == "index.mdx")
}

// found is a folder that will become a collection.
type found struct {
	path, root, rel string   // rel is the path below root, "" for the root itself
	entries         []string // paths of its content files, bundles as <dir>/index.md
	bundles         int
}

// ScanCollections finds folders under the roots that directly hold content
// files and proposes one collection for each, with fields from SampleFields.
// Collections come back sorted by Path. The site root (".") can be a root but
// is never a collection itself.
func ScanCollections(
	site fs.FS,
	o ScanOptions,
) (collections []Collection, warnings []string, err error) {
	exts := o.Extensions
	if exts == nil {
		exts = defaultExtensions
	}
	skipDir := map[string]bool{}
	for _, d := range o.SkipDirs {
		skipDir[d] = true
	}
	skipFile := map[string]bool{}
	for _, f := range o.SkipFiles {
		skipFile[f] = true
	}
	read := func(dir string) (scanDir, error) {
		entries, err := fs.ReadDir(site, dir)
		if err != nil {
			return scanDir{}, fmt.Errorf("schema: reading %s: %w", dir, err)
		}
		var d scanDir
		for _, e := range entries {
			name := e.Name()
			switch {
			case e.IsDir():
				if !strings.HasPrefix(name, ".") && !skippedDirs[name] && !skipDir[name] {
					d.dirs = append(d.dirs, name)
				}
			case e.Type().IsRegular() && !skipFile[name] && hasExt(name, exts):
				d.files = append(d.files, name)
			}
		}
		return d, nil
	}

	type item struct {
		path, root, rel string
		depth           int
	}
	var all []found
	visited := map[string]bool{}
	cache := map[string]scanDir{}
	dirsRead, exhausted, full := 0, false, false
	// load reads a folder once. ok is false when the folder budget is spent.
	load := func(dir string) (d scanDir, ok bool, err error) {
		if d, ok := cache[dir]; ok {
			return d, true, nil
		}
		if dirsRead >= maxScanDirs {
			exhausted = true
			return scanDir{}, false, nil
		}
		dirsRead++
		if d, err = read(dir); err != nil {
			return scanDir{}, false, err
		}
		cache[dir] = d
		return d, true, nil
	}
	keep := func(f found) bool {
		if len(all) == MaxCollections {
			full = true
			return false
		}
		all = append(all, f)
		return true
	}

walk:
	for _, root := range o.Roots {
		root = path.Clean(strings.Trim(root, "/"))
		if info, err := fs.Stat(site, root); err != nil {
			if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrInvalid) {
				continue
			}
			return nil, nil, fmt.Errorf("schema: reading %s: %w", root, err)
		} else if !info.IsDir() {
			continue
		}
		whole := found{path: root, root: root} // the root's one collection when o.Flat
		queue := []item{{path: root, root: root}}
		for len(queue) > 0 {
			it := queue[0]
			queue = queue[1:]
			if visited[it.path] {
				continue
			}
			visited[it.path] = true
			dir, ok, err := load(it.path)
			if err != nil {
				return nil, nil, err
			}
			if !ok {
				continue // out of budget: folders already read are still considered
			}
			delete(cache, it.path)

			f := found{path: it.path, root: it.root, rel: it.rel}
			for _, name := range dir.files {
				f.entries = append(f.entries, path.Join(it.path, name))
			}
			if it.depth < MaxScanDepth {
				for _, name := range dir.dirs {
					sub := path.Join(it.path, name)
					if visited[sub] {
						continue
					}
					next := item{path: sub, root: it.root, rel: path.Join(it.rel, name), depth: it.depth + 1}
					if o.Flat {
						queue = append(queue, next)
						continue
					}
					// Read the child now to see whether it is a bundle.
					child, ok, err := load(sub)
					if err != nil {
						return nil, nil, err
					}
					if !ok {
						continue
					}
					if child.bundle() {
						f.entries = append(f.entries, path.Join(sub, child.files[0]))
						f.bundles++
					}
					if len(child.dirs) == 0 && (child.bundle() || len(child.files) == 0) {
						// Nothing more to find in it.
						visited[sub] = true
						delete(cache, sub)
						continue
					}
					queue = append(queue, next)
				}
			}
			if o.Flat {
				whole.entries = append(whole.entries, f.entries...)
				continue
			}
			// A bundle is an entry of its parent; the site root is never a collection.
			if len(f.entries) == 0 || it.path == "." || (dir.bundle() && it.rel != "") {
				continue
			}
			if !keep(f) {
				break walk
			}
		}
		if o.Flat && len(whole.entries) > 0 && root != "." && !keep(whole) {
			break walk
		}
	}
	if exhausted {
		warnings = append(
			warnings,
			fmt.Sprintf("more than %d folders: the rest were not scanned", maxScanDirs),
		)
	}
	if full {
		warnings = append(
			warnings,
			fmt.Sprintf(
				"more than %d content folders: only the first %d are proposed",
				MaxCollections,
				MaxCollections,
			),
		)
	}

	sort.Slice(all, func(i, j int) bool { return all[i].path < all[j].path })
	names := map[string]bool{}
	collections = make([]Collection, 0, len(all))
	for _, f := range all {
		c := Collection{Name: uniqueName(f, names), Path: f.path, Filename: o.Filename}
		names[c.Name] = true

		// Names sorted descending: date-prefixed names give the newest files.
		sort.Sort(sort.Reverse(sort.StringSlice(f.entries)))
		if len(f.entries) > MaxSamples {
			f.entries = f.entries[:MaxSamples]
		}
		var sampleWarnings []string
		c.Fields, c.Format, sampleWarnings = SampleFields(site, f.entries)
		for _, w := range sampleWarnings {
			warnings = append(warnings, fmt.Sprintf("collection %q: %s", c.Name, w))
		}
		if c.Filename == "" {
			ext := commonExt(f.entries)
			c.Filename = "{slug}" + ext
			if f.bundles*2 > len(f.entries) {
				c.Filename = "{slug}/index" + ext
			}
		}
		finishCollection(&c)
		collections = append(collections, c)
	}
	return collections, warnings, nil
}

func hasExt(name string, exts []string) bool {
	ext := strings.ToLower(path.Ext(name))
	for _, e := range exts {
		if ext == strings.ToLower(e) {
			return true
		}
	}
	return false
}

// commonExt is the extension most of the files have; .md wins a tie.
func commonExt(files []string) string {
	counts := map[string]int{}
	for _, f := range files {
		counts[strings.ToLower(path.Ext(f))]++
	}
	best := ".md"
	for ext, n := range counts {
		if n > counts[best] || (n == counts[best] && best != ".md" && ext < best) {
			best = ext
		}
	}
	return best
}

// slugName turns a folder path into a collection name: "docs/guides" ->
// "docs-guides", "_posts" -> "posts".
func slugName(p string) string {
	return strings.TrimLeft(strings.ReplaceAll(p, "/", "-"), "_")
}

// uniqueName names a found folder: its path below the root, or the root's
// last part. A taken name gets the root in front, then a number.
func uniqueName(f found, taken map[string]bool) string {
	name := slugName(f.rel)
	if f.rel == "" {
		name = slugName(path.Base(f.root))
	}
	if name == "" {
		name = "content"
	}
	if !taken[name] {
		return name
	}
	if f.rel != "" && f.root != "." {
		if prefixed := slugName(f.root) + "-" + name; !taken[prefixed] {
			return prefixed
		}
	}
	for n := 2; ; n++ {
		if numbered := fmt.Sprintf("%s-%d", name, n); !taken[numbered] {
			return numbered
		}
	}
}
