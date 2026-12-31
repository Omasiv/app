// Package reader follows feeds: subscriptions (OPML, kept in the library
// repository), a fetcher for RSS, Atom, JSON Feed and atproto sources, and a
// device store for items and read state (ADR 0042). Pure Go; the caller passes
// the HTTP client and the directory.
package reader

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

// ErrUnsupportedKind is a source this build does not know how to fetch.
var ErrUnsupportedKind = errors.New("reader: this build cannot fetch that kind of source yet")

// Kind is how a source is fetched.
type Kind string

const (
	KindFeed     Kind = "feed"          // RSS, Atom or JSON Feed over HTTP
	KindBluesky  Kind = "bluesky"       // an account's posts
	KindStandard Kind = "standard-site" // a Standard.site publication's documents
	// The posts of everyone that a signed-in account follows (ADR 0157).
	KindBlueskyFollowing   Kind = "bluesky-following"   // at://<did>
	KindFediverseFollowing Kind = "fediverse-following" // https://<server>/@<name>
)

// Supported reports whether this build fetches sources of this kind.
func (k Kind) Supported() bool {
	return k == KindFeed || k == KindBluesky || k == KindStandard || k.NeedsAccount()
}

// NeedsAccount reports whether a source of this kind is read with the user's own account. Its posts are only in its own list, it
// has no unread count, and only RefreshFollowing fetches it.
func (k Kind) NeedsAccount() bool { return k == KindBlueskyFollowing || k == KindFediverseFollowing }

// Source is one subscription.
type Source struct {
	ID    string `json:"id"`
	Kind  Kind   `json:"kind"`
	URL   string `json:"url"` // the feed URL, or the at:// / handle address of an atproto source
	Title string `json:"title"`
	// SiteURL is the page the feed belongs to; "" when unknown.
	SiteURL string `json:"siteURL,omitempty"`
	// Folder groups sources in the sidebar; "" = none.
	Folder string `json:"folder,omitempty"`
	Options
}

// Options are a subscription's own settings, kept in the OPML so every device shares them.
type Options struct {
	// Paused: refreshing everything skips it (a refresh that names it still fetches).
	Paused bool `json:"paused,omitempty"`
	// Every is the least time between fetches when refreshing everything; 0 = every refresh.
	Every time.Duration `json:"every,omitempty"`
	// Readable: open its posts as the page's readable copy (for feeds that send only a summary).
	Readable bool `json:"readable,omitempty"`
}

// Item is one post, as the device keeps it.
type Item struct {
	ID       string `json:"id"`
	SourceID string `json:"sourceID"`
	Title    string `json:"title"`
	URL      string `json:"url"`
	Author   string `json:"author,omitempty"`
	// BoostedBy is who passed the post on to the people who follow them; Published is then when they did.
	BoostedBy string    `json:"boostedBy,omitempty"`
	Published time.Time `json:"published"`
	// Summary is plain text; Content is Markdown. Either may be empty.
	Summary string `json:"summary,omitempty"`
	Content string `json:"content,omitempty"`
	// Comments is the post's discussion page when the post links elsewhere (Lobsters, Tildes,
	// Hacker News); "" = none. Tags are the post's categories.
	Comments string   `json:"comments,omitempty"`
	Tags     []string `json:"tags,omitempty"`
	// Votes and Replies are a link post's score and comment count when the feed says (Tildes); 0 = unknown.
	Votes   int `json:"votes,omitempty"`
	Replies int `json:"replies,omitempty"`
	// Image is the first picture in the post ("" = none): its thumbnail in a list.
	Image string `json:"image,omitempty"`
	// ImageShape is that picture's width by its height when the network says; 0 = unknown.
	ImageShape float64 `json:"imageShape,omitempty"`
	// Social is what the network said about the post when it was last read. Only a list of people the user follows has it
	// (ADR 0279).
	Social *Social `json:"social,omitempty"`
	// Ref names the post on its network, to ask for its replies: an at:// address on Bluesky, or the ID that the account's own
	// fediverse server has for it. "" for other posts, and for ones read before ADR 0254.
	Ref string `json:"ref,omitempty"`
	// Enclosure is the audio or video file a podcast or media feed attaches to the post.
	Enclosure *Enclosure `json:"enclosure,omitempty"`
}

// Social is a post's counts, and what an answer to it needs (ADR 0279).
type Social struct {
	Handle string `json:"handle,omitempty"`
	// Mention is how an answer names the writer, "" where the network needs none.
	Mention string `json:"mention,omitempty"`
	// Visibility is who sees the post on the fediverse, and so an answer to it. Warning is what its writer put before it.
	Visibility string `json:"visibility,omitempty"`
	Warning    string `json:"warning,omitempty"`
	// Like is the user's like, "" when there is none.
	Like    string `json:"like,omitempty"`
	Likes   int    `json:"likes,omitempty"`
	Replies int    `json:"replies,omitempty"`
	Boosts  int    `json:"boosts,omitempty"`
	Mine    bool   `json:"mine,omitempty"`
	// Closed: its writer does not take replies from this account.
	Closed bool `json:"closed,omitempty"`
}

// Enclosure is a post's attached audio or video file. Nothing is downloaded by the core: the app
// plays it from its address when asked.
type Enclosure struct {
	URL string `json:"url"`
	// Type is the media type, "audio/mpeg" or "video/mp4"; always audio/* or video/*.
	Type string `json:"type"`
	// Bytes is the file size when the feed says (0 = unknown).
	Bytes int64 `json:"bytes,omitempty"`
	// Seconds is the running time when the feed says (0 = unknown).
	Seconds int `json:"seconds,omitempty"`
	// Image is the episode's or show's cover art ("" = none).
	Image string `json:"image,omitempty"`
	// Chapters is the address of the episode's chapters file, from <podcast:chapters> ("" = none; ADR 0161).
	Chapters string `json:"chapters,omitempty"`
}

// SourceID is the id of a subscription: a hash of its kind and address, so every device agrees.
func SourceID(kind Kind, address string) string {
	return hash(string(kind) + "\x00" + normalize(address))
}

// itemID is stable for a feed's own id (GUID) or, failing that, the link.
func itemID(sourceID, guid, link, title string) string {
	key := guid
	if key == "" {
		key = link
	}
	if key == "" {
		key = title
	}
	return hash(sourceID + "\x00" + key)
}

func hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:8])
}

func normalize(s string) string { return strings.TrimRight(strings.TrimSpace(s), "/") }

// NewSource fills a source's id.
func NewSource(kind Kind, address, title string) Source {
	address = strings.TrimSpace(address)
	return Source{ID: SourceID(kind, address), Kind: kind, URL: address, Title: title}
}

var (
	// ErrNotAFeed: the body is not RSS, Atom or JSON Feed.
	ErrNotAFeed = errors.New("reader: not a feed")
	// ErrNoFeed: no feed was found at an address.
	ErrNoFeed = errors.New("reader: no feed found")
)
