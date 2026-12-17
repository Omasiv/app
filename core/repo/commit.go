package repo

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/filemode"
	"github.com/go-git/go-git/v6/plumbing/object"
)

// Change is one file edit for Commit. Content is written as a regular file; Delete removes the
// path (Content is then ignored).
type Change struct {
	Path    string
	Content []byte
	Delete  bool
}

// Signature is the author and committer of a commit. The product layer decides who the author is.
type Signature struct {
	Name, Email string
	When        time.Time
}

// Commit builds a commit on top of parent (the zero hash makes a root commit) that applies
// changes to parent's tree. It writes the new objects and returns the commit's hash. It moves no
// ref: pushing it is a separate step (Push). It needs no worktree.
//
// Paths are slash-separated and relative to the root. A path may not be both a file and a
// directory in the same commit. A directory left empty by a delete is removed.
func (r *Repo) Commit(parent plumbing.Hash, changes []Change, msg string, sig Signature) (plumbing.Hash, error) {
	var parents []plumbing.Hash
	var base plumbing.Hash
	if !parent.IsZero() {
		pc, err := r.git.CommitObject(parent)
		if err != nil {
			return plumbing.ZeroHash, &Error{Code: CodeNotFound, Err: fmt.Errorf("parent %s: %w", parent, err)}
		}
		parents = []plumbing.Hash{parent}
		base = pc.TreeHash
	}

	edits := make(map[string]Change, len(changes))
	for _, c := range changes {
		p, err := cleanPath(c.Path)
		if err != nil {
			return plumbing.ZeroHash, err
		}
		c.Path = p
		edits[p] = c
	}

	tree, err := r.applyTree(base, "", edits)
	if err != nil {
		return plumbing.ZeroHash, err
	}
	if tree.IsZero() {
		// Every entry was removed: the empty tree.
		if tree, err = r.writeTree(nil); err != nil {
			return plumbing.ZeroHash, err
		}
	}

	s := object.Signature{Name: sig.Name, Email: sig.Email, When: sig.When}
	c := &object.Commit{
		Author:       s,
		Committer:    s,
		Message:      msg,
		TreeHash:     tree,
		ParentHashes: parents,
	}
	o := r.git.Storer.NewEncodedObject()
	o.SetType(plumbing.CommitObject)
	if err := c.Encode(o); err != nil {
		return plumbing.ZeroHash, fmt.Errorf("repo: encode commit: %w", err)
	}
	h, err := r.git.Storer.SetEncodedObject(o)
	if err != nil {
		return plumbing.ZeroHash, fmt.Errorf("repo: store commit: %w", err)
	}
	return h, nil
}

// applyTree returns the hash of the tree at prefix ("" is the root, otherwise ends in "/") after
// applying every edit whose path lies under prefix. base is the existing tree, or the zero hash
// for none. It returns the zero hash when the result has no entries, so the caller drops it.
func (r *Repo) applyTree(base plumbing.Hash, prefix string, edits map[string]Change) (plumbing.Hash, error) {
	var entries []object.TreeEntry
	if !base.IsZero() {
		t, err := r.git.TreeObject(base)
		if err != nil {
			return plumbing.ZeroHash, &Error{Code: CodeNotFound, Path: prefix, Err: fmt.Errorf("tree %s: %w", base, err)}
		}
		entries = append(entries, t.Entries...)
	}

	// The names this level changes, and whether each is a file change, a directory change or both.
	names := map[string]bool{} // name -> has a directory change below it
	files := map[string]bool{} // name -> has a file change at exactly this level
	for p := range edits {
		if !strings.HasPrefix(p, prefix) {
			continue
		}
		name, _, nested := strings.Cut(strings.TrimPrefix(p, prefix), "/")
		if nested {
			names[name] = true
		} else {
			files[name] = true
		}
	}
	all := make([]string, 0, len(names)+len(files))
	seen := map[string]bool{}
	for n := range names {
		all = append(all, n)
		seen[n] = true
	}
	for n := range files {
		if !seen[n] {
			all = append(all, n)
		}
	}
	sort.Strings(all)

	for _, name := range all {
		full := prefix + name
		idx := indexOf(entries, name)
		if files[name] && names[name] {
			return plumbing.ZeroHash, &Error{Code: CodeInvalid, Path: full,
				Err: errors.New("path is both a file and a directory in one commit")}
		}

		if files[name] {
			c := edits[full]
			if idx >= 0 && entries[idx].Mode == filemode.Dir {
				return plumbing.ZeroHash, &Error{Code: CodeInvalid, Path: full,
					Err: errors.New("a directory is at this path")}
			}
			if c.Delete {
				if idx >= 0 {
					entries = append(entries[:idx], entries[idx+1:]...)
				}
				continue
			}
			blob, err := r.writeBlob(c.Content)
			if err != nil {
				return plumbing.ZeroHash, err
			}
			entries = setEntry(entries, idx, object.TreeEntry{Name: name, Mode: filemode.Regular, Hash: blob})
			continue
		}

		// Only directory changes below this name: recurse.
		var sub plumbing.Hash
		if idx >= 0 {
			if entries[idx].Mode != filemode.Dir {
				return plumbing.ZeroHash, &Error{Code: CodeInvalid, Path: full,
					Err: errors.New("a file is at this path where a directory is written")}
			}
			sub = entries[idx].Hash
		}
		subHash, err := r.applyTree(sub, full+"/", edits)
		if err != nil {
			return plumbing.ZeroHash, err
		}
		if subHash.IsZero() {
			if idx >= 0 {
				entries = append(entries[:idx], entries[idx+1:]...)
			}
			continue
		}
		entries = setEntry(entries, idx, object.TreeEntry{Name: name, Mode: filemode.Dir, Hash: subHash})
	}

	if len(entries) == 0 {
		return plumbing.ZeroHash, nil
	}
	return r.writeTree(entries)
}

func setEntry(entries []object.TreeEntry, idx int, e object.TreeEntry) []object.TreeEntry {
	if idx >= 0 {
		entries[idx] = e
		return entries
	}
	return append(entries, e)
}

// writeTree stores a tree with entries in git's order and returns its hash.
func (r *Repo) writeTree(entries []object.TreeEntry) (plumbing.Hash, error) {
	sort.Slice(entries, func(i, j int) bool { return treeKey(entries[i]) < treeKey(entries[j]) })
	o := r.git.Storer.NewEncodedObject()
	o.SetType(plumbing.TreeObject)
	if err := (&object.Tree{Entries: entries}).Encode(o); err != nil {
		return plumbing.ZeroHash, fmt.Errorf("repo: encode tree: %w", err)
	}
	h, err := r.git.Storer.SetEncodedObject(o)
	if err != nil {
		return plumbing.ZeroHash, fmt.Errorf("repo: store tree: %w", err)
	}
	return h, nil
}

func (r *Repo) writeBlob(content []byte) (plumbing.Hash, error) {
	o := r.git.Storer.NewEncodedObject()
	o.SetType(plumbing.BlobObject)
	o.SetSize(int64(len(content)))
	w, err := o.Writer()
	if err != nil {
		return plumbing.ZeroHash, fmt.Errorf("repo: blob writer: %w", err)
	}
	if _, err := w.Write(content); err != nil {
		_ = w.Close()
		return plumbing.ZeroHash, fmt.Errorf("repo: write blob: %w", err)
	}
	if err := w.Close(); err != nil {
		return plumbing.ZeroHash, fmt.Errorf("repo: close blob: %w", err)
	}
	h, err := r.git.Storer.SetEncodedObject(o)
	if err != nil {
		return plumbing.ZeroHash, fmt.Errorf("repo: store blob: %w", err)
	}
	return h, nil
}

// treeKey is the sort key git uses for tree entries: a directory sorts as if its name ended in "/".
func treeKey(e object.TreeEntry) string {
	if e.Mode == filemode.Dir {
		return e.Name + "/"
	}
	return e.Name
}

func indexOf(entries []object.TreeEntry, name string) int {
	for i, e := range entries {
		if e.Name == name {
			return i
		}
	}
	return -1
}

// cleanPath checks a repository path: relative, slash-separated, no empty, "." or ".." parts.
func cleanPath(p string) (string, error) {
	if p == "" || strings.HasPrefix(p, "/") || strings.HasSuffix(p, "/") {
		return "", &Error{Code: CodeInvalid, Path: p, Err: errors.New("path must be relative and not end in /")}
	}
	for _, part := range strings.Split(p, "/") {
		if part == "" || part == "." || part == ".." || part == ".git" {
			return "", &Error{Code: CodeInvalid, Path: p, Err: errors.New("invalid path element")}
		}
	}
	return p, nil
}
