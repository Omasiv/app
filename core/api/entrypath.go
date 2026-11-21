package api

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/webxsid/pressroom/core/schema"
)

// Entry files are Markdown files directly in a collection's folder, or the
// index file of a page bundle one folder down (Hugo, Astro).
var (
	entryExts   = map[string]bool{".md": true, ".markdown": true, ".mdx": true}
	bundleIndex = map[string]bool{"index.md": true, "_index.md": true}
	datePrefix  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-`)
)

// isEntryName reports whether a file name in a collection folder is an entry.
func isEntryName(name string) bool {
	if name == "" || strings.HasPrefix(name, ".") {
		return false
	}
	if strings.HasPrefix(name, "_") && name != "_index.md" {
		return false
	}
	return entryExts[strings.ToLower(path.Ext(name))]
}

// isFolderName reports whether a folder in a collection folder may hold a bundle.
func isFolderName(name string) bool {
	return name != "" && !strings.HasPrefix(name, ".") && !strings.HasPrefix(name, "_")
}

// collectionDir is the collection's folder as a path prefix ("" for the root).
func collectionDir(c schema.Collection) string {
	if c.Path == "" || c.Path == "." {
		return ""
	}
	return c.Path + "/"
}

// checkEntryPath returns p if it names an entry of collection c, and
// ErrNotFound otherwise. Nothing is read: the path comes from the interface
// and is not trusted.
func checkEntryPath(c schema.Collection, p string) (string, error) {
	bad := fmt.Errorf("api: %q is not an entry of collection %q: %w", p, c.Name, ErrNotFound)
	if p == "" || strings.ContainsAny(p, "\\\x00") || strings.HasPrefix(p, "/") ||
		path.Clean(p) != p {
		return "", bad
	}
	for _, r := range p {
		if r < 0x20 || r == 0x7f {
			return "", bad
		}
	}
	rel, ok := strings.CutPrefix(p, collectionDir(c))
	if !ok {
		return "", bad
	}
	parts := strings.Split(rel, "/")
	for _, part := range parts {
		if part == ".." || part == "." {
			return "", bad
		}
	}
	switch {
	case len(parts) == 1 && isEntryName(parts[0]):
		return p, nil
	case len(parts) == 2 && isFolderName(parts[0]) && bundleIndex[parts[1]]:
		return p, nil
	}
	return "", bad
}

// entrySlug is the slug an entry file stands for: its name without the
// extension and a leading date, or its folder's name for a bundle.
func entrySlug(p string) string {
	name := path.Base(p)
	if bundleIndex[name] {
		name = path.Base(path.Dir(p))
	} else {
		name = strings.TrimSuffix(name, path.Ext(name))
		name = datePrefix.ReplaceAllString(name, "")
	}
	return slugify(name)
}

// slugify lower-cases s and keeps [a-z0-9_-], turning every other run of
// characters into one "-". It is safe in a git branch name. Empty = "entry".
func slugify(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_' {
			b.WriteRune(r)
			dash = false
		} else if !dash {
			b.WriteByte('-')
			dash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "entry"
	}
	return out
}

// draftName is the draft branch name for an entry: "<collection>/<slug>".
func draftName(collection, slug string) string {
	return slugify(collection) + "/" + slug
}

// draftNames gives each entry path of a collection a distinct draft name.
// Paths sharing a slug get "-2", "-3"... in sorted path order.
func draftNames(collection string, paths []string) map[string]string {
	sorted := append([]string(nil), paths...)
	sort.Strings(sorted)
	taken := map[string]bool{}
	out := map[string]string{}
	for _, p := range sorted {
		if _, done := out[p]; done {
			continue // listed twice
		}
		base := draftName(collection, entrySlug(p))
		name := base
		for n := 2; taken[name]; n++ {
			name = fmt.Sprintf("%s-%d", base, n)
		}
		taken[name] = true
		out[p] = name
	}
	return out
}
