package conversation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/posterr"
	"github.com/Omasiv/app/core/postmedia"
	"github.com/Omasiv/app/core/reader"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/standardsite"
)

const (
	likeCollection = "app.bsky.feed.like"
	threadMethod   = "app.bsky.feed.getPostThread"
	// threadDepth is how deep answers to answers are asked for.
	threadDepth = 100
	// maxThread bounds the answer with a thread.
	maxThread = 32 << 20
)

// Bluesky reads and answers as Session, or only reads when it is nil.
type Bluesky struct {
	Client *atproto.Client
	// Session is changed in place when a call renews it, also when the call fails: a session renews once, so the shell must
	// save it.
	Session *atproto.Session
	// Public asks Bluesky without a sign-in.
	Public func(ctx context.Context, method string, q url.Values, out any) error
}

type bskyThread struct {
	Type    string          `json:"$type"`
	Raw     json.RawMessage `json:"post"`
	Replies []bskyThread    `json:"replies"`
}

type bskyPost struct {
	URI    string `json:"uri"`
	CID    string `json:"cid"`
	Author struct {
		DID string `json:"did"`
	} `json:"author"`
	Replies int `json:"replyCount"`
	Likes   int `json:"likeCount"`
	Reposts int `json:"repostCount"`
	Viewer  struct {
		Like          string `json:"like"`
		ReplyDisabled bool   `json:"replyDisabled"`
	} `json:"viewer"`
	Record struct {
		Reply *struct {
			Root bskyRef `json:"root"`
		} `json:"reply"`
	} `json:"record"`
}

type bskyRef struct {
	URI string `json:"uri"`
	CID string `json:"cid"`
}

// do makes a call as the user, and keeps in Session what it changed.
func (b *Bluesky) do(ctx context.Context, r atproto.Request, out any) error {
	next, err := b.Client.Do(ctx, *b.Session, r, out)
	*b.Session = next
	return refused(err)
}

// refused turns a refusal of the account, or of renewing its session, into ErrSignedOut.
func refused(err error) error {
	var x *atproto.XRPCError
	if repo.CodeOf(err) == repo.CodeAuth || errors.As(err, &x) && x.Status == http.StatusUnauthorized {
		return fmt.Errorf("%w: %w", ErrSignedOut, err)
	}
	return err
}

// thread asks for a post and its answers. isSignedIn says that it was read as the user; without a sign-in that allows
// it, the public answer is read.
func (b *Bluesky) thread(ctx context.Context, id string, depth int) (t bskyThread, isSignedIn, isRefused bool, err error) {
	if _, collection, _, err := atproto.ParseRecordURI(id); err != nil || collection != standardsite.PostCollection {
		return t, false, false, fmt.Errorf("%w: not a Bluesky post", ErrInvalid)
	}
	q := url.Values{"uri": {id}, "depth": {fmt.Sprint(depth)}, "parentHeight": {"0"}}
	var got struct {
		Thread bskyThread `json:"thread"`
	}
	if b.Session != nil && atproto.ScopeAllowsThreads(b.Session.Scope) {
		err = b.do(ctx, atproto.Request{Method: http.MethodGet, NSID: threadMethod, Query: q, MaxAnswer: maxThread}, &got)
		var x *atproto.XRPCError
		switch {
		case err == nil:
			isSignedIn = true
		case errors.Is(err, ErrSignedOut):
			isRefused = true
		case errors.As(err, &x) && (x.Code == "NotFound" || x.Status == http.StatusNotFound):
			return t, true, false, ErrGone
		case errors.As(err, &x) && x.Status == http.StatusForbidden:
		default:
			return t, false, false, err
		}
	}
	if !isSignedIn {
		err = b.Public(ctx, threadMethod, q, &got)
		var s *reader.StatusError
		if errors.As(err, &s) && (s.Code == http.StatusBadRequest || s.Code == http.StatusNotFound) {
			return t, false, isRefused, ErrGone
		}
		if err != nil {
			return t, false, isRefused, err
		}
	}
	if got.Thread.Type != "app.bsky.feed.defs#threadViewPost" {
		return t, isSignedIn, isRefused, ErrGone
	}
	return got.Thread, isSignedIn, isRefused, nil
}

func (b *Bluesky) Read(ctx context.Context, id string) (Thread, error) {
	got, isSignedIn, isRefused, err := b.thread(ctx, id, threadDepth)
	if err != nil {
		return Thread{}, err
	}
	top, err := b.node(got, isSignedIn)
	if err != nil {
		return Thread{}, err
	}
	out := Thread{Post: top.post, Limit: standardsite.MaxPostGraphemes, SignIn: b.Session == nil || isRefused}
	out.AllowLikes = !out.SignIn && (!isSignedIn || !atproto.ScopeAllowsLikes(b.Session.Scope))
	out.Replies, out.Trimmed = flatten(top)
	return out, nil
}

// node reads a post and its answers. A deleted or blocked answer comes without its own answers, so it is left out.
func (b *Bluesky) node(t bskyThread, isSignedIn bool) (*node, error) {
	p, err := b.post(t.Raw, isSignedIn)
	if err != nil {
		return nil, err
	}
	n := &node{post: p}
	for _, r := range t.Replies {
		if r.Type != "app.bsky.feed.defs#threadViewPost" {
			continue
		}
		c, err := b.node(r, isSignedIn)
		if err != nil {
			return nil, err
		}
		n.children = append(n.children, c)
	}
	return n, nil
}

func (b *Bluesky) post(raw json.RawMessage, isSignedIn bool) (Post, error) {
	var p bskyPost
	shown, err := reader.BlueskyPost(raw, isSignedIn)
	if err == nil {
		err = json.Unmarshal(raw, &p)
	}
	if err != nil {
		return Post{}, fmt.Errorf("conversation: a Bluesky post can't be read: %w", err)
	}
	out := Post{
		ID: p.URI, URL: shown.URL, Name: shown.Name, Handle: shown.Handle, At: shown.Published,
		Text: shown.Content, Warning: shown.Warning,
		Like: p.Viewer.Like, Likes: p.Likes, Replies: p.Replies, Boosts: p.Reposts,
		Mine: b.Session != nil && p.Author.DID == b.Session.Identity.DID, Closed: p.Viewer.ReplyDisabled,
	}
	if shown.SignedInOnly && !out.Mine {
		out.Hidden, out.Name, out.Handle, out.Text, out.Warning = HiddenSignedIn, "", "", "", ""
	}
	return out, nil
}

// current reads the post alone, for its version and what the user did with it.
func (b *Bluesky) current(ctx context.Context, id string) (bskyPost, error) {
	if b.Session == nil {
		return bskyPost{}, ErrSignedOut
	}
	t, _, isRefused, err := b.thread(ctx, id, 0)
	if err != nil {
		return bskyPost{}, err
	}
	if isRefused {
		return bskyPost{}, ErrSignedOut
	}
	var p bskyPost
	if err := json.Unmarshal(t.Raw, &p); err != nil {
		return bskyPost{}, fmt.Errorf("conversation: a Bluesky post can't be read: %w", err)
	}
	return p, nil
}

func (b *Bluesky) Like(ctx context.Context, id, like string, now time.Time) (string, error) {
	if b.Session == nil {
		return "", ErrSignedOut
	}
	if !atproto.ScopeAllowsLikes(b.Session.Scope) {
		return "", ErrLikes
	}
	if like != "" {
		did, collection, rkey, err := atproto.ParseRecordURI(like)
		if err != nil || collection != likeCollection || did != b.Session.Identity.DID {
			return "", fmt.Errorf("%w: not a like of this account", ErrInvalid)
		}
		next, err := b.Client.DeleteRecord(ctx, *b.Session, likeCollection, rkey)
		*b.Session = next
		return "", likeError(err)
	}
	p, err := b.current(ctx, id)
	if err != nil {
		return "", err
	}
	// Liked in another app since the thread was read: a second like would count twice.
	if p.Viewer.Like != "" {
		return p.Viewer.Like, nil
	}
	made, next, err := b.Client.CreateRecord(ctx, *b.Session, likeCollection, map[string]any{
		"$type": likeCollection, "subject": bskyRef{URI: p.URI, CID: p.CID}, "createdAt": now.UTC().Format("2006-01-02T15:04:05.000Z"),
	})
	*b.Session = next
	return made.URI, likeError(err)
}

func likeError(err error) error {
	var x *atproto.XRPCError
	if errors.As(err, &x) && x.Status == http.StatusForbidden {
		return ErrLikes
	}
	return refused(err)
}

// Reply writes the reply under the draft's key, so a second try, also with another text, replaces the first.
func (b *Bluesky) Reply(ctx context.Context, id string, d Draft, now time.Time) (Sent, error) {
	if d.Key == "" {
		return Sent{}, fmt.Errorf("%w: a reply needs its key", ErrInvalid)
	}
	// Checked before anything is uploaded.
	images := make([]standardsite.Image, len(d.Pictures))
	mimes := make([]string, len(d.Pictures))
	for i, p := range d.Pictures {
		var err error
		if mimes[i], err = p.check(postmedia.MaxBlueskyImage); err != nil {
			return Sent{}, err
		}
		images[i].Alt = strings.TrimSpace(p.About)
	}
	if _, err := standardsite.PostRecord(d.Text, now, nil, images); err != nil {
		return Sent{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	parent, err := b.current(ctx, id)
	if err != nil {
		return Sent{}, err
	}
	if parent.Viewer.ReplyDisabled {
		return Sent{}, ErrClosed
	}
	for i, p := range d.Pictures {
		blob, next, err := b.Client.UploadBlob(ctx, *b.Session, p.Data, mimes[i])
		*b.Session = next
		if err != nil {
			return Sent{}, fmt.Errorf("conversation: upload a picture: %w", refused(err))
		}
		images[i].Blob = blob
	}
	record, err := standardsite.PostRecord(d.Text, now, nil, images)
	if err != nil {
		return Sent{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	at := bskyRef{URI: parent.URI, CID: parent.CID}
	root := at
	if r := parent.Record.Reply; r != nil {
		root = r.Root
	}
	record["reply"] = map[string]any{"root": root, "parent": at}
	made, next, err := b.Client.PutRecord(ctx, *b.Session, standardsite.PostCollection, d.Key, record)
	*b.Session = next
	if err != nil {
		return Sent{}, posterr.Making(refused(err))
	}
	// Bluesky takes some seconds to show it, so it is made from what was sent.
	me := b.Session.Identity
	raw, err := json.Marshal(map[string]any{
		"uri": made.URI, "cid": made.CID, "author": map[string]string{"did": me.DID, "handle": strings.TrimPrefix(me.Handle, "@")},
		"record": record, "embed": shownImages(me.DID, images),
	})
	if err != nil {
		return Sent{}, err
	}
	p, err := b.post(raw, true)
	return Sent{Post: p}, err
}

// shownImages is what Bluesky says about a post's images once it shows it. nil is none.
func shownImages(did string, images []standardsite.Image) any {
	if len(images) == 0 {
		return nil
	}
	var out []map[string]string
	for _, im := range images {
		at := "/plain/" + did + "/" + im.Blob.Ref["$link"]
		out = append(out, map[string]string{
			"alt": im.Alt, "thumb": "https://cdn.bsky.app/img/feed_thumbnail" + at, "fullsize": "https://cdn.bsky.app/img/feed_fullsize" + at,
		})
	}
	return map[string]any{"$type": "app.bsky.embed.images#view", "images": out}
}
