package gitsync

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"sort"
	"strings"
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
	return &revFS{r: r.r, root: root}, nil
}

var (
	errIsDir  = errors.New("is a directory")
	errNotDir = errors.New("not a directory")
)

// revFS is the tree of one commit.
type revFS struct {
	r    *git.Repository
	root *object.Tree
}

// node is what a path names: a tree entry, and the tree itself for a folder.
type node struct {
	entry object.TreeEntry
	tree  *object.Tree // set when the entry is a folder
}

// lookup walks from the root one path part at a time. Only folders are
// entered, so a file, symlink or submodule in the middle of a path does not
// exist as far as the view is concerned.
func (f *revFS) lookup(name string) (node, error) {
	if !fs.ValidPath(name) {
		return node{}, fs.ErrInvalid
	}
	n := node{entry: object.TreeEntry{Name: ".", Mode: filemode.Dir, Hash: f.root.Hash}, tree: f.root}
	if name == "." {
		return n, nil
	}
	for _, part := range strings.Split(name, "/") {
		if n.tree == nil {
			return node{}, fs.ErrNotExist
		}
		found := false
		for _, e := range n.tree.Entries {
			if e.Name == part {
				n, found = node{entry: e}, true
				break
			}
		}
		if !found {
			return node{}, fs.ErrNotExist
		}
		if n.entry.Mode == filemode.Dir {
			tree, err := f.r.TreeObject(n.entry.Hash)
			if err != nil {
				return node{}, err
			}
			n.tree = tree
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
		return &revDir{info: f.info(n.entry), entries: f.entries(n.tree), path: name}, nil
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
	return &revFile{info: f.info(n.entry), rd: rd}, nil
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
	if err == nil && n.tree == nil {
		err = errNotDir
	}
	if err != nil {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: err}
	}
	return f.entries(n.tree), nil
}

// entries lists a tree by name. Git orders a folder as if its name ended in
// "/", which is not the order fs.ReadDir promises.
func (f *revFS) entries(t *object.Tree) []fs.DirEntry {
	out := make([]fs.DirEntry, len(t.Entries))
	for i, e := range t.Entries {
		out[i] = f.info(e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out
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
	info revInfo
	rd   io.ReadCloser
}

func (f *revFile) Stat() (fs.FileInfo, error) { return f.info, nil }
func (f *revFile) Read(p []byte) (int, error) { return f.rd.Read(p) }
func (f *revFile) Close() error               { return f.rd.Close() }

// revDir is an open folder.
type revDir struct {
	info    revInfo
	entries []fs.DirEntry
	path    string
	next    int
}

func (d *revDir) Stat() (fs.FileInfo, error) { return d.info, nil }
func (d *revDir) Close() error               { return nil }

func (d *revDir) Read([]byte) (int, error) {
	return 0, &fs.PathError{Op: "read", Path: d.path, Err: errIsDir}
}

// ReadDir implements fs.ReadDirFile.
func (d *revDir) ReadDir(n int) ([]fs.DirEntry, error) {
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
