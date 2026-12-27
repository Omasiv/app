package fediverse

import (
	"context"
	"net/url"
	"time"

	"github.com/Omasiv/app/core/repo"
)

// Errors, matched with errors.Is. They carry the core's codes, so the shells switch on them.
var (
	// ErrUnauthorized: the token was refused (revoked or expired). Sign in again.
	ErrUnauthorized = &repo.Error{Code: repo.CodeAuth, Err: errSignIn}
	// ErrNotFound: the post is gone or not visible to this account.
	ErrNotFound = &repo.Error{Code: repo.CodeNotFound}
	// ErrNoMediaScope: the account was signed in before images were requested. Signing in again asks.
	ErrNoMediaScope = &repo.Error{Code: repo.CodeAuth, Err: errNoMedia}
)

// Provider is one signed-in account on one instance.
type Provider interface {
	Instance(ctx context.Context) (InstanceInfo, error)
	Verify(ctx context.Context) (Account, error)
	Post(ctx context.Context, in PostInput) (Post, error)
	// Own reads the account's newest posts, without its boosts, to find one that was made already.
	Own(ctx context.Context, accountID string) ([]OwnPost, error)
	// UploadMedia uploads one image and returns its id, for PostInput.MediaIDs.
	UploadMedia(ctx context.Context, m Media) (string, error)
	Replies(ctx context.Context, id string) (Thread, error)
	// Home reads a page of the posts of who the account follows into out, as the server gives them. q has its "limit" and "max_id".
	Home(ctx context.Context, q url.Values, out any) error
}

// InstanceInfo is what the editor needs to size a post.
type InstanceInfo struct {
	// MaxChars is the post length limit; URLChars is how many characters each link counts as.
	MaxChars, URLChars int
}

// Account is the signed-in user.
type Account struct {
	ID, Acct, DisplayName, Avatar string
}

// PostInput is a post to send. IdempotencyKey makes a retry return the same post.
type PostInput struct {
	Text, Visibility, Language, IdempotencyKey string
	// Media is attached to the post (up to four images), uploaded first.
	Media []Media
	// MediaIDs are images uploaded already (UploadMedia), attached after Media.
	MediaIDs []string
}

// Media is one image to attach: its bytes, type and alt text.
type Media struct {
	Data []byte
	MIME string
	Alt  string
}

// OwnPost is a post of the signed-in account. HTML is the server's markup of its text.
type OwnPost struct {
	Post
	HTML string
}

// Post is a post on the instance.
type Post struct {
	ID, URL string
}

// Reply is one reply to a post. HTML is the server's markup and must be sanitized before display.
type Reply struct {
	ID, URL, AuthorAcct, AuthorName, Avatar, HTML string
	At                                            time.Time
}

// Thread is a post's replies and counts.
type Thread struct {
	Replies                        []Reply
	ReplyCount, Favourites, Boosts int
}
