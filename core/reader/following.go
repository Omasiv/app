package reader

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// followingPages is the most pages that one refresh asks for. A refresh stops earlier at what the last one read.
const followingPages = 3

// Ask makes one request with the user's account and reads the JSON answer into out. The caller has the account (ADR 0157).
type Ask func(ctx context.Context, q url.Values, out any) error

// fediverseServer is the server of a KindFediverseFollowing address; "" when it is not one.
func fediverseServer(address string) string {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || !strings.HasPrefix(u.Path, "/@") || len(u.Path) < 3 {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

// IsFollowingOf says whether s is the source of an account: a DID, or the https origin of a fediverse server.
func IsFollowingOf(s Source, account string) bool {
	if account == "" {
		return false
	}
	if s.Kind == KindBlueskyFollowing {
		actor, _ := atAddress(s.URL)
		return actor == account
	}
	return s.Kind == KindFediverseFollowing && fediverseServer(s.URL) == strings.TrimRight(account, "/")
}

// RefreshFollowing fetches a source that needs an account, as Refresh does the others. ask is app.bsky.feed.getTimeline, or a
// Mastodon server's home timeline.
func RefreshFollowing(ctx context.Context, st *Store, f *Fetcher, s Source, ask Ask, now time.Time) Outcome {
	return refreshOne(ctx, st, f, s, now, maxItems, func(_ Validators, last time.Time) (Result, error) {
		ctx, cancel := context.WithTimeout(ctx, followingPages*fetchTimeout)
		defer cancel()
		var res Result
		var page func(context.Context, Ask, string) (timelinePage, error)
		switch s.Kind {
		case KindBlueskyFollowing:
			page, res.SiteURL = blueskyPage, "https://bsky.app"
		case KindFediverseFollowing:
			page, res.SiteURL = fediversePage, fediverseServer(s.URL)
		default:
			return Result{}, fmt.Errorf("%w: %s", ErrUnsupportedKind, s.Kind)
		}
		seen := map[string]bool{}
		from := ""
		for range followingPages {
			got, err := page(ctx, ask, from)
			if err != nil {
				return Result{}, err
			}
			for _, it := range got.items {
				// Newest first, so a post that was boosted again is where it came last.
				if it.Social != nil && isOwn(s, it) {
					it.Social.Mine, it.Social.Mention = true, ""
				}
				it.SourceID, it.ID = s.ID, itemID(s.ID, it.ID, it.URL, it.Title)
				if !seen[it.ID] {
					seen[it.ID] = true
					res.Items = append(res.Items, it)
				}
			}
			if got.next == "" || got.next == from || got.oldest.Before(last) {
				break
			}
			from = got.next
		}
		return res, nil
	})
}

// isOwn says whether a post is by the account whose timeline s is.
func isOwn(s Source, it Item) bool {
	if s.Kind == KindBlueskyFollowing {
		did, _ := atAddress(s.URL)
		return did != "" && strings.HasPrefix(it.Ref, "at://"+did+"/")
	}
	// A server names its own accounts without itself.
	return strings.EqualFold("@"+it.Social.Handle, s.URL[strings.LastIndex(s.URL, "/")+1:])
}

// timelinePage is one answer: its posts without replies, the time of its oldest entry, and where the next page starts.
type timelinePage struct {
	items  []Item
	oldest time.Time
	next   string
}

func blueskyPage(ctx context.Context, ask Ask, from string) (timelinePage, error) {
	q := url.Values{"limit": {"100"}}
	if from != "" {
		q.Set("cursor", from)
	}
	var got struct {
		Cursor string `json:"cursor"`
		Feed   []struct {
			Post   bskyPost        `json:"post"`
			Reply  json.RawMessage `json:"reply"`
			Reason struct {
				Type      string     `json:"$type"`
				By        bskyAuthor `json:"by"`
				IndexedAt string     `json:"indexedAt"`
			} `json:"reason"`
		} `json:"feed"`
	}
	if err := ask(ctx, q, &got); err != nil {
		return timelinePage{}, err
	}
	out := timelinePage{next: got.Cursor}
	for _, e := range got.Feed {
		it := bskyItem(e.Post, true)
		it.Social = &Social{
			Handle: e.Post.Author.Handle, Like: e.Post.Viewer.Like, Closed: e.Post.Viewer.ReplyDisabled,
			Likes: e.Post.Likes, Replies: e.Post.Replies, Boosts: e.Post.Reposts,
		}
		// The writer's clock can be wrong, and the service's is not.
		if seen := parseTime(e.Post.IndexedAt); !seen.IsZero() && seen.Before(it.Published) {
			it.Published = seen
		}
		isRepost := e.Reason.Type == "app.bsky.feed.defs#reasonRepost"
		if isRepost {
			it.BoostedBy, it.Published = e.Reason.By.name(), parseTime(firstNonEmpty(e.Reason.IndexedAt, e.Post.IndexedAt))
		}
		out.oldest = it.Published
		if isRepost || len(e.Reply) == 0 || string(e.Reply) == "null" {
			out.items = append(out.items, it)
		}
	}
	return out, nil
}

type fediverseAuthor struct {
	Acct        string `json:"acct"`
	DisplayName string `json:"display_name"`
}

func (a fediverseAuthor) name() string {
	return firstNonEmpty(strings.TrimSpace(a.DisplayName), a.Acct)
}

type fediversePost struct {
	ID        string          `json:"id"`
	URI       string          `json:"uri"`
	URL       string          `json:"url"`
	CreatedAt string          `json:"created_at"`
	Account   fediverseAuthor `json:"account"`
	Content   string          `json:"content"`
	// Warning is what the writer put in front of the post.
	Warning   string         `json:"spoiler_text"`
	Sensitive bool           `json:"sensitive"`
	ReplyTo   *string        `json:"in_reply_to_id"`
	Boosted   *fediversePost `json:"reblog"`
	// Visibility is who sees the post; "direct" is only those it names.
	Visibility string `json:"visibility"`
	Replies    int    `json:"replies_count"`
	Likes      int    `json:"favourites_count"`
	Boosts     int    `json:"reblogs_count"`
	// Liked is the signed-in account's own like.
	Liked bool `json:"favourited"`
	Media []struct {
		Type    string `json:"type"`
		URL     string `json:"url"`
		Remote  string `json:"remote_url"`
		Preview string `json:"preview_url"`
		About   string `json:"description"`
		Meta    struct {
			Original proportions `json:"original"`
		} `json:"meta"`
	} `json:"media_attachments"`
	Card *struct {
		URL   string `json:"url"`
		Title string `json:"title"`
		About string `json:"description"`
		Image string `json:"image"`
	} `json:"card"`
	Poll *struct {
		Options []struct {
			Title string `json:"title"`
		} `json:"options"`
	} `json:"poll"`
}

func fediversePage(ctx context.Context, ask Ask, from string) (timelinePage, error) {
	q := url.Values{"limit": {"40"}}
	if from != "" {
		q.Set("max_id", from)
	}
	var got []fediversePost
	if err := ask(ctx, q, &got); err != nil {
		return timelinePage{}, err
	}
	var out timelinePage
	for _, p := range got {
		out.next, out.oldest = p.ID, parseTime(p.CreatedAt)
		switch {
		case p.Boosted != nil:
			it := followedItem(*p.Boosted)
			it.BoostedBy, it.Published = p.Account.name(), out.oldest
			out.items = append(out.items, it)
		case p.ReplyTo == nil:
			out.items = append(out.items, followedItem(p))
		}
	}
	return out, nil
}

// followedItem is a post with what the network says about it.
func followedItem(p fediversePost) Item {
	it := fediverseItem(p)
	it.Social = &Social{
		Handle: p.Account.Acct, Mention: "@" + p.Account.Acct, Visibility: p.Visibility, Warning: strings.TrimSpace(p.Warning),
		Likes: p.Likes, Replies: p.Replies, Boosts: p.Boosts,
	}
	if p.Liked {
		it.Social.Like = p.ID
	}
	return it
}

func fediverseItem(p fediversePost) Item {
	address := webAddress(firstNonEmpty(p.URL, p.URI))
	it := Item{ID: p.URI, Ref: p.ID, URL: address, Author: p.Account.name(), Published: parseTime(p.CreatedAt)}
	fillBody(&it, p.Content, true, address, "")
	var media []string
	about := ""
	for _, m := range p.Media {
		full := webAddress(firstNonEmpty(m.URL, m.Remote))
		kind := map[string]string{"image": "Picture", "video": "Video", "gifv": "Video", "audio": "Sound"}[m.Type]
		about = firstNonEmpty(about, m.About, kind, "Attachment")
		switch {
		case m.Type == "image":
			media = append(media, picture(m.About, firstNonEmpty(full, m.Preview)))
		case full != "":
			link := "[" + escapeMD(firstNonEmpty(kind, "Attachment")) + ": open](" + full + ")"
			if thumb := picture(firstNonEmpty(m.About, kind), m.Preview); thumb != "" && m.Type != "audio" {
				link = "[" + thumb + "](" + full + ")\n\n" + link
			}
			media = append(media, link)
		}
		if m.Type != "audio" && it.Image == "" {
			it.Image, it.ImageShape = webAddress(m.Preview), m.Meta.Original.shape()
		}
	}
	if p.Poll != nil {
		for _, o := range p.Poll.Options {
			media = append(media, "- "+escapeMD(strings.ReplaceAll(o.Title, "\n", " ")))
		}
		media = append(media, "[Vote on its page]("+address+")")
		about = firstNonEmpty(about, "Poll")
	}
	// The card is of a link in the text, and a post with media does not show one.
	if c := p.Card; c != nil && len(p.Media) == 0 && webAddress(c.URL) != "" {
		title := firstNonEmpty(shorten(c.Title, 200), c.URL)
		media = append(media, "**["+escapeMD(title)+"]("+webAddress(c.URL)+")**", escapeLines(escapeMD(strings.TrimSpace(c.About))))
		it.Image, about = webAddress(c.Image), firstNonEmpty(about, title)
	}
	it.Summary = firstNonEmpty(it.Summary, about)
	warning := ""
	if w := strings.TrimSpace(p.Warning); w != "" {
		// The list has only the warning. Opening the post is asking for the rest.
		it.Summary = "Content warning: " + shorten(w, 240)
		warning = "**Content warning: " + escapeMD(strings.ReplaceAll(w, "\n", " ")) + "**"
	}
	if p.Sensitive || warning != "" {
		it.Image, it.ImageShape = "", 0
	}
	it.Content = paragraphs(append([]string{warning, it.Content}, media...))
	return it
}
