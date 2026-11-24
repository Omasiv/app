package api

import (
	"context"
	"errors"
	"strings"
)

// SiteKindLocal is SiteSummary.Kind for a site opened from a folder the user already has.
const SiteKindLocal = "local"

// LocalGit is the shell's system git for local sites. Core reads and builds commits itself
// (go-git on the folder's object DB); the one step that moves the user's branch and updates
// their working folder goes through here, so git's own checks guard their uncommitted work.
type LocalGit interface {
	// Probe describes the repository that holds folder.
	Probe(ctx context.Context, folder string) (LocalFolder, error)
	// Advance moves req.Branch from req.From to req.To (signing req.To first when req.Sign) and
	// updates the working folder. It returns the commit the branch now points at.
	// Errors: *LocalDirtyError, *LocalBranchElsewhereError, ErrLocalBranchMoved, ErrLocalBusy.
	Advance(ctx context.Context, req AdvanceRequest) (string, error)
	// DropRefs deletes every ref under prefix (the site's own refs when it is removed), with
	// git's own locking so a fetch or gc running at the same time is safe.
	DropRefs(ctx context.Context, repoDir, prefix string) error
}

// LocalFolder is what Probe found.
type LocalFolder struct {
	RepoDir  string   `json:"repoDir"`  // the repository's top folder
	Root     string   `json:"root"`     // the probed folder inside it, slash-separated; "" = the top
	Branch   string   `json:"branch"`   // checked out now; "" when detached
	Branches []string `json:"branches"` // local branches
	Detached bool     `json:"detached"`
	Bare     bool     `json:"bare"`
	Shallow  bool     `json:"shallow"`
	// InProgress: a rebase, merge or cherry-pick is in progress.
	InProgress bool `json:"inProgress"`
	// Unsupported lists settings the app can't work with, e.g. "extensions.objectformat=sha256".
	Unsupported []string        `json:"unsupported"`
	Signing     bool            `json:"signing"` // commit.gpgsign is on
	Name        string          `json:"name"`    // user.name
	Email       string          `json:"email"`   // user.email
	Worktrees   []LocalWorktree `json:"worktrees"`
}

// LocalWorktree is one working folder of the repository and the branch checked out there.
type LocalWorktree struct {
	Dir    string `json:"dir"`
	Branch string `json:"branch"`
}

// AdvanceRequest asks LocalGit.Advance to move a branch.
type AdvanceRequest struct {
	RepoDir, Branch, From, To string
	Sign                      bool
}

// LocalDirtyError: files the write changes have uncommitted changes in the folder.
type LocalDirtyError struct {
	Paths []string `json:"paths"`
}

func (e *LocalDirtyError) Error() string {
	return "uncommitted changes in: " + strings.Join(e.Paths, ", ")
}

// LocalBranchElsewhereError: the branch is checked out in another linked worktree.
type LocalBranchElsewhereError struct {
	Branch, Worktree string
}

func (e *LocalBranchElsewhereError) Error() string {
	return e.Branch + " is checked out in " + e.Worktree
}

var (
	// ErrLocalBranchMoved: the branch is not where the write was built (the user committed).
	ErrLocalBranchMoved = errors.New("api: the branch moved since it was read")
	// ErrLocalGitMissing: this device can't run git, so local sites can't be used.
	ErrLocalGitMissing = errors.New("api: git is not installed on this computer")
	// ErrLocalBusy: a rebase or merge is in progress, or HEAD is detached.
	ErrLocalBusy = errors.New("api: a rebase or merge is in progress in the folder")
	// ErrLocalBranchGone: the site's branch is no longer in the repository.
	ErrLocalBranchGone = errors.New("api: the site's branch is no longer in the repository")
)
