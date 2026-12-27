package reader

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
)

// SocialPost is a post of Bluesky or the fediverse as a conversation shows it (ADR 0254). Content is Markdown, without any markup
// of the server's.
type SocialPost struct {
	Item
	Name, Handle string
	// Warning is what the writer, or a label, puts in front of the post. Content does not repeat it.
	Warning string
	// SignedInOnly: the writer asks that only people who are signed in to Bluesky see it.
	SignedInOnly bool
}

// BlueskyPost reads an app.bsky.feed.defs#postView. isSignedIn says that it was read with the user's account.
func BlueskyPost(raw json.RawMessage, isSignedIn bool) (SocialPost, error) {
	var p bskyPost
	if err := json.Unmarshal(raw, &p); err != nil {
		return SocialPost{}, err
	}
	out := SocialPost{
		Item: bskyItem(p, isSignedIn), Name: p.Author.name(), Handle: p.Author.Handle,
		SignedInOnly: !isSignedIn && p.Author.isSignedInOnly(),
	}
	// The writer's clock can be wrong, and the service's is not.
	if seen := parseTime(p.IndexedAt); !seen.IsZero() && seen.Before(out.Published) {
		out.Published = seen
	}
	if p.isSensitive() {
		out.Warning = "Sensitive content"
	}
	return out, nil
}

// FediversePost reads a Mastodon status.
func FediversePost(raw json.RawMessage) (SocialPost, error) {
	var p fediversePost
	if err := json.Unmarshal(raw, &p); err != nil {
		return SocialPost{}, err
	}
	warning := strings.TrimSpace(p.Warning)
	if warning == "" && p.Sensitive && len(p.Media) > 0 {
		warning = "Sensitive content"
	}
	p.Warning = ""
	return SocialPost{Item: fediverseItem(p), Name: p.Account.name(), Handle: p.Account.Acct, Warning: warning}, nil
}

// PlainText is the text of HTML on one line.
func PlainText(s string) string { return clean(s) }

// AskAppView asks Bluesky's public service, without a sign-in.
func (f *Fetcher) AskAppView(ctx context.Context, method string, q url.Values, out any) error {
	return f.getJSON(ctx, f.appView(method, q), out)
}
