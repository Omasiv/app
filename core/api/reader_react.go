package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/webxsid/pressroom/core/reader"
)

// Reactions (ADR 0044): like and comment on atproto posts from the Reader. RSS items have none.

// reactionTarget is the Bluesky post a reaction points at: its address and content hash, and the
// root of the thread it belongs to (the post itself when it is not a reply).
type reactionTarget struct {
	URI, CID         string
	RootURI, RootCID string
}

const reasonNotAtproto = "Likes and replies work on Bluesky and Standard.site posts."
const reasonNoBskyPost = "This post has no Bluesky post to like or reply to."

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
func (s *Service) reactionTarget(ctx context.Context, src reader.Source, item reader.Item) (reactionTarget, string, error) {
	switch src.Kind {
	case reader.KindBluesky:
		t, err := s.bskyPost(ctx, item.ID)
		return t, "", err
	case reader.KindStandard:
		did, collection, rkey := splitAtURI(item.ID)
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
