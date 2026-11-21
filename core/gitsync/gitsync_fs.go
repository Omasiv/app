package gitsync

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"sort"
	"strings"
	"sync"
	"time"

	git "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/filemode"
	"github.com/go-git/go-git/v6/plumbing/object"
)

// FS returns a read-only view of the files at rev, read from the object
// database. It never touches the network. The view implements fs.ReadDirFS
// and fs.StatFS. It must not be used while another goroutine writes to the
// repository.
//
// A file whose blob was left out of the partial clone is listed and can be
// stat'ed (with size 0), but opening it fails with ErrBlobNotLocal. Symlinks
// and submodules are reported as such and never followed or opened, so a
// repository cannot point a reader outside itself.
func (r *Repo) FS(rev string) (fs.FS, error) {
	// plumbing.NewHash is lenient (case, extra characters); a revision is a
	// full lower-case hash and nothing else.
	if !isHash(rev) {
		return nil, fmt.Errorf("gitsync: revision %q: %w", rev, ErrNotFound)
	}
	commit, err := r.r.CommitObject(plumbing.NewHash(rev))
	if errors.Is(err, plumbing.ErrObjectNotFound) {
		return nil, fmt.Errorf("gitsync: revision %q: %w", rev, ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("gitsync: revision %q: %w", rev, err)
	}
	root, err := commit.Tree()
	if err != nil {
		return nil, fmt.Errorf("gitsync: tree of %s: %w", rev, err)
	}
	if r.opts.Root != "" {
		// The view starts at the folder's own tree, so it is the same revFS
		// (Stat never opens blobs) and cannot reach outside the folder.
		sub, err := root.Tree(r.opts.Root)
		if err != nil {
			return nil, fmt.Errorf("gitsync: folder %q at %s: %w", r.opts.Root, rev, ErrNotFound)
		}
		root = sub
	}
	f := &revFS{r: r.r, dirs: map[plumbing.Hash]*dirNode{}}
	f.root = f.newDir(root)
	f.rootHash = root.Hash
	return f, nil
}

// CommitTime is when revision rev was committed.
func (r *Repo) CommitTime(rev string) (time.Time, error) {
	if !isHash(rev) {
		return time.Time{}, fmt.Errorf("gitsync: revision %q: %w", rev, ErrNotFound)
	}
	c, err := r.r.CommitObject(plumbing.NewHash(rev))
	if err != nil {
		return time.Time{}, fmt.Errorf("gitsync: revision %q: %w", rev, ErrNotFound)
	}
	return c.Committer.When, nil
}

// isHash reports whether s is a full SHA-1 or SHA-256 object name.
func isHash(s string) bool {
	if len(s) != 40 && len(s) != 64 {
		return false
	}
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

var (
	errIsDir  = errors.New("is a directory")
	errNotDir = errors.New("not a directory")
)

// revFS is the tree of one commit. Folders are read from the object database
// once and kept, so walking a large site costs one read per folder rather
// than one per path that passes through it.
type revFS struct {
	r        *git.Repository
	root     *dirNode
	rootHash plumbing.Hash

	mu      sync.Mutex // guards dirs and decodes
	dirs    map[plumbing.Hash]*dirNode
	decodes int // trees read from the object database, for tests
}

// dirNode is one folder, indexed for lookups and sorted for listings.
type dirNode struct {
	byName map[string]object.TreeEntry
	list   []fs.DirEntry // by name
}

// newDir indexes a tree. Git orders a folder as if its name ended in "/",
// which is not the order fs.ReadDir promises, so the listing is re-sorted.
//
// A tree written by hand can hold names no checkout could create. Entries
// whose name is not one path part are left out, and of several entries with
// one name only the first is kept, so nothing that reads the view (or later
// writes paths back) meets a name that means something else as a path.
func (f *revFS) newDir(t *object.Tree) *dirNode {
	d := &dirNode{
		byName: make(map[string]object.TreeEntry, len(t.Entries)),
		list:   make([]fs.DirEntry, 0, len(t.Entries)),
	}
	for _, e := range t.Entries {
		if e.Name == "" || e.Name == "." || e.Name == ".." || strings.ContainsAny(e.Name, "/\x00") {
			continue
		}
		if _, dup := d.byName[e.Name]; dup {
			continue
		}
		d.byName[e.Name] = e
		d.list = append(d.list, f.info(e))
	}
	sort.Slice(d.list, func(i, j int) bool { return d.list[i].Name() < d.list[j].Name() })
	return d
}

// dir returns the folder stored as tree h.
func (f *revFS) dir(h plumbing.Hash) (*dirNode, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if d, ok := f.dirs[h]; ok {
		return d, nil
	}
	f.decodes++
	tree, err := f.r.TreeObject(h)
	if err != nil {
		return nil, err
	}
	d := f.newDir(tree)
	f.dirs[h] = d
	return d, nil
}

// node is what a path names: a tree entry, and the folder itself when the
// entry is one.
type node struct {
	entry object.TreeEntry
	dir   *dirNode
}

// lookup walks from the root one path part at a time. Only folders are
// entered, so a file, symlink or submodule in the middle of a path does not
// exist as far as the view is concerned.
func (f *revFS) lookup(name string) (node, error) {
	if !fs.ValidPath(name) {
		return node{}, fs.ErrInvalid
	}
	n := node{entry: object.TreeEntry{Name: ".", Mode: filemode.Dir, Hash: f.rootHash}, dir: f.root}
	if name == "." {
		return n, nil
	}
	for _, part := range strings.Split(name, "/") {
		if n.dir == nil {
			return node{}, fs.ErrNotExist
		}
		e, ok := n.dir.byName[part]
		if !ok {
			return node{}, fs.ErrNotExist
		}
		n = node{entry: e}
		if e.Mode == filemode.Dir {
			d, err := f.dir(e.Hash)
			if err != nil {
				return node{}, err
			}
			n.dir = d
		}
	}
	return n, nil
}

func (f *revFS) info(e object.TreeEntry) revInfo {
	return revInfo{fs: f, entry: e}
}

// Open implements fs.FS.
func (f *revFS) Open(name string) (fs.File, error) {
	n, err := f.lookup(name)
	if err != nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: err}
	}
	switch n.entry.Mode {
	case filemode.Dir:
		return &revDir{info: f.info(n.entry), entries: n.dir.list, path: name}, nil
	case filemode.Symlink, filemode.Submodule:
		// Never followed: the target may be anywhere.
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	blob, err := f.r.BlobObject(n.entry.Hash)
	if errors.Is(err, plumbing.ErrObjectNotFound) {
		err = ErrBlobNotLocal
	}
	if err != nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: err}
	}
	rd, err := blob.Reader()
	if err != nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: err}
	}
	return &revFile{info: f.info(n.entry), rd: rd, path: name}, nil
}

// Stat implements fs.StatFS without opening the blob.
func (f *revFS) Stat(name string) (fs.FileInfo, error) {
	n, err := f.lookup(name)
	if err != nil {
		return nil, &fs.PathError{Op: "stat", Path: name, Err: err}
	}
	return f.info(n.entry), nil
}

// ReadDir implements fs.ReadDirFS: the folder's entries sorted by name.
func (f *revFS) ReadDir(name string) ([]fs.DirEntry, error) {
	n, err := f.lookup(name)
	if err == nil && n.dir == nil {
		err = errNotDir
	}
	if err != nil {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: err}
	}
	// A copy: the caller may sort or filter what it gets.
	return append([]fs.DirEntry(nil), n.dir.list...), nil
}

// revInfo describes one tree entry. It is both the FileInfo and the DirEntry.
type revInfo struct {
	fs    *revFS
	entry object.TreeEntry
}

func (i revInfo) Name() string               { return i.entry.Name }
func (i revInfo) IsDir() bool                { return i.entry.Mode == filemode.Dir }
func (i revInfo) ModTime() time.Time         { return time.Time{} }
func (i revInfo) Sys() any                   { return nil }
func (i revInfo) Type() fs.FileMode          { return i.Mode().Type() }
func (i revInfo) Info() (fs.FileInfo, error) { return i, nil }

func (i revInfo) Mode() fs.FileMode {
	switch i.entry.Mode {
	case filemode.Dir:
		return fs.ModeDir | 0o555
	case filemode.Symlink:
		return fs.ModeSymlink | 0o777
	case filemode.Submodule:
		return fs.ModeIrregular
	case filemode.Executable:
		return 0o555
	}
	return 0o444
}

// Size is the blob's size, or 0 for anything that is not a file whose blob is
// in the local object database.
func (i revInfo) Size() int64 {
	if i.Mode().IsRegular() {
		if size, err := i.fs.r.Storer.EncodedObjectSize(i.entry.Hash); err == nil {
			return size
		}
	}
	return 0
}

// revFile is an open blob. It streams, so a reader that stops early does not
// pull a large file into memory.
type revFile struct {
	info   revInfo
	rd     io.ReadCloser
	path   string
	closed bool
}

func (f *revFile) Stat() (fs.FileInfo, error) { return f.info, nil }

func (f *revFile) Read(p []byte) (int, error) {
	if f.closed {
		return 0, &fs.PathError{Op: "read", Path: f.path, Err: fs.ErrClosed}
	}
	return f.rd.Read(p)
}

func (f *revFile) Close() error {
	if f.closed {
		return &fs.PathError{Op: "close", Path: f.path, Err: fs.ErrClosed}
	}
	f.closed = true
	return f.rd.Close()
}

// revDir is an open folder.
type revDir struct {
	info    revInfo
	entries []fs.DirEntry
	path    string
	next    int
	closed  bool
}

func (d *revDir) Stat() (fs.FileInfo, error) { return d.info, nil }

func (d *revDir) Close() error {
	if d.closed {
		return &fs.PathError{Op: "close", Path: d.path, Err: fs.ErrClosed}
	}
	d.closed = true
	return nil
}

func (d *revDir) Read([]byte) (int, error) {
	return 0, &fs.PathError{Op: "read", Path: d.path, Err: errIsDir}
}

// ReadDir implements fs.ReadDirFile.
func (d *revDir) ReadDir(n int) ([]fs.DirEntry, error) {
	if d.closed {
		return nil, &fs.PathError{Op: "readdir", Path: d.path, Err: fs.ErrClosed}
	}
	rest := d.entries[d.next:]
	if n <= 0 {
		d.next = len(d.entries)
		return append([]fs.DirEntry(nil), rest...), nil
	}
	if len(rest) == 0 {
		return nil, io.EOF
	}
	if n > len(rest) {
		n = len(rest)
	}
	d.next += n
	return append([]fs.DirEntry(nil), rest[:n]...), nil
}
