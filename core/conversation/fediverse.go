package conversation

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Omasiv/app/core/fediverse"
	"github.com/Omasiv/app/core/posterr"
	"github.com/Omasiv/app/core/postmedia"
	"github.com/Omasiv/app/core/reader"
)

// Fediverse reads and answers with an account on its own server. Provider is nil without a sign-in, and then nothing is
// read.
type Fediverse struct{ Provider fediverse.Provider }

type fediPost struct {
	ID         string `json:"id"`
	ReplyTo    string `json:"in_reply_to_id"`
	Favourited bool   `json:"favourited"`
	Favourites int    `json:"favourites_count"`
	Replies    int    `json:"replies_count"`
	Boosts     int    `json:"reblogs_count"`
	Visibility string `json:"visibility"`
	Warning    string `json:"spoiler_text"`
	Content    string `json:"content"`
	Account    struct {
		ID   string `json:"id"`
		Acct string `json:"acct"`
	} `json:"account"`
}

func (f *Fediverse) Read(ctx context.Context, id string) (Thread, error) {
	if f.Provider == nil {
		return Thread{}, ErrSignedOut
	}
	if id == "" {
		return Thread{}, fmt.Errorf("%w: no post named", ErrInvalid)
	}
	var (
		status  json.RawMessage
		answers struct {
			Descendants []json.RawMessage `json:"descendants"`
		}
		me                          fediverse.Account
		info                        fediverse.InstanceInfo
		statusErr, answerErr, meErr error
		wait                        sync.WaitGroup
	)
	wait.Go(func() { statusErr = f.Provider.Status(ctx, id, &status) })
	wait.Go(func() { answerErr = f.Provider.Context(ctx, id, &answers) })
	wait.Go(func() { me, meErr = f.Provider.Verify(ctx) })
	// A server that does not say its limit has Mastodon's.
	wait.Go(func() { info, _ = f.Provider.Instance(ctx) })
	wait.Wait()
	for _, err := range []error{statusErr, answerErr, meErr} {
		if err != nil {
			return Thread{}, fediError(err)
		}
	}
	top, _, err := fediNode(status, me.ID)
	if err != nil {
		return Thread{}, err
	}
	top.post.ID = id
	nodes := map[string]*node{id: top}
	replyTo := map[string]string{}
	var order []string
	for _, raw := range answers.Descendants {
		n, p, err := fediNode(raw, me.ID)
		if err != nil {
			return Thread{}, err
		}
		if _, twice := nodes[p.ID]; twice {
			continue
		}
		nodes[p.ID], replyTo[p.ID] = n, p.ReplyTo
		order = append(order, p.ID)
	}
	for _, of := range order {
		parent, ok := nodes[replyTo[of]]
		if !ok {
			// What it answers was deleted, or this account does not see it.
			parent = &node{post: Post{ID: replyTo[of], Hidden: HiddenUnavailable, At: nodes[of].post.At}}
			nodes[replyTo[of]] = parent
			top.children = append(top.children, parent)
		}
		parent.children = append(parent.children, nodes[of])
	}
	out := Thread{Post: top.post, Limit: info.MaxChars}
	if out.Limit == 0 {
		out.Limit = 500
	}
	out.Replies, out.Trimmed = flatten(top)
	return out, nil
}

func fediNode(raw json.RawMessage, me string) (*node, fediPost, error) {
	var p fediPost
	shown, err := reader.FediversePost(raw)
	if err == nil {
		err = json.Unmarshal(raw, &p)
	}
	if err != nil {
		return nil, p, fmt.Errorf("conversation: a fediverse post can't be read: %w", err)
	}
	out := Post{
		ID: p.ID, URL: shown.URL, Name: shown.Name, Handle: shown.Handle, At: shown.Published,
		Text: shown.Content, Warning: shown.Warning, Visibility: p.Visibility,
		Likes: p.Favourites, Replies: p.Replies, Boosts: p.Boosts, Mine: me != "" && p.Account.ID == me,
	}
	if p.Favourited {
		out.Like = p.ID
	}
	if !out.Mine && p.Account.Acct != "" {
		out.Mention = "@" + p.Account.Acct
	}
	return &node{post: out}, p, nil
}

func fediError(err error) error {
	switch {
	case errors.Is(err, fediverse.ErrNoLikeScope):
		return ErrLikes
	case errors.Is(err, fediverse.ErrUnauthorized):
		return fmt.Errorf("%w: %w", ErrSignedOut, err)
	case errors.Is(err, fediverse.ErrNotFound):
		return ErrGone
	}
	return err
}

func (f *Fediverse) Like(ctx context.Context, id, like string, _ time.Time) (string, error) {
	if f.Provider == nil {
		return "", ErrSignedOut
	}
	if id == "" {
		return "", fmt.Errorf("%w: no post named", ErrInvalid)
	}
	if err := f.Provider.Favourite(ctx, id, like == ""); err != nil {
		return "", fediError(err)
	}
	if like == "" {
		return id, nil
	}
	return "", nil
}

// Reply answers to the same people as the post it answers, and keeps its content warning.
func (f *Fediverse) Reply(ctx context.Context, id string, d Draft, _ time.Time) (Sent, error) {
	text := strings.TrimSpace(d.Text)
	switch {
	case f.Provider == nil:
		return Sent{}, ErrSignedOut
	case d.Key == "" || id == "":
		return Sent{}, fmt.Errorf("%w: a reply needs its key and a post", ErrInvalid)
	case text == "" && len(d.Pictures) == 0:
		return Sent{}, fmt.Errorf("%w: write something to post", ErrInvalid)
	}
	mimes := make([]string, len(d.Pictures))
	for i, p := range d.Pictures {
		var err error
		if mimes[i], err = p.check(postmedia.MaxFediverseImage); err != nil {
			return Sent{}, err
		}
	}
	me, err := f.Provider.Verify(ctx)
	if err != nil {
		return Sent{}, fediError(err)
	}
	var parent fediPost
	if err := f.Provider.Status(ctx, id, &parent); err != nil {
		return Sent{}, fediError(err)
	}
	if d.Unanswered != "" {
		if out, err := f.find(ctx, id, d.Unanswered, me.ID); err != nil || out != nil {
			if err != nil {
				return Sent{}, err
			}
			return Sent{Post: *out, Earlier: true}, nil
		}
	}
	if parent.Visibility == "" {
		return Sent{}, fmt.Errorf("%w: the server does not say who sees the post", ErrInvalid)
	}
	// The server answers a key it has seen with the reply it made then, so another text or picture needs another key.
	sum := sha256.New()
	_, _ = fmt.Fprintf(sum, "%s\x00%s\x00%s", d.Key, id, text)
	var media []string
	for i, p := range d.Pictures {
		_, _ = fmt.Fprintf(sum, "\x00%x\x00%s", sha256.Sum256(p.Data), p.About)
		made, err := f.Provider.UploadMedia(ctx, fediverse.Media{Data: p.Data, MIME: mimes[i], Alt: strings.TrimSpace(p.About)})
		if err != nil {
			return Sent{}, fmt.Errorf("conversation: upload a picture: %w", fediError(err))
		}
		media = append(media, made)
	}
	var raw json.RawMessage
	err = f.Provider.Reply(ctx, fediverse.ReplyInput{
		To: id, Text: text, Visibility: parent.Visibility, Warning: parent.Warning, MediaIDs: media,
		IdempotencyKey: hex.EncodeToString(sum.Sum(nil)),
	}, &raw)
	if err != nil {
		return Sent{}, posterr.Making(fediError(err))
	}
	n, _, err := fediNode(raw, me.ID)
	if err != nil {
		// It is out, and only what the server said about it can't be read.
		return Sent{}, posterr.Making(fmt.Errorf("%w: %w", posterr.ErrAnswer, err))
	}
	return Sent{Post: n.post}, nil
}

// find looks for the user's answer to id with this text.
func (f *Fediverse) find(ctx context.Context, id, text, me string) (*Post, error) {
	var answers struct {
		Descendants []json.RawMessage `json:"descendants"`
	}
	if err := f.Provider.Context(ctx, id, &answers); err != nil {
		return nil, fediError(err)
	}
	for _, raw := range answers.Descendants {
		n, p, err := fediNode(raw, me)
		if err != nil {
			return nil, err
		}
		if n.post.Mine && p.ReplyTo == id && words(reader.PlainText(breaks.Replace(p.Content))) == words(text) {
			return &n.post, nil
		}
	}
	return nil, nil
}

// breaks keeps the words of two lines apart.
var breaks = strings.NewReplacer("<br", " <br", "</p>", "</p> ")

// words is text without its spaces and the names it mentions, which the server writes in its own way.
func words(s string) string {
	fields := slices.DeleteFunc(strings.Fields(s), func(w string) bool { return strings.HasPrefix(w, "@") })
	return strings.Join(fields, "")
}
