package bridge

import (
	"context"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// options builds the repo options for one call. An empty username and token mean no credential,
// which is right for a public repository.
func options(username, token string, events EventCallback) repo.Options {
	opts := repo.Options{Events: eventSink(events)}
	if username != "" || token != "" {
		opts.Credentials = func(context.Context) (repo.Credential, error) {
			return repo.Credential{Username: username, Password: token}, nil
		}
	}
	return opts
}

// Clone copies the site repository at url into dir as a bare partial clone with full history
// (ADR 0004). On success Value is dir.
func Clone(url, dir, username, token string, events EventCallback) *Reply {
	if _, err := repo.Clone(context.Background(), url, dir, options(username, token, events)); err != nil {
		return failureReply(err)
	}
	return &Reply{Value: dir}
}

// SiteIncoming asks the site's remote whether it has anything a fetch would bring: a new commit, or a branch made or
// deleted, since this device last fetched (ADR 0177). It lists the remote's branches and fetches nothing.
func SiteIncoming(dir, username, token string) *Reply {
	r, err := repo.Open(dir, options(username, token, nil))
	if err != nil {
		return failureReply(err)
	}
	in, err := r.Behind(context.Background())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.SyncIncoming{Incoming: in})}
}

// Fetch brings the clone at dir up to date with origin (ADR 0004).
func Fetch(dir, username, token string, events EventCallback) *Reply {
	r, err := repo.Open(dir, options(username, token, events))
	if err != nil {
		return failureReply(err)
	}
	if err := r.Fetch(context.Background()); err != nil {
		return failureReply(err)
	}
	return &Reply{Value: dir}
}
