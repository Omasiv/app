package media

import (
	"net/url"
	"path"
	"strings"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

// RepoPaths are the repository files a reference in the entry at entryPath may name, in a site with these media
// targets. The first that exists is the one.
func RepoPaths(targets []schema.Media, entryPath, ref string) []string {
	var out []string
	for _, id := range resolve(targets, entryPath, ref) {
		if p, ok := strings.CutPrefix(id, "repo:"); ok {
			out = append(out, p)
		}
	}
	return out
}

// PageAddress is the address a page uses for the repository file p: "" when p is in no media folder that has one.
func PageAddress(targets []schema.Media, p string) string {
	if m, ok := repoTargetFor(targets, p); ok && m.Output != "" {
		return pageURL(m, p)
	}
	return ""
}

// Copies collects files from elsewhere that a new entry takes along: each gets a free name in one of the site's
// repository media folders, and its bytes are not changed.
type Copies struct {
	snap    content.Snapshot
	targets []schema.Media
	changes []repo.Change
	names   map[string]bool
	folder  string
}

// NewCopies collects files for the site snap shows, whose media targets are given.
func NewCopies(snap content.Snapshot, targets []schema.Media) *Copies {
	return &Copies{snap: snap, targets: targets, names: map[string]bool{}}
}

// Target is the repository media folder a file goes to: the one named, or else the site's first. ok is false when the
// site has none.
func (c *Copies) Target(name string) (m schema.Media, ok bool) {
	for _, t := range c.targets {
		if t.Storage != schema.StorageRepo || t.Input == "" {
			continue
		}
		if t.Name == name {
			return t, true
		}
		if !ok {
			m, ok = t, true
		}
	}
	return m, ok
}

// Add takes a file along into m and returns the address the entry uses for it. It is ErrLFS when the folder is tracked
// by Git LFS.
func (c *Copies) Add(m schema.Media, original string, data []byte) (string, error) {
	if name, err := url.PathUnescape(original); err == nil {
		original = name
	}
	ext := strings.ToLower(path.Ext(original))
	name := FileName(original, ext, func(n string) bool {
		p := path.Join(m.Input, n)
		return c.names[p] || taken(c.snap, p)
	})
	p := path.Join(m.Input, name)
	if err := refuseLFS(c.snap, p); err != nil {
		return "", err
	}
	c.names[p] = true
	c.changes = append(c.changes, repo.Change{Path: p, Content: data})
	if c.folder == "" {
		c.folder = m.Input
	}
	return pageURL(m, p), nil
}

// Changes are the files collected.
func (c *Copies) Changes() []repo.Change { return c.changes }

// Folder is where the first file went, "" with none.
func (c *Copies) Folder() string { return c.folder }

// IsLFSPointer reports whether data is what git holds for a file kept in Git LFS, not the file itself.
func IsLFSPointer(data []byte) bool {
	return strings.HasPrefix(string(data[:min(len(data), 64)]), "version https://git-lfs.github.com/spec/")
}
