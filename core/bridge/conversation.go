package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/conversation"
	"github.com/Omasiv/app/core/posterr"
	"github.com/Omasiv/app/core/postmedia"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// Conversations on Bluesky and the fediverse (ADR 0254). network is "bluesky" or "fediverse". account and secret are the
// metadata and credentials of a Bluesky session, or a fediverse server's address and token; empty reads without a
// sign-in, which only Bluesky allows. The core keeps nothing.

// conversationNetwork is the network with the account, and the session a call may renew (nil on the fediverse).
func conversationNetwork(network, account, secret string) (conversation.Network, *atproto.Session, error) {
	switch network {
	case "bluesky":
		sess, err := restoreAccount(account, secret)
		if err != nil {
			return nil, nil, err
		}
		return &conversation.Bluesky{Client: newATProto(), Session: sess, Public: readerFetcher(false).AskAppView}, sess, nil
	case "fediverse":
		return &conversation.Fediverse{Provider: fediverseProvider(account, secret)}, nil, nil
	}
	return nil, nil, &repo.Error{Code: repo.CodeInvalid, Err: errors.New("no conversations on " + network)}
}

// ConversationRead reads the post id and its replies as a wire.Conversation. Its Value also comes with a code, for the
// session in it.
func ConversationRead(network, account, secret, id string) *Reply {
	n, sess, err := conversationNetwork(network, account, secret)
	if err != nil {
		return failureReply(err)
	}
	t, err := n.Read(context.Background(), id)
	out := wire.Conversation{
		Post: conversationPostWire(t.Post), Replies: make([]wire.ConversationPost, 0, len(t.Replies)), Trimmed: t.Trimmed,
		Limit: t.Limit, SignIn: t.SignIn, AllowLikes: t.AllowLikes,
	}
	for _, p := range t.Replies {
		out.Replies = append(out.Replies, conversationPostWire(p))
	}
	out.Account, out.Secret = accountStrings(sess)
	r := failureReply(err)
	r.Value = encode(out)
	return r
}

// ConversationLike likes the post id, or takes like back when it is given. Value is a wire.ConversationLiked, also with a
// code.
func ConversationLike(network, account, secret, id, like string) *Reply {
	n, sess, err := conversationNetwork(network, account, secret)
	if err != nil {
		return failureReply(err)
	}
	now, err := n.Like(context.Background(), id, like, time.Now())
	out := wire.ConversationLiked{Like: now}
	out.Account, out.Secret = accountStrings(sess)
	r := failureReply(err)
	r.Value = encode(out)
	return r
}

// ConversationKey makes the key of a new reply. The shell keeps it with the text until the reply is sent.
func ConversationKey() *Reply { return &Reply{Value: postTIDs.Next(time.Now())} }

// ConversationReply answers the post id. key is the reply's own, from ConversationKey. unanswered is the text of an
// earlier try that came back with Unanswered, "" when there was none. picturesJSON is a JSON array of
// wire.ConversationPicture, whose files are in uploadRoot; "" is none. Value is a wire.ConversationSent, also with a code.
func ConversationReply(network, account, secret, id, text, key, unanswered, uploadRoot, picturesJSON string) *Reply {
	pictures, err := replyPictures(uploadRoot, picturesJSON)
	if err != nil {
		return failureReply(err)
	}
	n, sess, err := conversationNetwork(network, account, secret)
	if err != nil {
		return failureReply(err)
	}
	sent, err := n.Reply(context.Background(), id, conversation.Draft{Text: text, Key: key, Unanswered: unanswered, Pictures: pictures}, time.Now())
	var maybe *posterr.MaybeSent
	out := wire.ConversationSent{Post: conversationPostWire(sent.Post), Earlier: sent.Earlier, Unanswered: errors.As(err, &maybe)}
	out.Account, out.Secret = accountStrings(sess)
	r := failureReply(err)
	r.Value = encode(out)
	return r
}

// replyPictures reads the pictures of a reply.
func replyPictures(root, picturesJSON string) ([]conversation.Picture, error) {
	if picturesJSON == "" {
		return nil, nil
	}
	var named []wire.ConversationPicture
	if err := json.Unmarshal([]byte(picturesJSON), &named); err != nil {
		return nil, repo.ErrInvalid
	}
	if len(named) > postmedia.MaxImages {
		return nil, conversation.ErrInvalid
	}
	var out []conversation.Picture
	for _, p := range named {
		data, _, err := readUploadFile(root, p.File)
		if err != nil {
			return nil, err
		}
		out = append(out, conversation.Picture{Data: data, About: p.About})
	}
	return out, nil
}

func conversationPostWire(p conversation.Post) wire.ConversationPost {
	out := wire.ConversationPost{
		ID: p.ID, URL: p.URL, Name: p.Name, Handle: p.Handle, Mention: p.Mention, Text: p.Text, Warning: p.Warning,
		Visibility: p.Visibility, Hidden: p.Hidden, Like: p.Like, Likes: p.Likes, Replies: p.Replies, Boosts: p.Boosts,
		Mine: p.Mine, Closed: p.Closed, Depth: p.Depth,
	}
	if !p.At.IsZero() {
		out.At = p.At.UTC().Format(time.RFC3339)
	}
	return out
}
