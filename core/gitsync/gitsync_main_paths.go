package gitsync

import (
	"errors"
	"fmt"
	"sort"

	"github.com/go-git/go-git/v6/plumbing"
)

// MainFileConflict describes a path changed on both the held local tree and
// fetched remote tree. Deleted marks the absence of a file on that side.
type MainFileConflict struct {
	Path                        string
	Local, Remote               []byte
	LocalDeleted, RemoteDeleted bool
}

// MainConflictFiles returns full-text values for paths that changed on both
// sides since the held work's common host tip.
func (r *Repo) MainConflictFiles() ([]MainFileConflict, error) {
	local, base, ok, err := r.mainTips()
	if err != nil || !ok {
		return nil, err
	}
	remote, err := r.tracking(r.opts.Branch)
	if err != nil {
		return nil, err
	}
	baseFiles, err := r.treeFiles(base)
	if err != nil {
		return nil, err
	}
	localFiles, err := r.treeFiles(local)
	if err != nil {
		return nil, err
	}
	remoteFiles, err := r.treeFiles(remote)
	if err != nil {
		return nil, err
	}
	paths := unionPaths(baseFiles, localFiles, remoteFiles)
	out := make([]MainFileConflict, 0)
	for _, p := range paths {
		lh, lok := localFiles[p]
		bh, bok := baseFiles[p]
		rh, rok := remoteFiles[p]
		localChanged := lok != bok || (lok && lh != bh)
		remoteChanged := rok != bok || (rok && rh != bh)
		if !localChanged || !remoteChanged || (lok == rok && (!lok || lh == rh)) {
			continue
		}
		item := MainFileConflict{Path: p, LocalDeleted: !lok, RemoteDeleted: !rok}
		if lok {
			item.Local, err = r.readFile(local.String(), p)
			if err != nil {
				return nil, err
			}
		}
		if rok {
			item.Remote, err = r.readFile(remote.String(), p)
			if err != nil {
				return nil, err
			}
		}
		out = append(out, item)
	}
	return out, nil
}

// ResolveMainFiles rebases held changes onto the fetched remote tip, applying
// an explicit local or remote choice for every conflicting path. Local-only
// changes are retained in the resulting tree.
func (r *Repo) ResolveMainFiles(localRev, remoteRev string, choices map[string]string) error {
	local, base, ok, err := r.mainTips()
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("gitsync: no held Library changes")
	}
	remote, err := r.tracking(r.opts.Branch)
	if err != nil {
		return err
	}
	if local.String() != localRev || remote.String() != remoteRev {
		return ErrConflict
	}
	conflicts, err := r.MainConflictFiles()
	if err != nil {
		return err
	}
	if len(choices) != len(conflicts) {
		return errors.New("gitsync: every conflicting path needs a choice")
	}
	conflictPaths := make(map[string]bool, len(conflicts))
	for _, c := range conflicts {
		choice, ok := choices[c.Path]
		if !ok || (choice != "local" && choice != "remote") {
			return fmt.Errorf("gitsync: invalid or missing choice for %s", c.Path)
		}
		conflictPaths[c.Path] = true
	}
	for p := range choices {
		if !conflictPaths[p] {
			return fmt.Errorf("gitsync: path %s is not conflicting", p)
		}
	}
	baseFiles, err := r.treeFiles(base)
	if err != nil {
		return err
	}
	localFiles, err := r.treeFiles(local)
	if err != nil {
		return err
	}
	remoteFiles, err := r.treeFiles(remote)
	if err != nil {
		return err
	}
	paths := unionPaths(baseFiles, localFiles, remoteFiles)
	edits := map[string]plumbing.Hash{}
	for _, p := range paths {
		lh, lok := localFiles[p]
		bh, bok := baseFiles[p]
		rh, rok := remoteFiles[p]
		localChanged := lok != bok || (lok && lh != bh)
		if !localChanged {
			continue
		}
		if conflictPaths[p] && choices[p] == "remote" {
			continue
		}
		if lok {
			edits[p] = lh
		} else {
			edits[p] = plumbing.ZeroHash
		}
		if !conflictPaths[p] && rok != bok && rok && rh == lh {
			delete(edits, p)
		}
	}
	parent, err := r.r.CommitObject(remote)
	if err != nil {
		return err
	}
	message := "Resolve Library file conflicts"
	author := Author{Name: parent.Author.Name, Email: parent.Author.Email, When: parent.Author.When}
	if len(edits) == 0 {
		if err := r.remember(heldMapping(local, remote)); err != nil {
			return err
		}
		if err := r.setRef(r.ownRef(mainSyncedSuffix), remote); err != nil {
			return err
		}
		if err := r.setRef(r.ownRef(mainLocalSuffix), remote); err != nil {
			return err
		}
		return r.forgetHeld()
	}
	commit, err := r.commitOn(remote, edits, message, author)
	if err != nil {
		return err
	}
	mapping := heldMapping(local, commit)
	if err := r.remember(mapping); err != nil {
		return err
	}
	if err := r.setRef(r.ownRef(mainSyncedSuffix), remote); err != nil {
		return err
	}
	if err := r.setRef(r.ownRef(mainLocalSuffix), commit); err != nil {
		return err
	}
	for _, ns := range []string{mainQuietRefs, mainMineRefs, mainBlockedRefs} {
		if err := r.clearNS(ns); err != nil {
			return err
		}
	}
	return nil
}

func heldMapping(local, replacement plumbing.Hash) map[plumbing.Hash]plumbing.Hash {
	return map[plumbing.Hash]plumbing.Hash{local: replacement}
}

func unionPaths(groups ...map[string]plumbing.Hash) []string {
	seen := map[string]bool{}
	for _, group := range groups {
		for p := range group {
			seen[p] = true
		}
	}
	paths := make([]string, 0, len(seen))
	for p := range seen {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	return paths
}

// SetHoldMain enables or disables local held commits. Call it when attaching
// a device-only repository that has slot-specific sync policy.
func (r *Repo) SetHoldMain(enabled bool) { r.opts.HoldMain = enabled }
