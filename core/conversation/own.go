package conversation

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"sync"

	"github.com/Omasiv/app/core/fediverse"
)

// A network counts the replies of a post but not whose they are. These say how many of the newest are the account's own, so that
// nobody is told of their own reply (ADR 0259).

// BlueskyOwn asks public, without a sign-in, how many of the fresh newest replies to the post id are by the account did.
func BlueskyOwn(
	ctx context.Context, public func(ctx context.Context, method string, q url.Values, out any) error, did, id string, fresh int,
) (int, error) {
	b := &Bluesky{Public: public}
	t, _, _, err := b.thread(ctx, id, 1)
	if err != nil {
		return 0, err
	}
	var replies []Post
	for _, r := range t.Replies {
		if r.Type != "app.bsky.feed.defs#threadViewPost" {
			continue
		}
		p, err := b.post(r.Raw, false)
		if err != nil {
			return 0, err
		}
		var by bskyPost
		if err := json.Unmarshal(r.Raw, &by); err != nil {
			return 0, fmt.Errorf("conversation: a Bluesky post can't be read: %w", err)
		}
		p.Mine = by.Author.DID == did
		replies = append(replies, p)
	}
	return own(replies, fresh), nil
}

// Own is how many of the fresh newest replies to the post id are the account's.
func (f *Fediverse) Own(ctx context.Context, id string, fresh int) (int, error) {
	if f.Provider == nil {
		return 0, ErrSignedOut
	}
	if id == "" {
		return 0, fmt.Errorf("%w: no post named", ErrInvalid)
	}
	var (
		answers struct {
			Descendants []json.RawMessage `json:"descendants"`
		}
		me               fediverse.Account
		answerErr, meErr error
		wait             sync.WaitGroup
	)
	wait.Go(func() { answerErr = f.Provider.Context(ctx, id, &answers) })
	wait.Go(func() { me, meErr = f.Provider.Verify(ctx) })
	wait.Wait()
	for _, err := range []error{answerErr, meErr} {
		if err != nil {
			return 0, fediError(err)
		}
	}
	var replies []Post
	for _, raw := range answers.Descendants {
		n, p, err := fediNode(raw, me.ID)
		if err != nil {
			return 0, err
		}
		if p.ReplyTo == id {
			replies = append(replies, n.post)
		}
	}
	return own(replies, fresh), nil
}

func own(replies []Post, fresh int) int {
	slices.SortStableFunc(replies, func(a, b Post) int { return b.At.Compare(a.At) })
	n := 0
	for _, p := range replies[:max(0, min(fresh, len(replies)))] {
		if p.Mine {
			n++
		}
	}
	return n
}
