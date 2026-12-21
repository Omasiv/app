package repo

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/transport"
)

// Update asks for one ref to move from Old to New. Old is the value the caller based New on; the
// zero hash means the ref must not exist yet. New is the zero hash to delete the ref.
type Update struct {
	Ref string // full name, for example refs/heads/omasiv/drafts/posts/hello
	Old plumbing.Hash
	New plumbing.Hash
}

// Push applies all updates to the remote in one atomic push (ADR 0007).
//
// Each update's Old is checked against the server's ref before anything is sent: a mismatch is
// CodeStale and nothing moves. The server checks the same values again when it receives the
// push, so a ref that moves in between is CodeRejected and nothing moves either. A ref that must
// not exist (Old is zero) is checked against a fresh listing; that check cannot be made atomic
// with the push, so a create that races another device is caught by the server only when the
// other device's update landed before the push advertised refs.
func (r *Repo) Push(ctx context.Context, updates []Update) error {
	if len(updates) == 0 {
		return nil
	}
	for _, u := range updates {
		if !strings.HasPrefix(u.Ref, "refs/") || u.Ref == "refs/" {
			return &Error{Code: CodeInvalid, Ref: u.Ref, Err: errors.New("ref must start with refs/")}
		}
		if u.New.IsZero() && u.Old.IsZero() {
			return &Error{Code: CodeInvalid, Ref: u.Ref, Err: errors.New("delete of a ref that must not exist")}
		}
	}

	a, err := r.opts.access(ctx)
	if err != nil {
		return err
	}

	// Creates: the ref must be absent in a fresh listing.
	if needsCreateCheck(updates) {
		refs, err := r.listRemote(ctx, a)
		if err != nil {
			return err
		}
		for _, u := range updates {
			if !u.Old.IsZero() {
				continue
			}
			if h, ok := refs[u.Ref]; ok {
				return &Error{Code: CodeStale, Ref: u.Ref,
					Err: fmt.Errorf("ref exists at %s but was expected to be absent", h)}
			}
		}
	}

	var specs, required []config.RefSpec
	for _, u := range updates {
		newSrc := u.New.String()
		if u.New.IsZero() {
			newSrc = "" // an empty source deletes the ref
		}
		specs = append(specs, config.RefSpec(newSrc+":"+u.Ref))
		if !u.Old.IsZero() {
			required = append(required, config.RefSpec(u.Old.String()+":"+u.Ref))
		}
	}

	err = r.opts.run("push", func(progress io.Writer) error {
		return r.git.PushContext(ctx, &git.PushOptions{
			RemoteName:        remoteName,
			RefSpecs:          specs,
			RequireRemoteRefs: required,
			Atomic:            true,
			Auth:              a.auth,
			Progress:          progress,
		})
	})
	if err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) {
		return classifyPush(a.classify(err, r.url), err, updates)
	}
	return r.moveTracking(updates)
}

// moveTracking makes the remote-tracking refs match what was just pushed, so the next read sees
// the change without a fetch. Only refs/heads/* have tracking refs (Fetch maps that namespace).
// The remote has already moved when this runs, so a local failure here is returned as a plain
// error: it has no code, and the next Fetch brings the tracking refs back in line.
func (r *Repo) moveTracking(updates []Update) error {
	for _, u := range updates {
		branch, ok := strings.CutPrefix(u.Ref, "refs/heads/")
		if !ok {
			continue
		}
		tracking := plumbing.ReferenceName("refs/remotes/" + remoteName + "/" + branch)
		if u.New.IsZero() {
			if err := r.git.Storer.RemoveReference(tracking); err != nil {
				return fmt.Errorf("remove tracking ref %s: %w", tracking, err)
			}
			continue
		}
		if err := r.git.Storer.SetReference(plumbing.NewHashReference(tracking, u.New)); err != nil {
			return fmt.Errorf("update tracking ref %s: %w", tracking, err)
		}
	}
	return nil
}

func needsCreateCheck(updates []Update) bool {
	for _, u := range updates {
		if u.Old.IsZero() {
			return true
		}
	}
	return false
}

// listRemote returns the server's refs: name to hash.
func (r *Repo) listRemote(ctx context.Context, a access) (map[string]plumbing.Hash, error) {
	rem, err := r.git.Remote(remoteName)
	if err != nil {
		return nil, newErr(CodeInvalid, err)
	}
	list, err := rem.ListContext(ctx, &git.ListOptions{Auth: a.auth})
	if errors.Is(err, transport.ErrEmptyRemoteRepository) {
		// An empty remote has no refs yet; a first push creates them.
		return map[string]plumbing.Hash{}, nil
	}
	if err != nil {
		return nil, a.classify(err, r.url)
	}
	refs := make(map[string]plumbing.Hash, len(list))
	for _, ref := range list {
		refs[ref.Name().String()] = ref.Hash()
	}
	return refs, nil
}

var (
	reRequired = regexp.MustCompile(`remote ref (\S+) required to be \S+ but is`)
	reCommand  = regexp.MustCompile(`command error on (\S+):`)
)

// classifyPush maps a push failure to a Code. The go-git message is read here, because go-git
// reports these cases only as text. Unknown text stays CodeNetwork rather than guessing.
func classifyPush(wrapped error, raw error, updates []Update) error {
	var e *Error
	if errors.As(wrapped, &e) && e.Code != CodeNetwork {
		return wrapped
	}
	msg := raw.Error()
	if m := reRequired.FindStringSubmatch(msg); m != nil {
		return &Error{Code: CodeStale, Ref: m[1], Err: errors.New(msg)}
	}
	if strings.Contains(msg, "non-fast-forward update") {
		return &Error{Code: CodeStale, Ref: refFromMessage(msg, updates), Err: errors.New(msg)}
	}
	if m := reCommand.FindStringSubmatch(msg); m != nil {
		return &Error{Code: CodeRejected, Ref: m[1], Err: errors.New(msg)}
	}
	if strings.Contains(msg, "atomic transaction failed") {
		return &Error{Code: CodeRejected, Err: errors.New(msg)}
	}
	return wrapped
}

// refFromMessage returns the first update's ref named in a go-git message, or "".
func refFromMessage(msg string, updates []Update) string {
	for _, u := range updates {
		if strings.Contains(msg, u.Ref) {
			return u.Ref
		}
	}
	return ""
}

// Behind asks the server for its branches, without fetching, and says whether any differs from what the last fetch
// copied into refs/remotes/origin: a new commit, a new branch or one deleted (ADR 0177). A push from this device moves
// its tracking ref, so it is not reported.
func (r *Repo) Behind(ctx context.Context) (bool, error) {
	if !r.HasRemote() {
		return false, newErr(CodeInvalid, errors.New("no remote"))
	}
	a, err := r.opts.access(ctx)
	if err != nil {
		return false, err
	}
	remote, err := r.listRemote(ctx, a)
	if err != nil {
		return false, err
	}
	const tracking = "refs/remotes/" + remoteName + "/"
	local, err := r.Refs(tracking)
	if err != nil {
		return false, err
	}
	heads := 0
	for name, h := range remote {
		branch, ok := strings.CutPrefix(name, "refs/heads/")
		if !ok {
			continue
		}
		heads++
		if local[tracking+branch] != h {
			return true, nil
		}
	}
	return len(local) != heads, nil
}

// RemoteTip asks the server for one ref's tip, without fetching anything. It is the zero hash when the remote has no
// such ref, and an error when there is no remote.
func (r *Repo) RemoteTip(ctx context.Context, ref string) (plumbing.Hash, error) {
	if !r.HasRemote() {
		return plumbing.ZeroHash, newErr(CodeInvalid, errors.New("no remote"))
	}
	a, err := r.opts.access(ctx)
	if err != nil {
		return plumbing.ZeroHash, err
	}
	refs, err := r.listRemote(ctx, a)
	if err != nil {
		return plumbing.ZeroHash, err
	}
	return refs[ref], nil
}
