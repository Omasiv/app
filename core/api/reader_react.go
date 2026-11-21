package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/webxsid/pressroom/core/reader"
)

// Reactions (ADR 0044): like and comment on atproto posts from the Reader. RSS items have none.

// reactionTarget is the Bluesky post a reaction points at: its address and content hash, and the
// root of the thread it belongs to (the post itself when it is not a reply).
type reactionTarget struct {
	URI, CID         string
	RootURI, RootCID string
}

const (
	reasonNotAtproto = "Likes and replies work on Bluesky and Standard.site posts."
	reasonNoBskyPost = "This post has no Bluesky post to like or reply to."
)

type bskyPostView struct {
	URI    string `json:"uri"`
	CID    string `json:"cid"`
	Record struct {
		Reply *struct {
			Root struct{ URI, CID string } `json:"root"`
		} `json:"reply"`
	} `json:"record"`
}

// publicJSON reads a public (unauthenticated) JSON answer.
func (s *Service) publicJSON(ctx context.Context, rawURL string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "pressroom")
	resp, err := s.httpc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (s *Service) appView() string {
	if s.appViewBase != "" {
		return strings.TrimRight(s.appViewBase, "/")
	}
	return "https://public.api.bsky.app"
}

// bskyPost reads a post from the AppView, with its thread root.
func (s *Service) bskyPost(ctx context.Context, uri string) (reactionTarget, error) {
	var out struct {
		Posts []bskyPostView `json:"posts"`
	}
	if err := s.publicJSON(ctx, s.appView()+"/xrpc/app.bsky.feed.getPosts?"+url.Values{"uris": {uri}}.Encode(), &out); err != nil {
		return reactionTarget{}, fmt.Errorf("api: look up the post: %w", err)
	}
	if len(out.Posts) == 0 || out.Posts[0].CID == "" {
		return reactionTarget{}, fmt.Errorf("api: the post %s was not found", uri)
	}
	p := out.Posts[0]
	t := reactionTarget{URI: p.URI, CID: p.CID, RootURI: p.URI, RootCID: p.CID}
	if r := p.Record.Reply; r != nil && r.Root.URI != "" && r.Root.CID != "" {
		t.RootURI, t.RootCID = r.Root.URI, r.Root.CID
	}
	return t, nil
}

// reactionTarget finds what a reaction to the item points at. A non-empty reason says why it
// cannot be reacted to (not an error: the UI shows it); an error means the lookup failed.
func (s *Service) reactionTarget(
	ctx context.Context,
	src reader.Source,
	item reader.Item,
) (reactionTarget, string, error) {
	switch src.Kind {
	case reader.KindBluesky:
		t, err := s.bskyPost(ctx, item.Ref)
		return t, "", err
	case reader.KindStandard:
		did, collection, rkey := splitAtURI(item.Ref)
		if did == "" || collection == "" || rkey == "" {
			return reactionTarget{}, reasonNoBskyPost, nil
		}
		_, pds, err := identityResolver{s}.Resolve(ctx, did)
		if err != nil {
			return reactionTarget{}, "", fmt.Errorf("api: look up %s: %w", did, err)
		}
		var rec struct {
			Value struct {
				Ref struct{ URI, CID string } `json:"bskyPostRef"`
			} `json:"value"`
		}
		q := url.Values{"repo": {did}, "collection": {collection}, "rkey": {rkey}}
		if err := s.publicJSON(ctx, strings.TrimRight(pds, "/")+"/xrpc/com.atproto.repo.getRecord?"+q.Encode(), &rec); err != nil {
			return reactionTarget{}, "", fmt.Errorf("api: read the document: %w", err)
		}
		if rec.Value.Ref.URI == "" || rec.Value.Ref.CID == "" {
			return reactionTarget{}, reasonNoBskyPost, nil
		}
		t, err := s.bskyPost(ctx, rec.Value.Ref.URI)
		return t, "", err
	default:
		return reactionTarget{}, reasonNotAtproto, nil
	}
}

func splitAtURI(uri string) (did, collection, rkey string) {
	parts := strings.Split(strings.TrimPrefix(uri, "at://"), "/")
	for len(parts) < 3 {
		parts = append(parts, "")
	}
	return parts[0], parts[1], parts[2]
}

// Errors the UI turns into a prompt.
var (
	ErrNoReactIdentity  = errors.New("sign in with an atproto account in Settings to like or reply")
	ErrChooseIdentity   = errors.New("choose which atproto account to use")
	ErrNeedReactAllowed = errors.New("this account needs to allow likes and replies: sign in again")
)

const (
	collLike      = "app.bsky.feed.like"
	likesFile     = "likes.json"
	maxReplyChars = 300
)

// ReactionState is what the Reader shows for one post.
type ReactionState struct {
	// Available: the post can be liked and replied to. Reason says why not.
	Available bool   `json:"available"`
	Reason    string `json:"reason"`
	// Liked: this device liked it.
	Liked bool `json:"liked"`
	// CanReact: at least one atproto account may write likes; Identities are the accounts.
	CanReact   bool              `json:"canReact"`
	Identities []AtprotoIdentity `json:"identities"`
}

// ReplyResult is a posted comment.
type ReplyResult struct {
	URI string `json:"uri"`
	// URL opens the comment on bsky.app.
	URL string `json:"url"`
}

type likeEntry struct {
	DID     string `json:"did"`
	LikeURI string `json:"likeURI"`
}

func (s *Service) likesPath() string { return filepath.Join(s.readerDir(), likesFile) }

// readLikes returns the likes this device made, by the URI of the liked post.
func (s *Service) readLikes() (map[string]likeEntry, error) {
	out := map[string]likeEntry{}
	b, err := os.ReadFile(s.likesPath())
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, fmt.Errorf("api: read likes: %w", err)
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("api: parse %s: %w", likesFile, err)
	}
	return out, nil
}

func (s *Service) writeLikes(m map[string]likeEntry) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.readerDir(), 0o755); err != nil {
		return fmt.Errorf("api: save likes: %w", err)
	}
	if err := os.WriteFile(s.likesPath(), b, 0o644); err != nil {
		return fmt.Errorf("api: save likes: %w", err)
	}
	return nil
}

// reactionIdentity picks the account to react as: the named one, or the only one.
func (s *Service) reactionIdentity(identityID string) (AtprotoIdentity, error) {
	list, err := s.ListAtproto()
	if err != nil {
		return AtprotoIdentity{}, err
	}
	var pick *AtprotoIdentity
	switch {
	case identityID != "":
		for i := range list {
			if list[i].ID == identityID {
				pick = &list[i]
			}
		}
		if pick == nil {
			return AtprotoIdentity{}, ErrNotFound
		}
	case len(list) == 0:
		return AtprotoIdentity{}, ErrNoReactIdentity
	case len(list) > 1:
		return AtprotoIdentity{}, ErrChooseIdentity
	default:
		pick = &list[0]
	}
	if !pick.CanReact {
		return AtprotoIdentity{}, ErrNeedReactAllowed
	}
	return *pick, nil
}

func (s *Service) reactionState(
	ctx context.Context,
	src reader.Source,
	item reader.Item,
) (ReactionState, reactionTarget, error) {
	list, err := s.ListAtproto()
	if err != nil {
		return ReactionState{}, reactionTarget{}, err
	}
	st := ReactionState{Identities: list}
	for _, x := range list {
		st.CanReact = st.CanReact || x.CanReact
	}
	t, reason, err := s.reactionTarget(ctx, src, item)
	if err != nil {
		return ReactionState{}, reactionTarget{}, err
	}
	if reason != "" {
		st.Reason = reason
		return st, reactionTarget{}, nil
	}
	st.Available = true
	likes, err := s.readLikes()
	if err != nil {
		return ReactionState{}, reactionTarget{}, err
	}
	_, st.Liked = likes[t.URI]
	return st, t, nil
}

// GetReactions says whether a post can be liked and replied to, and whether this device liked it.
// A lookup that fails is reported as unavailable with the reason, not as an error.
func (s *Service) GetReactions(
	ctx context.Context,
	sourceID, itemID string,
) (ReactionState, error) {
	src, item, _, err := s.findFeedItem(sourceID, itemID)
	if err != nil {
		return ReactionState{}, err
	}
	st, _, err := s.reactionState(ctx, src, item)
	if err != nil {
		list, _ := s.ListAtproto()
		return ReactionState{
			Reason:     "Could not check this post right now: " + err.Error(),
			Identities: list,
		}, nil
	}
	return st, nil
}

// LikeFeedItem likes (like = true) or unlikes a post as the chosen account (""= the only one).
// Liking a post already liked on this device, or unliking one that is not, changes nothing.
func (s *Service) LikeFeedItem(
	ctx context.Context,
	sourceID, itemID, identityID string,
	like bool,
) (ReactionState, error) {
	src, item, _, err := s.findFeedItem(sourceID, itemID)
	if err != nil {
		return ReactionState{}, err
	}
	id, err := s.reactionIdentity(identityID)
	if err != nil {
		return ReactionState{}, err
	}
	st, t, err := s.reactionState(ctx, src, item)
	if err != nil {
		return ReactionState{}, err
	}
	if !st.Available {
		return st, fmt.Errorf("api: %s", st.Reason)
	}
	s.likesMu.Lock()
	defer s.likesMu.Unlock()
	likes, err := s.readLikes()
	if err != nil {
		return ReactionState{}, err
	}
	have, liked := likes[t.URI]
	if like == liked {
		return st, nil
	}
	sess, xc, err := s.atprotoSession(ctx, id.DID)
	if err != nil {
		return ReactionState{}, err
	}
	if like {
		rkey := s.tids.Next(s.now())
		rec := map[string]any{
			"$type": collLike, "subject": map[string]any{"uri": t.URI, "cid": t.CID},
			"createdAt": s.now().UTC().Format("2006-01-02T15:04:05.000Z"),
		}
		res, err := xc.PutRecord(ctx, sess, collLike, rkey, rec)
		if err != nil {
			return ReactionState{}, fmt.Errorf("api: like: %w", err)
		}
		likes[t.URI] = likeEntry{DID: id.DID, LikeURI: res.URI}
	} else {
		_, _, rkey := splitAtURI(have.LikeURI)
		if have.DID != id.DID {
			// Undo it as the account that liked it.
			if sess, xc, err = s.atprotoSession(ctx, have.DID); err != nil {
				return ReactionState{}, err
			}
		}
		if err := xc.DeleteRecord(ctx, sess, collLike, rkey); err != nil {
			return ReactionState{}, fmt.Errorf("api: unlike: %w", err)
		}
		delete(likes, t.URI)
	}
	if err := s.writeLikes(likes); err != nil {
		return ReactionState{}, err
	}
	st.Liked = like
	return st, nil
}

// ReplyToFeedItem posts a comment on a post as the chosen account: a Bluesky reply, up to 300
// characters. In a thread it points at the thread's root and at this post as the parent.
func (s *Service) ReplyToFeedItem(
	ctx context.Context,
	sourceID, itemID, identityID, text string,
) (ReplyResult, error) {
	text = strings.TrimSpace(text)
	switch {
	case text == "":
		return ReplyResult{}, errors.New("write something to reply")
	case !utf8.ValidString(text):
		return ReplyResult{}, errors.New("the reply is not valid text")
	case Graphemes(text) > maxReplyChars:
		return ReplyResult{}, fmt.Errorf(
			"the reply is too long: up to %d characters",
			maxReplyChars,
		)
	}
	src, item, _, err := s.findFeedItem(sourceID, itemID)
	if err != nil {
		return ReplyResult{}, err
	}
	id, err := s.reactionIdentity(identityID)
	if err != nil {
		return ReplyResult{}, err
	}
	t, reason, err := s.reactionTarget(ctx, src, item)
	if err != nil {
		return ReplyResult{}, err
	}
	if reason != "" {
		return ReplyResult{}, fmt.Errorf("api: %s", reason)
	}
	sess, xc, err := s.atprotoSession(ctx, id.DID)
	if err != nil {
		return ReplyResult{}, err
	}
	post := map[string]any{
		"$type": collPost, "text": text, "createdAt": s.now().UTC().Format("2006-01-02T15:04:05.000Z"),
		"reply": map[string]any{
			"root":   map[string]any{"uri": t.RootURI, "cid": t.RootCID},
			"parent": map[string]any{"uri": t.URI, "cid": t.CID},
		},
	}
	if facets := linkFacets(text); len(facets) > 0 {
		post["facets"] = facets
	}
	rkey := s.tids.Next(s.now())
	res, err := xc.PutRecord(ctx, sess, collPost, rkey, post)
	if err != nil {
		return ReplyResult{}, fmt.Errorf("api: reply: %w", err)
	}
	return ReplyResult{
		URI: res.URI,
		URL: "https://bsky.app/profile/" + id.DID + "/post/" + rkey,
	}, nil
}
