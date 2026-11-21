package gitsync

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/client"
	"github.com/go-git/go-git/v6/plumbing/transport"
)

// RemoteInfo is what a remote advertises.
type RemoteInfo struct {
	DefaultBranch string   // what HEAD points at; "" for an empty repository
	Branches      []string // sorted; draft branches included
}

// ListRemote asks the repository at url for its branches without cloning it.
// It is how a URL and a credential are checked before a site is added.
func ListRemote(
	ctx context.Context,
	url string,
	creds CredentialsFunc,
) (info RemoteInfo, err error) {
	if err := ctx.Err(); err != nil {
		return RemoteInfo{}, err
	}
	u, err := transport.ParseURL(url)
	if err != nil || u == nil || u.Host == "" && u.Scheme != "file" {
		return RemoteInfo{}, fmt.Errorf("gitsync: list remote: %q is not a repository URL", url)
	}
	auth, err := credentialOptions(ctx, creds)
	if err != nil {
		return RemoteInfo{}, err
	}
	sess, err := client.New(auth.opts...).
		Handshake(ctx, &transport.Request{URL: u, Command: transport.UploadPackService})
	if err != nil {
		return RemoteInfo{}, fmt.Errorf("gitsync: list remote: %w", auth.err(err))
	}
	defer func() {
		if cerr := sess.Close(); err == nil && cerr != nil {
			err = fmt.Errorf("gitsync: list remote: %w", cerr)
		}
	}()

	adv, err := sess.GetRemoteRefs(ctx, nil)
	if errors.Is(err, transport.ErrEmptyRemoteRepository) {
		return RemoteInfo{}, nil
	}
	if err != nil {
		return RemoteInfo{}, fmt.Errorf("gitsync: list remote: %w", auth.err(err))
	}
	for _, ref := range adv.References {
		switch {
		case ref.Name() == plumbing.HEAD && ref.Type() == plumbing.SymbolicReference && ref.Target().IsBranch():
			info.DefaultBranch = ref.Target().Short()
		case ref.Name().IsBranch() && ref.Type() == plumbing.HashReference:
			info.Branches = append(info.Branches, ref.Name().Short())
		}
	}
	sort.Strings(info.Branches)
	// HEAD may name a branch that does not exist (an unborn default branch).
	if i := sort.SearchStrings(info.Branches, info.DefaultBranch); i == len(info.Branches) ||
		info.Branches[i] != info.DefaultBranch {
		info.DefaultBranch = ""
	}
	return info, nil
}
