package fediverse

import (
	"context"
	"net/url"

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
	// ErrNoLikeScope: the account was signed in before likes were requested. Signing in again asks.
	ErrNoLikeScope = &repo.Error{Code: repo.CodeAuth, Err: errNoLikes}
)

// Provider is one signed-in account on one instance.
type Provider interface {
	Instance(ctx context.Context) (InstanceInfo, error)
	Verify(ctx context.Context) (Account, error)
	Post(ctx context.Context, in PostInput) (Post, error)
	// Own reads the account's newest posts, without its boosts, to find one that was made already.
	Own(ctx context.Context, accountID string) ([]OwnPost, error)
	// Statuses reads a page of the account's posts into out, as the server gives them. q has its filters and its "max_id".
	Statuses(ctx context.Context, accountID string, q url.Values, out any) error
	// UploadMedia uploads one image and returns its id, for PostInput.MediaIDs.
	UploadMedia(ctx context.Context, m Media) (string, error)
	// Status and Context read a post, and the posts before and after it in its thread, into out as the server gives them.
	Status(ctx context.Context, id string, out any) error
	Context(ctx context.Context, id string, out any) error
	// Favourite likes a post, or takes the like back. Doing either twice changes nothing.
	Favourite(ctx context.Context, id string, on bool) error
	// Reply answers a post, and reads the reply into out as the server gives it.
	Reply(ctx context.Context, in ReplyInput, out any) error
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

// ReplyInput answers the post To. Its IdempotencyKey makes a retry return the same reply.
type ReplyInput struct {
	To, Text, Visibility, Warning, IdempotencyKey string
	// MediaIDs are uploaded pictures, from UploadMedia.
	MediaIDs []string
}
