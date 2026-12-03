package api

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/omasiv/app/core/gitsync"
	"github.com/omasiv/app/core/reader"
)

// The Reader (ADR 0042): subscriptions are an OPML file in the Reader repository; items and
// read state live on this device.

// FeedSource is one subscription with what this device knows about it.
type FeedSource struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"` // feed, bluesky or standard-site
	URL     string `json:"url"`
	Title   string `json:"title"`
	SiteURL string `json:"siteURL"`
	Folder  string `json:"folder"`
	// Unread counts the items not read yet.
	Unread    int       `json:"unread"`
	LastFetch time.Time `json:"lastFetch"`
	// Error is why the last fetch failed ("" = it worked); ErrorStatus is the HTTP status when there was one.
	Error       string `json:"error"`
	ErrorStatus int    `json:"errorStatus"`
	// LastPost is when its newest stored post was published; zero = none stored.
	LastPost time.Time   `json:"lastPost"`
	Options  FeedOptions `json:"options"`
}

// FeedCandidate is a feed that can be subscribed to.
type FeedCandidate struct {
	Kind  string `json:"kind"`
	URL   string `json:"url"`
	Title string `json:"title"`
}

// SubscribeInput names a feed to follow, as DiscoverFeeds returned it.
type SubscribeInput struct {
	Kind   string `json:"kind"`
	URL    string `json:"url"`
	Title  string `json:"title"`
	Folder string `json:"folder"`
	// Limit is how many of the feed's newest posts to keep when it is first followed;
	// 0 = 20. A number over what a source stores keeps everything it has.
	Limit int `json:"limit"`
}

// FeedItem is a post in the list: no body.
type FeedItem struct {
	ID          string    `json:"id"`
	SourceID    string    `json:"sourceID"`
	SourceTitle string    `json:"sourceTitle"`
	Title       string    `json:"title"`
	URL         string    `json:"url"`
	Author      string    `json:"author"`
	Published   time.Time `json:"published"`
	Summary     string    `json:"summary"`
	Read        bool      `json:"read"`
	// Words counts the post's words, for reading time.
	Words int `json:"words"`
	// Points is a Hacker News story's score; 0 = not one, or none given.
	Points int `json:"points"`
	// Enclosure is the audio or video file the post carries (a podcast episode); nil = none.
	Enclosure *FeedEnclosure `json:"enclosure"`
	// Image is the first picture in the post, for a thumbnail in lists; "" = none.
	Image string `json:"image"`
	// Comments is the discussion page of a post that links elsewhere; "" = none.
	Comments string `json:"comments"`
	// Tags are the post's categories.
	Tags []string `json:"tags"`
	// Votes and Replies are a link post's score and comment count when the feed says; 0 = unknown.
	Votes   int `json:"votes"`
	Replies int `json:"replies"`
}

// FeedEnclosure is a post's playable file. The app plays it from its address; nothing is saved.
type FeedEnclosure struct {
	URL string `json:"url"`
	// Type is "audio/mpeg", "video/mp4" and so on; always audio/* or video/*.
	Type string `json:"type"`
	// Bytes is the file size when the feed says it; 0 = unknown.
	Bytes int64 `json:"bytes"`
	// Seconds is the running time when the feed says it; 0 = unknown.
	Seconds int `json:"seconds"`
	// Image is the cover art; "" = none.
	Image string `json:"image"`
}

// FeedItemDetail is a post with its body as Markdown.
type FeedItemDetail struct {
	FeedItem
	Content string `json:"content"`
}

// FeedItemQuery picks the items to list: everything, one subscription, or one folder.
type FeedItemQuery struct {
	SourceID   string `json:"sourceID"`
	Folder     string `json:"folder"`
	UnreadOnly bool   `json:"unreadOnly"`
	// Limit caps the list (newest first); 0 = 200.
	Limit int `json:"limit"`
}

// FeedRefresh is what refreshing one subscription did.
type FeedRefresh struct {
	SourceID string `json:"sourceID"`
	Added    int    `json:"added"`
	Error    string `json:"error"`
}

// ErrNoFeedFound: nothing to follow at that address.
var ErrNoFeedFound = errors.New("no feed found at that address")

func (s *Service) feedStore() *reader.Store { return reader.NewStore(s.readerDir()) }

func (s *Service) fetcher() *reader.Fetcher {
	return &reader.Fetcher{Client: s.httpc, AppView: s.appViewBase, Resolver: identityResolver{s}}
}

// identityResolver looks up atproto handles for the fetcher.
type identityResolver struct{ s *Service }

func (r identityResolver) Resolve(ctx context.Context, handleOrDID string) (string, string, error) {
	if strings.HasPrefix(handleOrDID, "did:") {
		id, err := r.s.atprotoClient().ResolveDID(ctx, handleOrDID)
		if err != nil {
			return "", "", err
		}
		return id.DID, id.PDS, nil
	}
	id, err := r.s.atprotoClient().ResolveIdentity(ctx, handleOrDID)
	if err != nil {
		return "", "", err
	}
	return id.DID, id.PDS, nil
}

// subscriptions reads the OPML at the repository's current revision; none set up or no file = no subscriptions.
func (s *Service) subscriptions() ([]reader.Source, error) {
	var out []reader.Source
	err := s.slotWith(s.readerSlot(), func(lib *library) error {
		rev, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		b, err := lib.repo.ReadFile(rev, SubscriptionsPath)
		if errors.Is(err, gitsync.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		out, err = reader.ReadOPML(bytes.NewReader(b))
		return err
	})
	if errors.Is(err, ErrNoReaderRepo) {
		return nil, nil
	}
	return out, err
}

// editSubscriptions changes the subscription list and commits it. It sets the Reader repository up
// on this device first if there is none (no setup step before following a feed). fn returns the
// new list and a commit message; nil sources with no message means nothing changed.
func (s *Service) editSubscriptions(
	ctx context.Context,
	fn func(cur []reader.Source) ([]reader.Source, string, error),
) error {
	if st, _ := s.GetReaderRepo(); !st.Set {
		if _, err := s.CreateReaderRepo(); err != nil {
			return err
		}
	}
	sl := s.readerSlot()
	return s.slotWith(sl, func(lib *library) error {
		if err := s.slotFetch(ctx, sl, lib); err != nil {
			return err
		}
		rev, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		var cur []reader.Source
		if b, err := lib.repo.ReadFile(rev, SubscriptionsPath); err == nil {
			if cur, err = reader.ReadOPML(bytes.NewReader(b)); err != nil {
				return err
			}
		} else if !errors.Is(err, gitsync.ErrNotFound) {
			return err
		}
		next, msg, err := fn(cur)
		if err != nil || msg == "" {
			return err
		}
		var buf bytes.Buffer
		if err := reader.WriteOPML(&buf, "Subscriptions", next); err != nil {
			return err
		}
		if _, err := lib.repo.CommitToMain(ctx, gitsync.Change{
			Base: rev, Files: map[string][]byte{SubscriptionsPath: buf.Bytes()}, Message: msg, Author: s.slotAuthor(lib),
		}); err != nil {
			return fmt.Errorf("api: save subscriptions: %w", authErr(err))
		}
		return nil
	})
}

func feedSource(
	src reader.Source,
	st reader.SourceState,
	unread int,
	lastPost time.Time,
) FeedSource {
	return FeedSource{
		ID: src.ID, Kind: string(src.Kind), URL: src.URL, Title: firstText2(src.Title, src.URL), SiteURL: src.SiteURL, Folder: src.Folder,
		Unread: unread, LastFetch: st.LastFetch, Error: st.LastError, ErrorStatus: st.ErrorStatus, LastPost: lastPost,
		Options: FeedOptions{
			Paused:       src.Paused,
			Readable:     src.Readable,
			EveryMinutes: int(src.Every / time.Minute),
		},
	}
}

func firstText2(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

// ListFeedSources returns the subscriptions with their unread counts and last fetch errors.
func (s *Service) ListFeedSources() ([]FeedSource, error) {
	srcs, err := s.subscriptions()
	if err != nil {
		return nil, err
	}
	st := s.feedStore()
	m, err := s.muter()
	if err != nil {
		return nil, err
	}
	out := make([]FeedSource, 0, len(srcs))
	for _, src := range srcs {
		state, err := st.State(src.ID)
		if err != nil {
			return nil, err
		}
		items, err := st.Items(src.ID)
		if err != nil {
			return nil, err
		}
		rd, err := st.Read(src.ID)
		if err != nil {
			return nil, err
		}
		n := 0
		var last time.Time
		for _, it := range items {
			if it.Published.After(last) {
				last = it.Published
			}
			if !rd.IsRead(it) && !m.muted(it) {
				n++
			}
		}
		out = append(out, feedSource(src, state, n, last))
	}
	return out, nil
}

// DiscoverFeeds finds what can be followed at an address: a feed, a page's feeds, a Bluesky handle
// ("@x.bsky.social") or a Standard.site publication. Nothing is subscribed.
func (s *Service) DiscoverFeeds(ctx context.Context, input string) ([]FeedCandidate, error) {
	cs, err := s.fetcher().Discover(ctx, input)
	if errors.Is(err, reader.ErrNoFeed) {
		return nil, ErrNoFeedFound
	}
	if err != nil {
		return nil, fmt.Errorf("api: find feeds: %w", authErr(err))
	}
	out := make([]FeedCandidate, len(cs))
	for i, c := range cs {
		out[i] = FeedCandidate{Kind: string(c.Kind), URL: c.URL, Title: c.Title}
	}
	return out, nil
}

// Subscribe follows a feed: it is fetched first (an address that is not a feed is refused and
// nothing is saved), its items stored, and the subscription added to the OPML. Following it
// again updates its title and folder.
func (s *Service) Subscribe(ctx context.Context, in SubscribeInput) (FeedSource, error) {
	kind := reader.Kind(in.Kind)
	if kind != reader.KindFeed && kind != reader.KindBluesky && kind != reader.KindStandard {
		return FeedSource{}, fmt.Errorf("api: subscribe: unknown kind %q", in.Kind)
	}
	if strings.TrimSpace(in.URL) == "" {
		return FeedSource{}, errors.New("api: subscribe: an address is required")
	}
	src := reader.NewSource(kind, in.URL, strings.TrimSpace(in.Title))
	src.Folder = strings.TrimSpace(in.Folder)
	res, err := s.fetcher().Fetch(ctx, src, reader.Validators{})
	if err != nil {
		return FeedSource{}, fmt.Errorf("api: subscribe: %w", authErr(err))
	}
	// The feed's own name wins over the hint it was found under: a page's feed link is often just
	// labelled "RSS 2.0" or "Atom feed".
	if t := strings.TrimSpace(res.Title); t != "" {
		src.Title = t
	}
	src.SiteURL = res.SiteURL
	if err := s.editSubscriptions(ctx, func(cur []reader.Source) ([]reader.Source, string, error) {
		for i := range cur {
			if cur[i].ID == src.ID {
				cur[i].Title, cur[i].Folder = src.Title, src.Folder
				return cur, "Update " + src.Title, nil
			}
		}
		return append(cur, src), "Follow " + src.Title, nil
	}); err != nil {
		return FeedSource{}, err
	}
	st := s.feedStore()
	items := res.Items
	prev, _ := st.State(src.ID)
	if prev.LastFetch.IsZero() {
		items = reader.Newest(items, in.Limit)
		for _, item := range items {
			if prev.FirstFetchCutoff.IsZero() || item.Published.Before(prev.FirstFetchCutoff) {
				prev.FirstFetchCutoff = item.Published
			}
		}
	} else if !prev.FirstFetchCutoff.IsZero() {
		kept := items[:0]
		for _, item := range items {
			if !item.Published.Before(prev.FirstFetchCutoff) {
				kept = append(kept, item)
			}
		}
		items = kept
	}
	if _, err := st.Merge(src.ID, items); err != nil {
		return FeedSource{}, err
	}
	prev.Validators, prev.LastFetch, prev.LastError, prev.ErrorStatus = res.Validators, s.now(), "", 0
	if err := st.SetState(src.ID, prev); err != nil {
		return FeedSource{}, err
	}
	n, _ := st.Unread(src.ID)
	var last time.Time
	for _, it := range items {
		if it.Published.After(last) {
			last = it.Published
		}
	}
	return feedSource(src, reader.SourceState{LastFetch: s.now()}, n, last), nil
}

// Unsubscribe stops following a feed and forgets its items and read marks on this device.
func (s *Service) Unsubscribe(ctx context.Context, sourceID string) error {
	found := false
	if err := s.editSubscriptions(ctx, func(cur []reader.Source) ([]reader.Source, string, error) {
		next := cur[:0:0]
		title := ""
		for _, c := range cur {
			if c.ID == sourceID {
				found, title = true, c.Title
				continue
			}
			next = append(next, c)
		}
		if !found {
			return nil, "", nil
		}
		return next, "Unfollow " + title, nil
	}); err != nil {
		return err
	}
	if !found {
		return ErrNotFound
	}
	return s.feedStore().Forget(sourceID)
}

// UpdateSubscription renames a subscription and moves it to a folder ("" = none).
func (s *Service) UpdateSubscription(ctx context.Context, sourceID, title, folder string) error {
	found := false
	if err := s.editSubscriptions(ctx, func(cur []reader.Source) ([]reader.Source, string, error) {
		for i := range cur {
			if cur[i].ID != sourceID {
				continue
			}
			found = true
			t, f := strings.TrimSpace(title), strings.TrimSpace(folder)
			if t == "" {
				t = cur[i].Title
			}
			if cur[i].Title == t && cur[i].Folder == f {
				return nil, "", nil
			}
			cur[i].Title, cur[i].Folder = t, f
			return cur, "Update " + t, nil
		}
		return nil, "", nil
	}); err != nil {
		return err
	}
	if !found {
		return ErrNotFound
	}
	return nil
}

// ExportSubscriptions returns the subscriptions as OPML, for any other feed reader.
func (s *Service) ExportSubscriptions() (string, error) {
	srcs, err := s.subscriptions()
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := reader.WriteOPML(&buf, "Subscriptions", srcs); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// ImportSubscriptions adds the feeds of an OPML file that are not followed yet, without fetching
// them (RefreshFeeds does). It returns how many were added.
func (s *Service) ImportSubscriptions(ctx context.Context, opml string) (int, error) {
	in, err := reader.ReadOPML(strings.NewReader(opml))
	if err != nil {
		return 0, fmt.Errorf("api: import subscriptions: %w", err)
	}
	added := 0
	err = s.editSubscriptions(ctx, func(cur []reader.Source) ([]reader.Source, string, error) {
		have := map[string]bool{}
		for _, c := range cur {
			have[c.ID] = true
		}
		for _, x := range in {
			if !have[x.ID] {
				have[x.ID] = true
				cur = append(cur, x)
				added++
			}
		}
		if added == 0 {
			return nil, "", nil
		}
		return cur, fmt.Sprintf("Import %d subscriptions", added), nil
	})
	return added, err
}

// RefreshFeeds fetches subscriptions (none named = all). One failing feed never stops the others;
// each result says what was added or why it failed, and the error is also kept for ListFeedSources.
func (s *Service) RefreshFeeds(ctx context.Context, sourceIDs []string) ([]FeedRefresh, error) {
	s.markFeedsChecked() // the feed watcher does not ask again straight after this
	srcs, err := s.subscriptions()
	if err != nil {
		return nil, err
	}
	if len(sourceIDs) > 0 {
		want := map[string]bool{}
		for _, id := range sourceIDs {
			want[id] = true
		}
		kept := srcs[:0:0]
		for _, x := range srcs {
			if want[x.ID] {
				kept = append(kept, x)
			}
		}
		srcs = kept
	} else {
		st, now, kept := s.feedStore(), s.now(), srcs[:0:0]
		for _, x := range srcs {
			state, err := st.State(x.ID)
			if err != nil {
				return nil, err
			}
			if due(x, state, now) {
				kept = append(kept, x)
			}
		}
		srcs = kept
	}
	outcomes := reader.Refresh(ctx, s.feedStore(), s.fetcher(), srcs, 4, s.now())
	out := make([]FeedRefresh, len(outcomes))
	for i, o := range outcomes {
		out[i] = FeedRefresh{SourceID: o.Source.ID, Added: o.Added}
		if o.Err != nil {
			out[i].Error = o.Err.Error()
		}
	}
	return out, nil
}

// ListFeedItems returns items newest first.
func (s *Service) ListFeedItems(q FeedItemQuery) ([]FeedItem, error) {
	srcs, err := s.subscriptions()
	if err != nil {
		return nil, err
	}
	st := s.feedStore()
	m, err := s.muter()
	if err != nil {
		return nil, err
	}
	var out []FeedItem
	for _, src := range srcs {
		if q.SourceID != "" && src.ID != q.SourceID || q.Folder != "" && src.Folder != q.Folder {
			continue
		}
		items, err := st.Items(src.ID)
		if err != nil {
			return nil, err
		}
		rd, err := st.Read(src.ID)
		if err != nil {
			return nil, err
		}
		for _, it := range items {
			read := rd.IsRead(it)
			if q.UnreadOnly && read || m.muted(it) {
				continue
			}
			out = append(out, feedItem(src, it, read))
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Published.After(out[j].Published) })
	limit := q.Limit
	if limit <= 0 {
		limit = 200
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func feedItem(src reader.Source, it reader.Item, read bool) FeedItem {
	out := FeedItem{
		ID: it.ID, SourceID: it.SourceID, SourceTitle: firstText2(src.Title, src.URL), Title: it.Title, URL: it.URL,
		Author: it.Author, Published: it.Published, Summary: it.Summary, Read: read, Words: words(it),
		Image: it.Image, Comments: it.Comments, Tags: it.Tags, Votes: it.Votes, Replies: it.Replies,
	}
	if p, ok := hnPoints(it); ok {
		out.Points = p
	}
	if e := it.Enclosure; e != nil {
		out.Enclosure = &FeedEnclosure{
			URL:     e.URL,
			Type:    e.Type,
			Bytes:   e.Bytes,
			Seconds: e.Seconds,
			Image:   e.Image,
		}
	}
	return out
}

func (s *Service) findFeedItem(sourceID, itemID string) (reader.Source, reader.Item, bool, error) {
	srcs, err := s.subscriptions()
	if err != nil {
		return reader.Source{}, reader.Item{}, false, err
	}
	st := s.feedStore()
	for _, src := range srcs {
		if src.ID != sourceID {
			continue
		}
		items, err := st.Items(src.ID)
		if err != nil {
			return reader.Source{}, reader.Item{}, false, err
		}
		rd, err := st.Read(src.ID)
		if err != nil {
			return reader.Source{}, reader.Item{}, false, err
		}
		for _, it := range items {
			if it.ID == itemID {
				return src, it, rd.IsRead(it), nil
			}
		}
	}
	return reader.Source{}, reader.Item{}, false, ErrNotFound
}

// GetFeedItem returns one post with its body. It does not mark it read.
func (s *Service) GetFeedItem(sourceID, itemID string) (FeedItemDetail, error) {
	src, it, read, err := s.findFeedItem(sourceID, itemID)
	if err != nil {
		return FeedItemDetail{}, err
	}
	return FeedItemDetail{FeedItem: feedItem(src, it, read), Content: it.Content}, nil
}

// MarkFeedItem marks one post read or unread.
func (s *Service) MarkFeedItem(sourceID, itemID string, read bool) error {
	_, it, _, err := s.findFeedItem(sourceID, itemID)
	if err != nil {
		return err
	}
	if read {
		return s.feedStore().MarkRead(it)
	}
	return s.feedStore().MarkUnread(it)
}

// FeedItemRef names one post.
type FeedItemRef struct {
	SourceID string `json:"sourceID"`
	ItemID   string `json:"itemID"`
}

// MarkFeedItems marks several posts read or unread at once (one write per feed). A post that is
// no longer stored is skipped.
func (s *Service) MarkFeedItems(refs []FeedItemRef, read bool) error {
	var items []reader.Item
	for _, r := range refs {
		_, it, _, err := s.findFeedItem(r.SourceID, r.ItemID)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		items = append(items, it)
	}
	return s.feedStore().MarkItems(items, read)
}

// MarkFeedsRead marks everything read in one subscription, one folder, or (both empty) everywhere.
func (s *Service) MarkFeedsRead(sourceID, folder string) error {
	srcs, err := s.subscriptions()
	if err != nil {
		return err
	}
	for _, src := range srcs {
		if sourceID != "" && src.ID != sourceID || folder != "" && src.Folder != folder {
			continue
		}
		if err := s.feedStore().MarkAllRead(src.ID, s.now()); err != nil {
			return err
		}
	}
	return nil
}
