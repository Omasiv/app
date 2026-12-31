// Package conversation reads what people answered to a post on Bluesky or the fediverse, and likes and answers it (ADR
// 0254). Both networks give one shape. Nothing is kept: the network is the only store, and the shell passes the account
// for each call.
package conversation

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

// maxReplies is the most replies one thread has here.
const maxReplies = 500

var (
	// ErrSignedOut: there is no account on this device, or the network refused it.
	ErrSignedOut = errors.New("conversation: sign in to the account first")
	// ErrLikes: the sign-in is from before the app asked to like posts. Signing in again asks.
	ErrLikes = errors.New("conversation: this sign-in does not allow likes yet")
	// ErrClosed: the writer does not take replies.
	ErrClosed = errors.New("conversation: replies are turned off")
	// ErrGone: the network no longer has the post, or does not show it to this account.
	ErrGone = errors.New("conversation: the post is no longer there")
	// ErrInvalid: the text or the post's name can't be used.
	ErrInvalid = errors.New("conversation: not valid")
)

// Why a post has no text here (Post.Hidden).
const (
	// HiddenSignedIn: the writer shows posts only to people who are signed in to Bluesky.
	HiddenSignedIn = "signedIn"
	// HiddenUnavailable: it was deleted or is blocked, and keeps its place for its answers.
	HiddenUnavailable = "unavailable"
)

// Post is a post in a thread. Text is Markdown without the server's markup.
type Post struct {
	// ID names the post on its network: an at:// address, or the server's ID.
	ID, URL      string
	Name, Handle string
	// Mention is how an answer names the writer, "" where the network needs none.
	Mention       string
	At            time.Time
	Text, Warning string
	// Visibility is who sees the post on the fediverse, and so an answer to it. "" on Bluesky.
	Visibility string
	Hidden     string
	// Like is the user's like, to pass back when it is taken back; "" when there is none.
	Like                   string
	Likes, Replies, Boosts int
	Mine                   bool
	// Closed: its writer does not take replies from this account.
	Closed bool
	// Depth is 0 for the post itself, 1 for an answer to it.
	Depth int
}

// Thread is a post with its replies: the direct ones oldest first, each followed by its own answers.
type Thread struct {
	Post    Post
	Replies []Post
	// Trimmed: there are more replies than are here.
	Trimmed bool
	// Limit is how many characters a reply has at most.
	Limit int
	// SignIn: without a sign-in, so the thread can only be read. AllowLikes: signing in again allows likes.
	SignIn, AllowLikes bool
}

// Draft is a reply that is sent. Key is made once for it, and stays with it until it is sent, so sending it again makes no
// second reply.
type Draft struct {
	Text, Key string
	// Unanswered is the text of an earlier try that got no answer, which may be out; "" when there was none.
	Unanswered string
	// Pictures go with the text, or without any. A reply has at most postmedia.MaxImages.
	Pictures []Picture
}

// Picture is a picture of a reply, ready to upload, and what it shows.
type Picture struct {
	Data  []byte
	About string
}

// check is the type of a picture that a network with this limit takes.
func (p Picture) check(max int) (mime string, err error) {
	if len(p.Data) > max {
		return "", fmt.Errorf("%w: a picture is too large", ErrInvalid)
	}
	mime = http.DetectContentType(p.Data)
	if !strings.HasPrefix(mime, "image/") {
		return "", fmt.Errorf("%w: not a picture", ErrInvalid)
	}
	return mime, nil
}

// Sent is a reply that is out. Earlier: it is the one of the try that got no answer, with that try's text.
type Sent struct {
	Post    Post
	Earlier bool
}

// Network is an account on one network. An error of Reply that is a posterr.MaybeSent may have made the reply.
type Network interface {
	Read(ctx context.Context, id string) (Thread, error)
	// Like likes a post and returns the like. Given a like, it takes that back and returns "".
	Like(ctx context.Context, id, like string, now time.Time) (string, error)
	Reply(ctx context.Context, id string, d Draft, now time.Time) (Sent, error)
}

type node struct {
	post     Post
	children []*node
}

// flatten lists the answers under n in reading order, at most maxReplies.
func flatten(n *node) (out []Post, trimmed bool) {
	var walk func(*node, int)
	walk = func(n *node, depth int) {
		sort.SliceStable(n.children, func(i, j int) bool { return n.children[i].post.At.Before(n.children[j].post.At) })
		for _, c := range n.children {
			if len(out) >= maxReplies {
				trimmed = true
				return
			}
			c.post.Depth = depth
			out = append(out, c.post)
			walk(c, depth+1)
		}
	}
	walk(n, 1)
	return out, trimmed
}
