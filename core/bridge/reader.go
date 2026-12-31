package bridge

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/Omasiv/app/core/clip"
	"github.com/Omasiv/app/core/reader"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/subscriptions"
	"github.com/Omasiv/app/core/wire"
)

// Tests point these at local servers.
var (
	readerAppView  = reader.DefaultAppView
	readerResolver = func() reader.Resolver { return newATProto() }
)

func readerFetcher(icons bool) *reader.Fetcher {
	return &reader.Fetcher{Icons: icons, AppView: readerAppView, Resolver: readerResolver()}
}

// readerSourceWire is a subscription with its device state: the unread count and the last fetch.
func readerSourceWire(s reader.Source, st *reader.Store, unread int) (wire.ReaderSource, error) {
	state, err := st.State(s.ID)
	if err != nil {
		return wire.ReaderSource{}, err
	}
	out := wire.ReaderSource{
		ID: s.ID, Kind: string(s.Kind), URL: s.URL, Title: s.Title, SiteURL: cmp.Or(s.SiteURL, state.Site), Folder: s.Folder,
		Paused: s.Paused, Readable: s.Readable, EveryMinutes: int(s.Every / time.Minute), Supported: s.Kind.Supported(),
		Unread: unread, LastError: state.LastError, ErrorStatus: state.ErrorStatus, MovedTo: state.MovedTo, Icon: state.Icon,
	}
	if !state.LastFetch.IsZero() {
		out.LastFetch = state.LastFetch.UTC().Format(time.RFC3339)
	}
	return out, nil
}

// ReaderSources lists the subscriptions in the Reader repository under dataDir, with their unread counts and last fetches
// from this device's Reader data. "notFound" when there is no Reader repository.
func ReaderSources(dataDir string) *Reply {
	r, err := subscriptions.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	sources, err := subscriptions.Load(context.Background(), r)
	if err != nil {
		return failureReply(err)
	}
	st := reader.NewStore(dataDir)
	unread, err := reader.UnreadCounts(st, sources)
	if err != nil {
		return failureReply(err)
	}
	out := []wire.ReaderSource{}
	for _, s := range sources {
		row, err := readerSourceWire(s, st, unread[s.ID])
		if err != nil {
			return failureReply(err)
		}
		out = append(out, row)
	}
	return &Reply{Value: encode(out)}
}

// ReaderAddFeed subscribes to a feed. A duplicate is "alreadyExists"; an address that is not http or https is "invalid".
func ReaderAddFeed(dataDir, address, title, folder string) *Reply {
	return readerAdd(dataDir, reader.KindFeed, address, title, folder)
}

// readerAdd subscribes to a source in the Reader repository and returns it with its device state.
func readerAdd(dataDir string, kind reader.Kind, address, title, folder string) *Reply {
	r, err := subscriptions.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	var added reader.Source
	err = subscriptions.Change(context.Background(), r, "Subscribe to "+address, time.Now(), func(cur []reader.Source) ([]reader.Source, error) {
		next, s, err := reader.Subscribe(cur, kind, address, title, folder)
		added = s
		return next, err
	})
	if err != nil {
		return failureReply(err)
	}
	st := reader.NewStore(dataDir)
	unread, err := st.Unread(added.ID)
	if err != nil {
		return failureReply(err)
	}
	row, err := readerSourceWire(added, st, unread)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(row)}
}

// ReaderRemoveSources unsubscribes from the sources in idsJSON, a JSON array of ids, as one commit, and forgets their items on
// this device. An id that is not there is ignored.
func ReaderRemoveSources(dataDir, idsJSON string) *Reply {
	var ids []string
	if err := json.Unmarshal([]byte(idsJSON), &ids); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	r, err := subscriptions.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	err = subscriptions.Change(context.Background(), r, "Unsubscribe", time.Now(), func(cur []reader.Source) ([]reader.Source, error) {
		return reader.Unsubscribe(cur, ids...), nil
	})
	if err != nil {
		return failureReply(err)
	}
	st := reader.NewStore(dataDir)
	for _, id := range ids {
		if err := st.Forget(id); err != nil {
			return failureReply(err)
		}
	}
	return &Reply{}
}

// ReaderFollowMoves gives the sources in idsJSON, a JSON array of ids, the address that their sites moved them to, as one commit. The
// posts and read marks stay. A source whose new address can't be read stays as it is, and the reply has its id.
func ReaderFollowMoves(dataDir, idsJSON string) *Reply {
	var ids []string
	if err := json.Unmarshal([]byte(idsJSON), &ids); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	r, err := subscriptions.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	ctx := context.Background()
	sources, err := subscriptions.Load(ctx, r)
	if err != nil {
		return failureReply(err)
	}
	st := reader.NewStore(dataDir)
	out := wire.ReaderMoves{Failed: []string{}}
	var moves []reader.Move
	for _, s := range sources {
		if !slices.Contains(ids, s.ID) {
			continue
		}
		m, err := reader.PrepareMove(ctx, st, readerFetcher(false), s, sources)
		if err != nil {
			out.Failed = append(out.Failed, s.ID)
			continue
		}
		moves = append(moves, m)
	}
	err = subscriptions.Change(ctx, r, "Follow feeds to their new addresses", time.Now(), func(cur []reader.Source) ([]reader.Source, error) {
		return reader.ApplyMoves(cur, moves), nil
	})
	if err != nil {
		return failureReply(err)
	}
	for _, m := range moves {
		if m.From.ID != m.To.ID {
			if err := st.Forget(m.From.ID); err != nil {
				return failureReply(err)
			}
		}
	}
	return &Reply{Value: encode(out)}
}

// ReaderRefresh fetches sources and returns what each did. idsJSON is a JSON array of source ids, which are always
// fetched; "" or "[]" means refreshing everything, which fetches only the sources that are due. A source that fails keeps its items and records its error; one failure never fails
// the refresh. Sources this build does not fetch come back with an error. Those that need an account are left to ReaderRefreshFollowing.
func ReaderRefresh(dataDir, idsJSON string) *Reply {
	r, err := subscriptions.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	sources, err := subscriptions.Load(context.Background(), r)
	if err != nil {
		return failureReply(err)
	}
	var ids []string
	if idsJSON != "" {
		if err := json.Unmarshal([]byte(idsJSON), &ids); err != nil {
			return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
		}
	}
	st := reader.NewStore(dataDir)
	now := time.Now()
	var chosen []reader.Source
	if len(ids) == 0 {
		// Refreshing everything fetches only the sources that are due (ADR 0068).
		if chosen, err = reader.DueSources(sources, st, now); err != nil {
			return failureReply(err)
		}
	} else {
		for _, s := range sources {
			if containsString(ids, s.ID) && !s.Kind.NeedsAccount() {
				chosen = append(chosen, s)
			}
		}
	}
	outcomes, err := reader.RefreshSources(context.Background(), st, readerFetcher(true), chosen, now)
	if err != nil {
		return failureReply(err)
	}
	out := []wire.ReaderOutcome{}
	for _, o := range outcomes {
		out = append(out, readerOutcomeWire(o))
	}
	return &Reply{Value: encode(out)}
}

func readerOutcomeWire(o reader.Outcome) wire.ReaderOutcome {
	row := wire.ReaderOutcome{
		SourceID: o.Source.ID, Added: o.Added, NotModified: o.NotModified, Title: o.Title, SiteURL: o.SiteURL,
	}
	if o.Err != nil {
		row.Error = o.Err.Error()
	}
	return row
}

// ReaderItems lists a source's items on this device, newest first, with their read marks.
func ReaderItems(dataDir, sourceID string) *Reply {
	views, err := reader.ItemsOf(reader.NewStore(dataDir), sourceID)
	if err != nil {
		return failureReply(err)
	}
	out := []wire.ReaderItem{}
	for _, v := range views {
		out = append(out, readerItemWire(v))
	}
	return &Reply{Value: encode(out)}
}

func readerItemWire(v reader.ItemView) wire.ReaderItem {
	it := v.Item
	row := wire.ReaderItem{
		ID: it.ID, SourceID: it.SourceID, Title: it.Title, URL: it.URL, Author: it.Author, BoostedBy: it.BoostedBy,
		Summary: it.Summary, Content: it.Content, Comments: it.Comments, Tags: nonNilStrings(it.Tags),
		Image: it.Image, Read: v.Read, Ref: it.Ref, ImageShape: it.ImageShape,
	}
	if s := it.Social; s != nil {
		row.Social = wire.ReaderSocial{
			Shown: true, Handle: s.Handle, Mention: s.Mention, Visibility: s.Visibility, Warning: s.Warning, Like: s.Like,
			Likes: s.Likes, Replies: s.Replies, Boosts: s.Boosts, Mine: s.Mine, Closed: s.Closed,
		}
	}
	if e := it.Enclosure; e != nil {
		row.Enclosure = wire.ReaderEnclosure{URL: e.URL, Type: e.Type, Seconds: e.Seconds, Image: e.Image, Chapters: e.Chapters}
	}
	if !it.Published.IsZero() {
		row.Published = it.Published.UTC().Format(time.RFC3339)
	}
	return row
}

// readerQuery reads a wire.ReaderPostQuery and the subscriptions it is about.
func readerQuery(dataDir, queryJSON string) (reader.PostQuery, []reader.Source, error) {
	var q wire.ReaderPostQuery
	if err := json.Unmarshal([]byte(queryJSON), &q); err != nil {
		return reader.PostQuery{}, nil, &repo.Error{Code: repo.CodeInvalid, Err: err}
	}
	r, err := subscriptions.Open(dataDir, repo.Options{})
	if err != nil {
		return reader.PostQuery{}, nil, err
	}
	sources, err := subscriptions.Load(context.Background(), r)
	return reader.PostQuery{SourceID: q.SourceID, Folder: q.Folder, Unread: q.Unread, Words: q.Words, Limit: q.Limit}, sources, err
}

// ReaderPosts lists the posts of a wire.ReaderPostQuery from all of its sources, newest first, without their content.
func ReaderPosts(dataDir, queryJSON string) *Reply {
	q, sources, err := readerQuery(dataDir, queryJSON)
	if err != nil {
		return failureReply(err)
	}
	views, total, err := reader.Posts(reader.NewStore(dataDir), sources, q)
	if err != nil {
		return failureReply(err)
	}
	out := wire.ReaderPostList{Posts: make([]wire.ReaderItem, 0, len(views)), Total: total}
	for _, v := range views {
		out.Posts = append(out.Posts, readerItemWire(v))
	}
	return &Reply{Value: encode(out)}
}

// ReaderPost is one post with its content. "notFound" when the device no longer holds it.
func ReaderPost(dataDir, sourceID, itemID string) *Reply {
	v, err := reader.Post(reader.NewStore(dataDir), sourceID, itemID)
	if errors.Is(err, reader.ErrNoItem) {
		err = &repo.Error{Code: repo.CodeNotFound, Err: err}
	}
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(readerItemWire(v))}
}

// ReaderMarkPostsRead marks every post of the sources of a wire.ReaderPostQuery read, also those beyond its limit.
// A query with words is "invalid".
func ReaderMarkPostsRead(dataDir, queryJSON string) *Reply {
	q, sources, err := readerQuery(dataDir, queryJSON)
	if err != nil {
		return failureReply(err)
	}
	if q.Words != "" {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errors.New("a search can't be marked read")})
	}
	var ids []string
	for _, s := range q.Pick(sources) {
		ids = append(ids, s.ID)
	}
	if err := reader.NewStore(dataDir).MarkSourcesRead(ids, time.Now()); err != nil {
		return failureReply(err)
	}
	return &Reply{}
}

// ReaderSetRead marks the items named by idsJSON (a JSON array of item ids) read or unread.
func ReaderSetRead(dataDir, sourceID, idsJSON string, read bool) *Reply {
	var ids []string
	if err := json.Unmarshal([]byte(idsJSON), &ids); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	if err := reader.SetRead(reader.NewStore(dataDir), sourceID, ids, read); err != nil {
		return failureReply(err)
	}
	return &Reply{}
}

// ReaderMarkAllRead marks every item of a source read.
func ReaderMarkAllRead(dataDir, sourceID string) *Reply {
	if err := reader.NewStore(dataDir).MarkAllRead(sourceID, time.Now()); err != nil {
		return failureReply(err)
	}
	return &Reply{}
}

func containsString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func nonNilStrings(list []string) []string {
	if list == nil {
		return []string{}
	}
	return list
}

// ReaderDiscover finds the sources an author's input names: a feed address, a web page that names feeds or has one at a
// usual path, a Bluesky handle, or a Standard.site publication. It subscribes to nothing. No feed found is "notFound".
func ReaderDiscover(input string) *Reply {
	found, err := readerFetcher(false).Discover(context.Background(), input)
	if err != nil {
		return failureReply(err)
	}
	out := []wire.ReaderCandidate{}
	for _, c := range found {
		out = append(out, wire.ReaderCandidate{Kind: string(c.Kind), URL: c.URL, Title: c.Title})
	}
	return &Reply{Value: encode(out)}
}

// ReaderAddSource subscribes to a source of any kind, as discovery names it. kind is "feed", "bluesky" or
// "standard-site"; the address must suit the kind.
func ReaderAddSource(dataDir, kind, address, title, folder string) *Reply {
	return readerAdd(dataDir, reader.Kind(kind), address, title, folder)
}

// ReaderChangeSources makes the wire.ReaderSourceChange in changeJSON to every source in idsJSON, a JSON array of ids, as one
// commit. An unknown id is "notFound"; a change that can't be made is "invalid". Then nothing is changed.
func ReaderChangeSources(dataDir, idsJSON, changeJSON string) *Reply {
	var ids []string
	if err := json.Unmarshal([]byte(idsJSON), &ids); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	change, err := sourceChange(changeJSON)
	if err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	r, err := subscriptions.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	err = subscriptions.Change(context.Background(), r, "Change subscriptions", time.Now(), func(cur []reader.Source) ([]reader.Source, error) {
		return reader.ChangeSources(cur, ids, change)
	})
	if err != nil {
		return failureReply(err)
	}
	return &Reply{}
}

// sourceChange reads a wire.ReaderSourceChange.
func sourceChange(changeJSON string) (reader.SourceChange, error) {
	var w wire.ReaderSourceChange
	var out reader.SourceChange
	if err := json.Unmarshal([]byte(changeJSON), &w); err != nil {
		return out, err
	}
	for _, field := range w.Fields {
		switch field {
		case "title":
			out.Title = &w.Title
		case "folder":
			out.Folder = &w.Folder
		case "paused":
			out.Paused = &w.Paused
		case "readable":
			out.Readable = &w.Readable
		case "everyMinutes":
			every := time.Duration(w.EveryMinutes) * time.Minute
			out.Every = &every
		default:
			return out, fmt.Errorf("unknown field %q", field)
		}
	}
	return out, nil
}

// ReaderSchedule says what a refresh of everything would do now: the sources due, and when the next one becomes due.
// NextAt is "" when no source is waiting on its interval.
func ReaderSchedule(dataDir string) *Reply {
	r, err := subscriptions.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	sources, err := subscriptions.Load(context.Background(), r)
	if err != nil {
		return failureReply(err)
	}
	sched, err := reader.ScheduleOf(sources, reader.NewStore(dataDir), time.Now())
	if err != nil {
		return failureReply(err)
	}
	out := wire.ReaderSchedule{Due: sched.Due}
	if out.Due == nil {
		out.Due = []string{}
	}
	if !sched.Next.IsZero() {
		out.NextAt = sched.Next.UTC().Format(time.RFC3339)
	}
	return &Reply{Value: encode(out)}
}

// ReaderChapters fetches an episode's chapters file and returns its chapters in order (ADR 0161). Nothing is stored. A
// missing file is "notFound"; one that is not a chapters file is "invalid".
func ReaderChapters(rawURL string) *Reply {
	chapters, err := reader.FetchChapters(context.Background(), &http.Client{Timeout: 20 * time.Second}, rawURL)
	if err != nil {
		return failureReply(err)
	}
	out := make([]wire.ReaderChapter, 0, len(chapters))
	for _, c := range chapters {
		out = append(out, wire.ReaderChapter{Start: c.Start, Title: c.Title})
	}
	return &Reply{Value: encode(out)}
}

// ReaderReadArticle fetches a page and returns its readable copy: the main content as Markdown. Nothing is stored. A page
// with no article is "notFound"; a page that is not HTML, or is too large, is "invalid".
func ReaderReadArticle(rawURL string) *Reply {
	client := &http.Client{Timeout: 20 * time.Second}
	page, err := clip.Fetch(context.Background(), client, rawURL)
	if err != nil {
		return failureReply(err)
	}
	art, err := clip.Extract(page)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.ReaderArticle{
		URL: page.URL, Title: art.Title, Byline: art.Byline, Site: art.Site, Markdown: art.Markdown,
	})}
}
