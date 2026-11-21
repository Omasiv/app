package gitsync

import (
	"fmt"
	"sort"
	"strings"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/filemode"
	"github.com/go-git/go-git/v6/plumbing/object"
)

func (r *Repo) writeBlobs(files map[string][]byte) (map[string]plumbing.Hash, error) {
	out := make(map[string]plumbing.Hash, len(files))
	for p, data := range files {
		if p == "" || strings.ContainsAny(p, "\n\x00") || strings.HasPrefix(p, "/") {
			return nil, fmt.Errorf("gitsync: invalid path %q", p)
		}
		if data == nil {
			out[p] = plumbing.ZeroHash
			continue
		}
		o := r.r.Storer.NewEncodedObject()
		o.SetType(plumbing.BlobObject)
		w, err := o.Writer()
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(data); err != nil {
			return nil, err
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
		if out[p], err = r.r.Storer.SetEncodedObject(o); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// commitOn writes a commit whose tree is parent's tree with blobs applied (ZeroHash deletes).
func (r *Repo) commitOn(
	parent plumbing.Hash,
	blobs map[string]plumbing.Hash,
	msg string,
	a Author,
) (plumbing.Hash, error) {
	pc, err := r.r.CommitObject(parent)
	if err != nil {
		return plumbing.ZeroHash, err
	}
	edits := map[string]plumbing.Hash{}
	for p, h := range blobs {
		edits[p] = h
	}
	tree, err := r.editTree(pc.TreeHash, edits)
	if err != nil {
		return plumbing.ZeroHash, err
	}
	sig := object.Signature{Name: a.Name, Email: a.Email, When: a.When}
	c := &object.Commit{
		Author:       sig,
		Committer:    sig,
		Message:      msg,
		TreeHash:     tree,
		ParentHashes: []plumbing.Hash{parent},
	}
	o := r.r.Storer.NewEncodedObject()
	if err := c.Encode(o); err != nil {
		return plumbing.ZeroHash, err
	}
	return r.r.Storer.SetEncodedObject(o)
}

// editTree applies path → blob edits to tree t without reading any blob.
// Directories left empty by deletions are removed.
func (r *Repo) editTree(t plumbing.Hash, edits map[string]plumbing.Hash) (plumbing.Hash, error) {
	var entries []object.TreeEntry
	if !t.IsZero() {
		tree, err := r.r.TreeObject(t)
		if err != nil {
			return plumbing.ZeroHash, err
		}
		entries = append(entries, tree.Entries...)
	}
	sub := map[string]map[string]plumbing.Hash{}
	for p, h := range edits {
		head, rest, nested := strings.Cut(p, "/")
		if nested {
			if sub[head] == nil {
				sub[head] = map[string]plumbing.Hash{}
			}
			sub[head][rest] = h
			continue
		}
		entries = setEntry(entries, head, filemode.Regular, h)
	}
	for dir, e := range sub {
		var cur plumbing.Hash
		for _, x := range entries {
			if x.Name == dir && x.Mode == filemode.Dir {
				cur = x.Hash
			}
		}
		h, err := r.editTree(cur, e)
		if err != nil {
			return plumbing.ZeroHash, err
		}
		entries = setEntry(entries, dir, filemode.Dir, h)
	}
	if len(entries) == 0 {
		return plumbing.ZeroHash, nil
	}
	sort.Slice(entries, func(i, j int) bool { return sortKey(entries[i]) < sortKey(entries[j]) })
	o := r.r.Storer.NewEncodedObject()
	if err := (&object.Tree{Entries: entries}).Encode(o); err != nil {
		return plumbing.ZeroHash, err
	}
	return r.r.Storer.SetEncodedObject(o)
}

// setEntry replaces or inserts name (keeping an existing file's mode), or removes it when h is zero.
func setEntry(
	entries []object.TreeEntry,
	name string,
	mode filemode.FileMode,
	h plumbing.Hash,
) []object.TreeEntry {
	for i, e := range entries {
		if e.Name != name {
			continue
		}
		if h.IsZero() {
			return append(entries[:i], entries[i+1:]...)
		}
		if mode == filemode.Dir || e.Mode == filemode.Dir {
			entries[i].Mode = mode
		}
		entries[i].Hash = h
		return entries
	}
	if h.IsZero() {
		return entries
	}
	return append(entries, object.TreeEntry{Name: name, Mode: mode, Hash: h})
}

// sortKey is git's tree order: directories compare as if suffixed with "/".
func sortKey(e object.TreeEntry) string {
	if e.Mode == filemode.Dir {
		return e.Name + "/"
	}
	return e.Name
}
